package main

import (
	"database/sql"
	"fmt"
	"log"
	"strings"

	_ "github.com/lib/pq"
)

func main() {
	fmt.Println("🔍 PostgreSQL Connection Check")
	fmt.Println("================================")
	
	// Test multiple connection scenarios
	tests := []struct {
		name string
		dsn  string
	}{
		{
			name: "Test 1: Direct to coffee_shop_finder",
			dsn:  "host=localhost port=5432 user=postgres password=969696 dbname=coffee_shop_finder sslmode=disable",
		},
		{
			name: "Test 2: To postgres database",
			dsn:  "host=localhost port=5432 user=postgres password=969696 dbname=postgres sslmode=disable",
		},
	}
	
	allPassed := true
	
	for _, test := range tests {
		fmt.Printf("\n%s\n", test.name)
		fmt.Printf("DSN: %s\n", test.dsn)
		
		if testDB(test.dsn) {
			fmt.Println("✅ PASS")
		} else {
			fmt.Println("❌ FAIL")
			allPassed = false
		}
	}
	
	fmt.Println("\n" + strings.Repeat("=", 50))
	if allPassed {
		fmt.Println("🎉 ALL TESTS PASSED - PostgreSQL is accessible!")
	} else {
		fmt.Println("⚠️  SOME TESTS FAILED - Check PostgreSQL configuration")
	}
}

func testDB(dsn string) bool {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Printf("Open failed: %v", err)
		return false
	}
	defer db.Close()
	
	// Set timeout
	db.SetMaxOpenConns(1)
	
	// Ping
	err = db.Ping()
	if err != nil {
		log.Printf("Ping failed: %v", err)
		return false
	}
	
	// Get version
	var version string
	err = db.QueryRow("SELECT version()").Scan(&version)
	if err != nil {
		log.Printf("Version query failed: %v", err)
		return false
	}
	
	fmt.Printf("Version: %s\n", version)
	return true
}

