package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // Using pgx as the PostgreSQL driver
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables from .env file
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️ Warning: .env file not found, using environment variables")
	}

	// Get database connection string from environment
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("❌ DATABASE_URL environment variable not set")
	}

	fmt.Println("🔄 Testing PostgreSQL connection...")

	// Create a connection pool to PostgreSQL
	db, err := sql.Open("pgx", dbURL)
	if err != nil {
		log.Fatalf("❌ Error creating database connection pool: %v", err)
	}
	defer db.Close()

	// Set connection pool parameters
	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	// Test the connection
	startTime := time.Now()
	err = db.Ping()
	elapsed := time.Since(startTime)

	if err != nil {
		log.Fatalf("❌ Could not connect to PostgreSQL: %v", err)
	}

	fmt.Println("✅ Successfully connected to PostgreSQL!")
	fmt.Printf("⏱️ Connection established in %v\n", elapsed)

	// Query database version for additional verification
	var version string
	err = db.QueryRow("SELECT version()").Scan(&version)
	if err != nil {
		log.Printf("⚠️ Could not query database version: %v", err)
	} else {
		fmt.Printf("📊 PostgreSQL version: %s\n", version)
	}

	// Check database size
	var dbName, dbSize string
	err = db.QueryRow("SELECT current_database(), pg_size_pretty(pg_database_size(current_database()))").Scan(&dbName, &dbSize)
	if err != nil {
		log.Printf("⚠️ Could not query database size: %v", err)
	} else {
		fmt.Printf("📂 Database '%s' size: %s\n", dbName, dbSize)
	}

	// Check number of tables
	var tableCount int
	err = db.QueryRow(`
		SELECT COUNT(*) 
		FROM information_schema.tables 
		WHERE table_schema='public'`).Scan(&tableCount)
	if err != nil {
		log.Printf("⚠️ Could not query number of tables: %v", err)
	} else {
		fmt.Printf("📋 Number of tables in public schema: %d\n", tableCount)

		if tableCount > 0 {
			// List tables if there are any
			rows, err := db.Query(`
				SELECT table_name 
				FROM information_schema.tables 
				WHERE table_schema='public' 
				LIMIT 10`)
			if err == nil {
				defer rows.Close()
				fmt.Println("📑 Tables:")
				i := 1
				for rows.Next() {
					var tableName string
					if err := rows.Scan(&tableName); err == nil {
						fmt.Printf("   %d. %s\n", i, tableName)
						i++
					}
				}
				if i > 10 {
					fmt.Println("   (showing first 10 tables only)")
				}
			}
		}
	}
}
