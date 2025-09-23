package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/pressly/goose/v3"
	_ "github.com/lib/pq"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("USAGE: migrate [up|down] [steps]")
		os.Exit(1)
	}

	command := os.Args[1]
	steps := 0
	if len(os.Args) > 2 {
		fmt.Sscanf(os.Args[2], "%d", &steps)
	}

	// Get database connection string from environment
	dbSource := os.Getenv("DB_SOURCE")
	if dbSource == "" {
		log.Fatal("DB_SOURCE environment variable is required")
	}

	// Open database connection
	db, err := sql.Open("postgres", dbSource)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Set the migrations directory
	if err := goose.SetDialect("postgres"); err != nil {
		log.Fatalf("Failed to set dialect: %v", err)
	}

	// Get the current working directory
	cwd, err := os.Getwd()
	if err != nil {
		log.Fatalf("Failed to get current working directory: %v", err)
	}
	
	// Construct the migration directory path
	migrationDir := cwd + "/db/migration"
	
	// Check if migration directory exists
	if _, err := os.Stat(migrationDir); os.IsNotExist(err) {
		log.Fatalf("Migration directory does not exist: %s", migrationDir)
	}

	// Run the migration command
	switch command {
	case "up":
		if steps > 0 {
			if err := goose.UpByOne(db, migrationDir); err != nil {
				log.Fatalf("Failed to apply migration: %v", err)
			}
		} else {
			if err := goose.Up(db, migrationDir); err != nil {
				log.Fatalf("Failed to apply migrations: %v", err)
			}
		}
	case "down":
		if steps > 0 {
			if err := goose.Down(db, migrationDir); err != nil {
				log.Fatalf("Failed to rollback migration: %v", err)
			}
		} else {
			if err := goose.DownTo(db, migrationDir, 0); err != nil {
				log.Fatalf("Failed to rollback migrations: %v", err)
			}
		}
	default:
		fmt.Println("Invalid command. Use 'up' or 'down'")
		os.Exit(1)
	}

	fmt.Println("Migration completed successfully")
}