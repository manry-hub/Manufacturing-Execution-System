package main

import (
	"context"
	"log"

	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
	"mes/edge-go/internal/config"
	"mes/edge-go/internal/migrate"
)

func main() {
	cfg := config.Load()
	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	db, err := gorm.Open(sqlserver.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		log.Fatalf("connect sqlserver: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("sql.DB: %v", err)
	}

	applied, err := migrate.Run(context.Background(), sqlDB, "migrations")
	if err != nil {
		log.Fatalf("migration failed: %v", err)
	}
	log.Printf("Migrations complete (%d newly applied): %v", len(applied), applied)
}
