package main

import (
	"log"
	"os"

	"crimsomlabs.com/waterman/db"
	"crimsomlabs.com/waterman/internals/infrastructure/repositories"
	"github.com/joho/godotenv"
)

func main() {

	// Loads variables from .env file if it exists
	if err := godotenv.Load(); err != nil {
		log.Panic("No .env file found, using system environment variables")
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "host=localhost user=postgres password=postgres dbname=db_media port=5432 sslmode=disable"
	}

	// 1. Initialize DB and run embedded Goose migrations
	gormDB, err := db.InitDB(dsn)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// 2. Initialize Repository
	mediaRepo := repositories.NewMediaFileRepository(gormDB)

}
