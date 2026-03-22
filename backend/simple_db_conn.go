package main

import (
	"database/sql"
	"fmt"
	
	_ "github.com/lib/pq"
)

func main() {
	// Test different host addresses
	connectionStrings := []string{
		"postgresql://postgres@localhost:5432/food_trailer_db?sslmode=disable",
		"postgresql://postgres@172.17.0.2:5432/food_trailer_db?sslmode=disable",
		"postgresql://postgres@127.0.0.1:5432/food_trailer_db?sslmode=disable",
		"host=localhost port=5432 user=postgres dbname=food_trailer_db sslmode=disable",
		"host=172.17.0.2 port=5432 user=postgres dbname=food_trailer_db sslmode=disable",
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
		var result int
		err = db.QueryRow("SELECT 1").Scan(&result)
		if err != nil {
			fmt.Printf("❌ Query failed: %v\n", err)
		} else {
			fmt.Printf("✅ Query result: %d\n", result)
		}
		
		db.Close()
	}
}
