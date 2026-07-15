package database

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/mattn/go-sqlite3"
)

const spatialiteDriverName = "sqlite3_spatialite"

func init() {
	sql.Register(spatialiteDriverName, &sqlite3.SQLiteDriver{
		ConnectHook: loadSpatiaLiteExtension,
	})
}

func loadSpatiaLiteExtension(conn *sqlite3.SQLiteConn) error {
	if err := conn.LoadExtension("mod_spatialite", ""); err == nil {
		return nil
	} else {
		modErr := err
		if err := conn.LoadExtension("libspatialite", ""); err == nil {
			return nil
		} else {
			return fmt.Errorf("failed to load SpatiaLite extension: mod_spatialite: %v; libspatialite: %w", modErr, err)
		}
	}
}

// ConnectionConfig holds database connection configuration
type ConnectionConfig struct {
	DBPath             string
	MaxOpenConnections int
	MaxIdleConnections int
	ConnMaxLifetime    time.Duration
	ConnMaxIdleTime    time.Duration
	EnableWAL          bool
	RequireSpatiaLite  bool
}

// Connection wraps the database connection with additional utilities
type Connection struct {
	DB     *sql.DB
	config ConnectionConfig
	mu     sync.RWMutex
	closed bool
}

// DefaultConfig returns the default configuration for SQLite with SpatiaLite
// Validates: Requirements 17.1, 17.2, 17.3
func DefaultConfig(dbPath string) ConnectionConfig {
	return ConnectionConfig{
		DBPath:             dbPath,
		MaxOpenConnections: 10,               // Requirement 17.1: max 10 connections per service
		MaxIdleConnections: 5,                // Half of max for efficient pooling
		ConnMaxLifetime:    1 * time.Hour,    // Requirement 17.3: maximum connection lifetime
		ConnMaxIdleTime:    10 * time.Minute, // Requirement 17.2: idle connection timeout
		EnableWAL:          true,             // Requirement 17.4: WAL mode for better concurrency
		RequireSpatiaLite:  false,
	}
}

// NewConnection creates a new database connection with SpatiaLite extension
// Validates: Requirements 17.1, 17.2, 17.3, 17.4, 17.6
func NewConnection(config ConnectionConfig) (*Connection, error) {
	// Open SQLite database with proper connection parameters
	// Note: SQLite connections are managed per-thread, pooling helps manage concurrency
	driverName := "sqlite3"
	if config.RequireSpatiaLite {
		driverName = spatialiteDriverName
	}

	db, err := sql.Open(driverName, config.DBPath+"?_foreign_keys=on")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Configure connection pool limits - Requirement 17.1
	db.SetMaxOpenConns(config.MaxOpenConnections)
	db.SetMaxIdleConns(config.MaxIdleConnections)

	// Configure connection lifetimes - Requirements 17.2, 17.3
	db.SetConnMaxLifetime(config.ConnMaxLifetime)
	db.SetConnMaxIdleTime(config.ConnMaxIdleTime)

	conn := &Connection{
		DB:     db,
		config: config,
		closed: false,
	}

	// Initialize database settings
	if err := conn.initialize(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	// Perform initial health check - Requirement 17.6
	if err := conn.HealthCheck(); err != nil {
		db.Close()
		return nil, fmt.Errorf("initial health check failed: %w", err)
	}

	log.Printf("Database connection established: %s (Max connections: %d, WAL: %v, SpatiaLite required: %v)",
		config.DBPath, config.MaxOpenConnections, config.EnableWAL, config.RequireSpatiaLite)

	return conn, nil
}

// initialize sets up SpatiaLite extension and database settings
// Validates: Requirements 17.4
func (c *Connection) initialize() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Enable WAL mode for better concurrency - Requirement 17.4
	if c.config.EnableWAL {
		var walMode string
		err := c.DB.QueryRow("PRAGMA journal_mode=WAL").Scan(&walMode)
		if err != nil {
			return fmt.Errorf("failed to enable WAL mode: %w", err)
		}
		log.Printf("SQLite journal mode: %s", walMode)
	}

	// Set additional pragmas for performance and safety
	pragmas := []string{
		"PRAGMA synchronous=NORMAL", // Balance between safety and performance
		"PRAGMA cache_size=-64000",  // 64MB cache
		"PRAGMA temp_store=MEMORY",  // Use memory for temp tables
		"PRAGMA busy_timeout=5000",  // 5 second timeout for locks
		"PRAGMA foreign_keys=ON",    // Enforce foreign key constraints
	}

	for _, pragma := range pragmas {
		if _, err := c.DB.Exec(pragma); err != nil {
			return fmt.Errorf("failed to execute pragma '%s': %w", pragma, err)
		}
	}

	if c.config.RequireSpatiaLite {
		// Initialize spatial metadata if not exists.
		_, err := c.DB.Exec("SELECT InitSpatialMetadata(1)")
		if err != nil {
			log.Printf("Note: Spatial metadata initialization: %v (may already be initialized)", err)
		}
	}

	return nil
}

// HealthCheck verifies the database connection is healthy
// Validates: Requirements 17.6
func (c *Connection) HealthCheck() error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.closed {
		return fmt.Errorf("connection is closed")
	}

	// Ping the database with timeout
	ctx, cancel := withTimeout(5 * time.Second)
	defer cancel()

	if err := c.DB.PingContext(ctx); err != nil {
		return fmt.Errorf("database ping failed: %w", err)
	}

	if c.config.RequireSpatiaLite {
		ctx, cancel = withTimeout(5 * time.Second)
		defer cancel()

		var version string
		err := c.DB.QueryRowContext(ctx, "SELECT spatialite_version()").Scan(&version)
		if err != nil {
			return fmt.Errorf("SpatiaLite extension check failed: %w", err)
		}
	}

	return nil
}

// Close gracefully closes the database connection
// Validates: Requirements 17.7
func (c *Connection) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return nil
	}

	log.Printf("Closing database connection: %s", c.config.DBPath)

	// Mark as closed first to prevent new operations
	c.closed = true

	// Close the database connection pool
	// This will wait for all active connections to be returned
	if err := c.DB.Close(); err != nil {
		return fmt.Errorf("failed to close database: %w", err)
	}

	log.Printf("Database connection closed successfully")
	return nil
}

// IsClosed returns whether the connection is closed
func (c *Connection) IsClosed() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.closed
}

// GetStats returns connection pool statistics for monitoring
func (c *Connection) GetStats() sql.DBStats {
	return c.DB.Stats()
}

// Exec executes a query without returning rows
func (c *Connection) Exec(query string, args ...interface{}) (sql.Result, error) {
	if c.IsClosed() {
		return nil, fmt.Errorf("connection is closed")
	}
	return c.DB.Exec(query, args...)
}

// Query executes a query that returns rows
func (c *Connection) Query(query string, args ...interface{}) (*sql.Rows, error) {
	if c.IsClosed() {
		return nil, fmt.Errorf("connection is closed")
	}
	return c.DB.Query(query, args...)
}

// QueryRow executes a query that returns at most one row
func (c *Connection) QueryRow(query string, args ...interface{}) *sql.Row {
	return c.DB.QueryRow(query, args...)
}

// Begin starts a database transaction
func (c *Connection) Begin() (*sql.Tx, error) {
	if c.IsClosed() {
		return nil, fmt.Errorf("connection is closed")
	}
	return c.DB.Begin()
}

// withTimeout creates a context with timeout for database operations
func withTimeout(duration time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), duration)
}
