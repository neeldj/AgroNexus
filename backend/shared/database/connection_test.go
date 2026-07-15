package database

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupTestDB creates a temporary test database
func setupTestDB(t *testing.T) string {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")
	return dbPath
}

// TestDefaultConfig verifies the default configuration values
func TestDefaultConfig(t *testing.T) {
	dbPath := "/tmp/test.db"
	config := DefaultConfig(dbPath)

	assert.Equal(t, dbPath, config.DBPath, "DBPath should match")
	assert.Equal(t, 10, config.MaxOpenConnections, "Max connections should be 10 per requirement 17.1")
	assert.Equal(t, 5, config.MaxIdleConnections, "Idle connections should be half of max")
	assert.Equal(t, 1*time.Hour, config.ConnMaxLifetime, "Max lifetime should be 1 hour per requirement 17.3")
	assert.Equal(t, 10*time.Minute, config.ConnMaxIdleTime, "Idle timeout should be 10 minutes per requirement 17.2")
	assert.True(t, config.EnableWAL, "WAL mode should be enabled by default per requirement 17.4")
}

// TestNewConnection_Success verifies successful connection creation
func TestNewConnection_Success(t *testing.T) {
	dbPath := setupTestDB(t)
	config := DefaultConfig(dbPath)

	conn, err := NewConnection(config)
	require.NoError(t, err, "Connection creation should succeed")
	require.NotNil(t, conn, "Connection should not be nil")
	defer conn.Close()

	assert.NotNil(t, conn.DB, "Database connection should be initialized")
	assert.False(t, conn.IsClosed(), "Connection should not be closed initially")
}

// TestNewConnection_WithInvalidPath verifies error handling for invalid paths
func TestNewConnection_WithInvalidPath(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "not-a-directory")
	require.NoError(t, os.WriteFile(filePath, []byte("not a directory"), 0644))

	config := DefaultConfig(filepath.Join(filePath, "test.db"))

	_, err := NewConnection(config)
	assert.Error(t, err, "Connection creation should fail with invalid path")
}

// TestConnection_Initialize verifies database initialization
func TestConnection_Initialize(t *testing.T) {
	dbPath := setupTestDB(t)
	config := DefaultConfig(dbPath)

	conn, err := NewConnection(config)
	require.NoError(t, err, "Connection should be created")
	defer conn.Close()

	// Verify WAL mode is enabled
	var journalMode string
	err = conn.DB.QueryRow("PRAGMA journal_mode").Scan(&journalMode)
	require.NoError(t, err, "Should query journal mode")
	assert.Equal(t, "wal", journalMode, "WAL mode should be enabled per requirement 17.4")

	// Verify foreign keys are enabled
	var foreignKeys int
	err = conn.DB.QueryRow("PRAGMA foreign_keys").Scan(&foreignKeys)
	require.NoError(t, err, "Should query foreign keys setting")
	assert.Equal(t, 1, foreignKeys, "Foreign keys should be enabled")

	assert.False(t, conn.config.RequireSpatiaLite, "Default connections should not require SpatiaLite")
}

// TestConnection_HealthCheck verifies health check functionality
func TestConnection_HealthCheck(t *testing.T) {
	dbPath := setupTestDB(t)
	config := DefaultConfig(dbPath)

	conn, err := NewConnection(config)
	require.NoError(t, err, "Connection should be created")
	defer conn.Close()

	// Verify initial health check passes
	err = conn.HealthCheck()
	assert.NoError(t, err, "Health check should pass for active connection per requirement 17.6")

	// Close connection and verify health check fails
	conn.Close()
	err = conn.HealthCheck()
	assert.Error(t, err, "Health check should fail for closed connection")
	assert.Contains(t, err.Error(), "closed", "Error should indicate connection is closed")
}

// TestConnection_Close verifies graceful shutdown
func TestConnection_Close(t *testing.T) {
	dbPath := setupTestDB(t)
	config := DefaultConfig(dbPath)

	conn, err := NewConnection(config)
	require.NoError(t, err, "Connection should be created")

	// Verify connection is open
	assert.False(t, conn.IsClosed(), "Connection should be open initially")

	// Close the connection
	err = conn.Close()
	assert.NoError(t, err, "Close should succeed per requirement 17.7")
	assert.True(t, conn.IsClosed(), "Connection should be closed after Close()")

	// Verify idempotent close
	err = conn.Close()
	assert.NoError(t, err, "Multiple Close() calls should not error")
}

// TestConnection_PoolConfiguration verifies connection pool settings
func TestConnection_PoolConfiguration(t *testing.T) {
	dbPath := setupTestDB(t)
	config := DefaultConfig(dbPath)
	config.MaxOpenConnections = 5
	config.MaxIdleConnections = 2

	conn, err := NewConnection(config)
	require.NoError(t, err, "Connection should be created")
	defer conn.Close()

	stats := conn.GetStats()

	// Note: MaxOpenConnections from stats should match our config
	assert.Equal(t, 5, stats.MaxOpenConnections, "Max open connections should match config")
}

// TestConnection_Exec verifies query execution
func TestConnection_Exec(t *testing.T) {
	dbPath := setupTestDB(t)
	config := DefaultConfig(dbPath)

	conn, err := NewConnection(config)
	require.NoError(t, err, "Connection should be created")
	defer conn.Close()

	// Create a test table
	_, err = conn.Exec(`
		CREATE TABLE test_users (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			created_at TEXT
		)
	`)
	require.NoError(t, err, "Table creation should succeed")

	// Insert data
	result, err := conn.Exec(
		"INSERT INTO test_users (id, name, created_at) VALUES (?, ?, ?)",
		"user-1", "John Doe", time.Now().Format(time.RFC3339),
	)
	require.NoError(t, err, "Insert should succeed")

	rowsAffected, err := result.RowsAffected()
	require.NoError(t, err, "Should get rows affected")
	assert.Equal(t, int64(1), rowsAffected, "One row should be inserted")
}

// TestConnection_Query verifies query with results
func TestConnection_Query(t *testing.T) {
	dbPath := setupTestDB(t)
	config := DefaultConfig(dbPath)

	conn, err := NewConnection(config)
	require.NoError(t, err, "Connection should be created")
	defer conn.Close()

	// Create and populate test table
	_, err = conn.Exec(`
		CREATE TABLE test_users (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL
		)
	`)
	require.NoError(t, err, "Table creation should succeed")

	_, err = conn.Exec("INSERT INTO test_users (id, name) VALUES (?, ?)", "1", "Alice")
	require.NoError(t, err, "Insert should succeed")

	_, err = conn.Exec("INSERT INTO test_users (id, name) VALUES (?, ?)", "2", "Bob")
	require.NoError(t, err, "Insert should succeed")

	// Query data
	rows, err := conn.Query("SELECT id, name FROM test_users ORDER BY name")
	require.NoError(t, err, "Query should succeed")
	defer rows.Close()

	var results []struct {
		ID   string
		Name string
	}

	for rows.Next() {
		var id, name string
		err := rows.Scan(&id, &name)
		require.NoError(t, err, "Scan should succeed")
		results = append(results, struct {
			ID   string
			Name string
		}{id, name})
	}

	require.NoError(t, rows.Err(), "No errors during iteration")
	assert.Len(t, results, 2, "Should have 2 results")
	assert.Equal(t, "Alice", results[0].Name, "First result should be Alice")
	assert.Equal(t, "Bob", results[1].Name, "Second result should be Bob")
}

// TestConnection_QueryRow verifies single row query
func TestConnection_QueryRow(t *testing.T) {
	dbPath := setupTestDB(t)
	config := DefaultConfig(dbPath)

	conn, err := NewConnection(config)
	require.NoError(t, err, "Connection should be created")
	defer conn.Close()

	// Create and populate test table
	_, err = conn.Exec(`
		CREATE TABLE test_users (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			age INTEGER
		)
	`)
	require.NoError(t, err, "Table creation should succeed")

	_, err = conn.Exec("INSERT INTO test_users (id, name, age) VALUES (?, ?, ?)", "1", "Charlie", 30)
	require.NoError(t, err, "Insert should succeed")

	// Query single row
	var id, name string
	var age int
	err = conn.QueryRow("SELECT id, name, age FROM test_users WHERE id = ?", "1").Scan(&id, &name, &age)
	require.NoError(t, err, "QueryRow should succeed")

	assert.Equal(t, "1", id, "ID should match")
	assert.Equal(t, "Charlie", name, "Name should match")
	assert.Equal(t, 30, age, "Age should match")
}

// TestConnection_Transaction verifies transaction support
func TestConnection_Transaction(t *testing.T) {
	dbPath := setupTestDB(t)
	config := DefaultConfig(dbPath)

	conn, err := NewConnection(config)
	require.NoError(t, err, "Connection should be created")
	defer conn.Close()

	// Create test table
	_, err = conn.Exec(`
		CREATE TABLE test_accounts (
			id TEXT PRIMARY KEY,
			balance REAL
		)
	`)
	require.NoError(t, err, "Table creation should succeed")

	_, err = conn.Exec("INSERT INTO test_accounts (id, balance) VALUES (?, ?)", "acc-1", 100.0)
	require.NoError(t, err, "Insert should succeed")

	// Start transaction
	tx, err := conn.Begin()
	require.NoError(t, err, "Transaction begin should succeed")

	// Update within transaction
	_, err = tx.Exec("UPDATE test_accounts SET balance = balance - 50 WHERE id = ?", "acc-1")
	require.NoError(t, err, "Update should succeed")

	// Commit transaction
	err = tx.Commit()
	require.NoError(t, err, "Commit should succeed")

	// Verify changes
	var balance float64
	err = conn.QueryRow("SELECT balance FROM test_accounts WHERE id = ?", "acc-1").Scan(&balance)
	require.NoError(t, err, "Query should succeed")
	assert.Equal(t, 50.0, balance, "Balance should be updated")
}

// TestConnection_TransactionRollback verifies transaction rollback
func TestConnection_TransactionRollback(t *testing.T) {
	dbPath := setupTestDB(t)
	config := DefaultConfig(dbPath)

	conn, err := NewConnection(config)
	require.NoError(t, err, "Connection should be created")
	defer conn.Close()

	// Create test table
	_, err = conn.Exec(`
		CREATE TABLE test_accounts (
			id TEXT PRIMARY KEY,
			balance REAL
		)
	`)
	require.NoError(t, err, "Table creation should succeed")

	_, err = conn.Exec("INSERT INTO test_accounts (id, balance) VALUES (?, ?)", "acc-1", 100.0)
	require.NoError(t, err, "Insert should succeed")

	// Start transaction
	tx, err := conn.Begin()
	require.NoError(t, err, "Transaction begin should succeed")

	// Update within transaction
	_, err = tx.Exec("UPDATE test_accounts SET balance = balance - 50 WHERE id = ?", "acc-1")
	require.NoError(t, err, "Update should succeed")

	// Rollback transaction
	err = tx.Rollback()
	require.NoError(t, err, "Rollback should succeed")

	// Verify changes were rolled back
	var balance float64
	err = conn.QueryRow("SELECT balance FROM test_accounts WHERE id = ?", "acc-1").Scan(&balance)
	require.NoError(t, err, "Query should succeed")
	assert.Equal(t, 100.0, balance, "Balance should remain unchanged after rollback")
}

// TestConnection_ClosedOperations verifies operations fail on closed connection
func TestConnection_ClosedOperations(t *testing.T) {
	dbPath := setupTestDB(t)
	config := DefaultConfig(dbPath)

	conn, err := NewConnection(config)
	require.NoError(t, err, "Connection should be created")

	// Close connection
	conn.Close()

	// Verify operations fail on closed connection
	_, err = conn.Exec("SELECT 1")
	assert.Error(t, err, "Exec should fail on closed connection")

	_, err = conn.Query("SELECT 1")
	assert.Error(t, err, "Query should fail on closed connection")

	_, err = conn.Begin()
	assert.Error(t, err, "Begin should fail on closed connection")
}

// TestConnection_SpatiaLiteFunctions verifies SpatiaLite spatial functions work
func TestConnection_SpatiaLiteFunctions(t *testing.T) {
	dbPath := setupTestDB(t)
	config := DefaultConfig(dbPath)
	config.RequireSpatiaLite = true

	conn, err := NewConnection(config)
	if err != nil && strings.Contains(err.Error(), "failed to load SpatiaLite extension") {
		t.Skipf("SpatiaLite extension is not available in this environment: %v", err)
	}
	require.NoError(t, err, "Connection should be created")
	defer conn.Close()

	// Test basic SpatiaLite function - create a point
	var result string
	err = conn.QueryRow("SELECT AsText(MakePoint(10.5, 20.3, 4326))").Scan(&result)
	require.NoError(t, err, "SpatiaLite MakePoint should work")
	assert.Contains(t, result, "POINT", "Should return WKT point representation")

	// Test geometry validation
	var isValid int
	err = conn.QueryRow("SELECT ST_IsValid(GeomFromText('POLYGON((0 0, 1 0, 1 1, 0 1, 0 0))', 4326))").Scan(&isValid)
	require.NoError(t, err, "ST_IsValid should work")
	assert.Equal(t, 1, isValid, "Valid polygon should return 1")
}

// TestConnection_ConcurrentAccess verifies connection pool handles concurrent requests
func TestConnection_ConcurrentAccess(t *testing.T) {
	dbPath := setupTestDB(t)
	config := DefaultConfig(dbPath)
	config.MaxOpenConnections = 3

	conn, err := NewConnection(config)
	require.NoError(t, err, "Connection should be created")
	defer conn.Close()

	// Create test table
	_, err = conn.Exec(`
		CREATE TABLE test_concurrent (
			id INTEGER PRIMARY KEY,
			value TEXT
		)
	`)
	require.NoError(t, err, "Table creation should succeed")

	// Run concurrent operations
	const numGoroutines = 10
	done := make(chan bool, numGoroutines)
	errors := make(chan error, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			_, err := conn.Exec("INSERT INTO test_concurrent (id, value) VALUES (?, ?)", id, "test")
			if err != nil {
				errors <- err
			}
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < numGoroutines; i++ {
		<-done
	}
	close(errors)

	// Check for errors
	for err := range errors {
		t.Errorf("Concurrent operation failed: %v", err)
	}

	// Verify all inserts succeeded
	var count int
	err = conn.QueryRow("SELECT COUNT(*) FROM test_concurrent").Scan(&count)
	require.NoError(t, err, "Count query should succeed")
	assert.Equal(t, numGoroutines, count, "All concurrent inserts should succeed")
}

// TestConnection_GetStats verifies statistics retrieval
func TestConnection_GetStats(t *testing.T) {
	dbPath := setupTestDB(t)
	config := DefaultConfig(dbPath)

	conn, err := NewConnection(config)
	require.NoError(t, err, "Connection should be created")
	defer conn.Close()

	stats := conn.GetStats()
	assert.GreaterOrEqual(t, stats.MaxOpenConnections, 0, "Stats should be available")
	assert.GreaterOrEqual(t, stats.OpenConnections, 0, "Open connections should be non-negative")
}

// BenchmarkConnection_Query benchmarks query performance
func BenchmarkConnection_Query(b *testing.B) {
	tmpDir := b.TempDir()
	dbPath := filepath.Join(tmpDir, "bench.db")
	config := DefaultConfig(dbPath)

	conn, err := NewConnection(config)
	require.NoError(b, err)
	defer conn.Close()

	// Setup test data
	_, err = conn.Exec("CREATE TABLE bench_test (id INTEGER, value TEXT)")
	require.NoError(b, err)

	for i := 0; i < 100; i++ {
		_, err = conn.Exec("INSERT INTO bench_test (id, value) VALUES (?, ?)", i, "test")
		require.NoError(b, err)
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		rows, err := conn.Query("SELECT id, value FROM bench_test WHERE id < ?", 50)
		require.NoError(b, err)
		rows.Close()
	}
}
