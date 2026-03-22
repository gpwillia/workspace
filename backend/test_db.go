package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

func main() {
	// Test database connection without password (trust authentication)
	db, err := sql.Open("postgres", "postgresql://postgres@localhost:5432/food_trailer_db?sslmode=disable")
	if err != nil {
		log.Fatal("Failed to open database:", err)
	}
	defer db.Close()

	// Test ping
	if err := db.Ping(); err != nil {
		log.Fatal("Failed to ping database:", err)
	}

	fmt.Println("✅ Database connection successful!")

	// Test query
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if err != nil {
		log.Fatal("Query failed:", err)
	}

	fmt.Printf("✅ Database query successful! Found %d users\n", count)
}
