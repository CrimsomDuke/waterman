package db

import (
	"embed"
	"fmt"
	"log"

	_ "github.com/jackc/pgx/v5/stdlib" // Standard library adapter for pgx
	"github.com/pressly/goose/v3"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Embed all SQL files from db/migrations into the compiled Go binary
//
//go:embed migrations/*.sql
var embedMigrations embed.FS

// InitDB initializes the GORM instance and runs pending migrations.
func InitDB(dsn string) (*gorm.DB, error) {
	// 1. Open connection via GORM
	gormDB, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// 2. Extract underlying standard *sql.DB pool for Goose
	sqlDB, err := gormDB.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get sql.DB pool: %w", err)
	}

	// 3. Configure Goose to use the embedded file system
	goose.SetBaseFS(embedMigrations)
	if err := goose.SetDialect("postgres"); err != nil {
		return nil, fmt.fmt.Errorf("failed to set goose dialect: %w", err)
	}

	// 4. Run migrations sequentially
	log.Println("[MGS DB] Checking and executing schema migrations...")
	if err := goose.Up(sqlDB, "migrations"); err != nil {
		return nil, fmt.Errorf("failed to execute migrations: %w", err)
	}
	log.Println("[MGS DB] Schema is up-to-date.")

	return gormDB, nil
}
