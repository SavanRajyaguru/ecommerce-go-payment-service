package database

import (
	"fmt"
	"log"

	"github.com/SavanRajyaguru/ecommerce-go-payment-service/config"
	"github.com/SavanRajyaguru/ecommerce-go-payment-service/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	cfg := config.AppConfig.DB
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		cfg.Host, cfg.User, cfg.Password, cfg.Name, cfg.Port, cfg.SSLMode)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	log.Println("Connected to PostgreSQL database")

	// Migration
	log.Println("Running migrations...")
	if err := db.AutoMigrate(&models.Payment{}); err != nil {
		log.Fatalf("Migration failed: %v", err)
	}
	log.Println("Migration completed")

	DB = db
}
