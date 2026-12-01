package main

import (
	"context"
	"log"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"mes/edge-go/internal/config"
	"mes/edge-go/internal/model"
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

	ctx := context.Background()

	// 1. Seed default Plant & ProductionArea
	plantID := uuid.NewString()
	_ = db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&model.Plant{
		ID:        plantID,
		Code:      "PLANT-01",
		Name:      "Main Manufacturing Plant",
		Timezone:  "Asia/Jakarta",
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}).Error

	// 2. Seed GLOBAL scope node
	_ = db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&model.ScopeNode{
		ID:        uuid.NewString(),
		Type:      "GLOBAL",
		Code:      "GLOBAL",
		Name:      "Global Enterprise",
		Path:      "/global/",
		IsActive:  true,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}).Error

	// 3. Seed System Administrator role & default admin user
	_ = db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&model.Role{
		ID:                  uuid.NewString(),
		Name:                "System Administrator",
		IsBuiltin:           true,
		ApplicableNodeTypes: `["GLOBAL","PLANT","AREA","MACHINE"]`,
		CreatedAt:           time.Now().UTC(),
		UpdatedAt:           time.Now().UTC(),
	}).Error

	hash, err := bcrypt.GenerateFromPassword([]byte("Admin@2026!"), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("bcrypt: %v", err)
	}
	adminName := "System Administrator"
	_ = db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&model.User{
		ID:           uuid.NewString(),
		Username:     "admin",
		Name:         &adminName,
		Email:        "admin@mes.local",
		PasswordHash: string(hash),
		IsActive:     true,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}).Error

	log.Println("Go seed completed successfully.")
}
