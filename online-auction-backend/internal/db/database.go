// internal/db/database.go
package db

import (
	"fmt"
	"log"

	"online-auction-backend/pkg/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// DB holds the GORM database connection
var DB *gorm.DB

// InitDB initializes the database connection and performs migrations
func InitDB(cfg *config.Config) {
	var err error
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Kolkata",
		cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort)

	// For PostgreSQL
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	log.Println("Database connection established.")

	// Auto-migrate the schema
	err = DB.AutoMigrate(&User{}, &Auction{}, &Bid{})
	if err != nil {
		log.Fatalf("Failed to auto-migrate database schema: %v", err)
	}

	log.Println("Database migrations completed.")
}
