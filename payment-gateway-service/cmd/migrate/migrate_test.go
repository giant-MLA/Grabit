package main

import (
	"database/sql"
	"os"
	"testing"

	_ "github.com/lib/pq"
	"github.com/pressly/goose/v3"
)

func TestMigrations(t *testing.T) {
	// Get database connection string from environment
	dbSource := os.Getenv("DB_SOURCE")
	if dbSource == "" {
		t.Skip("DB_SOURCE environment variable not set, skipping migration test")
	}

	// Open database connection
	db, err := sql.Open("postgres", dbSource)
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Set the migrations directory
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatalf("Failed to set dialect: %v", err)
	}

	// Test that we can run migrations up
	if err := goose.Up(db, "../db/migration"); err != nil {
		t.Fatalf("Failed to apply migrations: %v", err)
	}

	// Test that we can run migrations down
	if err := goose.DownTo(db, "../db/migration", 0); err != nil {
		t.Fatalf("Failed to rollback migrations: %v", err)
	}
}