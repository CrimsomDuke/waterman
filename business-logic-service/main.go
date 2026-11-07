package main

import (
	"log"
	"os"

	db "crimsomlabs.com/waterman/backend/db"
	"github.com/joho/godotenv"
)

// @title           Media Gateway Service API
// @version         1.0
// @description     Local media storage proxy and metadata manager.
// @BasePath        /api/v1
func main() {

	log.SetPrefix("[BLS] ")

	// 1. Attempt to load local .env file (optional for dev)
	if err := godotenv.Load(); err != nil {
		log.Println("[BLS Config] No .env file found; using environment/default settings.")
	}

	dsn := getEnv("DATABASE_URL", "host=localhost user=postgres password=postgres dbname=waterman_db port=5432 sslmode=disable")

	gormDB, err := db.InitDB(dsn)
	if err != nil {
		log.Fatalf(" Initialization failed: %v", err)
	}

	log.Println("[BLS] Database initialized successfully:", gormDB)

}

// Helper function to read environment variables with fallbacks
func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return fallback
}
