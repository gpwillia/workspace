package main

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

func main() {
	// Test different authentication methods on port 5433
	connectionStrings := []string{
		// Test with password
		"postgresql://postgres:dev123@localhost:5433/food_trailer_db?sslmode=disable",
		"host=localhost port=5433 user=postgres password=dev123 dbname=food_trailer_db sslmode=disable",
		// Test without password (trust)
		"postgresql://postgres@localhost:5433/food_trailer_db?sslmode=disable",
		"host=localhost port=5433 user=postgres dbname=food_trailer_db sslmode=disable",
	}

	for i, connStr := range connectionStrings {
		fmt.Printf("\n=== Testing connection %d ===\n", i+1)
		fmt.Printf("Connection string: %s\n", connStr)

		db, err := sql.Open("postgres", connStr)
		if err != nil {
			fmt.Printf("❌ Failed to open: %v\n", err)
			continue
		}

		if err := db.Ping(); err != nil {
			fmt.Printf("❌ Failed to ping: %v\n", err)
			db.Close()
			continue
		}

		fmt.Printf("✅ Connected successfully!\n")

		// Test a simple query
		var result string
		err = db.QueryRow("SELECT 'Hello from Docker PostgreSQL!'").Scan(&result)
		if err != nil {
			fmt.Printf("❌ Query failed: %v\n", err)
		} else {
			fmt.Printf("✅ Query result: %s\n", result)
		}

		db.Close()
		break // Stop after first successful connection
	}
}
