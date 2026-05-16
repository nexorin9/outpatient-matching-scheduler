package db

import (
	"database/sql"
	"embed"
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

//go:embed schema.sql
var schemaSQL embed.FS

var DB *sql.DB

// InitDB initializes the SQLite database connection and creates tables
func InitDB(dbPath string) error {
	// Ensure directory exists
	dir := filepath.Dir(dbPath)
	if dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create database directory: %w", err)
		}
	}

	// Open database connection
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	// Enable foreign keys
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		return fmt.Errorf("failed to enable foreign keys: %w", err)
	}

	// Read schema file content
	schemaContent, err := schemaSQL.ReadFile("schema.sql")
	if err != nil {
		// Fallback: try reading from file system (for development)
		schemaContent, err = os.ReadFile(dbPath + ".schema.sql")
		if err != nil {
			return fmt.Errorf("failed to read schema file: %w", err)
		}
	}

	// Execute schema creation
	if _, err := db.Exec(string(schemaContent)); err != nil {
		return fmt.Errorf("failed to create tables: %w", err)
	}

	DB = db
	return nil
}

// InitDBFromFile initializes database with schema from file path
func InitDBFromFile(dbPath string, schemaPath string) error {
	// Ensure directory exists
	dir := filepath.Dir(dbPath)
	if dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create database directory: %w", err)
		}
	}

	// Open database connection
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	// Enable foreign keys
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		return fmt.Errorf("failed to enable foreign keys: %w", err)
	}

	// Read schema from file
	schemaContent, err := os.ReadFile(schemaPath)
	if err != nil {
		return fmt.Errorf("failed to read schema file: %w", err)
	}

	// Execute schema creation
	if _, err := db.Exec(string(schemaContent)); err != nil {
		return fmt.Errorf("failed to create tables: %w", err)
	}

	DB = db
	return nil
}

// GetDB returns the database connection
func GetDB() *sql.DB {
	return DB
}

// Close closes the database connection
func Close() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}