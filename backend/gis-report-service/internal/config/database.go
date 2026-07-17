package config

import (
	"database/sql"

	sharedDB "github.com/agronexus/shared/database"
)

var dbConn *sharedDB.Connection

func GetDatabase(dbPath string) (*sql.DB, error) {
	cfg := sharedDB.DefaultConfig(dbPath)
	conn, err := sharedDB.NewConnection(cfg)
	if err != nil {
		return nil, err
	}
	dbConn = conn
	return conn.DB, nil
}

func CloseDB() error {
	if dbConn != nil {
		return dbConn.Close()
	}
	return nil
}

func GetDB() *sql.DB {
	if dbConn != nil {
		return dbConn.DB
	}
	return nil
}
