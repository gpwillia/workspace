package main

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

func main() {
	// Test multiple connection strings
	connectionStrings := []string{
		"postgresql://postgres:password@localhost:5432/food_trailer_db?sslmode=disable",
		"postgres://postgres:password@localhost:5432/food_trailer_db?sslmode=disable",
		"host=localhost port=5432 user=postgres password=password dbname=food_trailer_db sslmode=disable",
		"postgresql://postgres@localhost:5432/food_trailer_db?sslmode=disable",
	}

	for i, connStr := range connectionStrings {
		fmt.Printf("\n=== Testing connection %d ===\n", i+1)
		fmt.Printf("Connection string: %s\n", connStr)

		db, err := sql.Open("postgres", connStr)
		if err != nil {
			fmt.Printf("❌ Failed to open: %v\n", err)
			continue
		}
		defer db.Close()

		if err := db.Ping(); err != nil {
			fmt.Printf("❌ Failed to ping: %v\n", err)
			continue
		}

		fmt.Println("✅ Connection successful!")

		// Test query
		var count int
		err = db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
		if err != nil {
			fmt.Printf("❌ Query failed: %v\n", err)
			continue
		}

		fmt.Printf("✅ Query successful! Found %d users\n", count)
		break // Success, exit loop
	}
}
