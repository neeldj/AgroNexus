package config

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
)

func NewDB(dbPath string) (*sql.DB, error) {
	return sql.Open("sqlite3", dbPath)
}
