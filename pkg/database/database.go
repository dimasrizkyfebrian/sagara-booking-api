package database

import (
	"fmt"
	"log"
	"sagara-booking-api/internal/model"
	"sagara-booking-api/pkg/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Instance database GORM yang akan di-export
var DB *gorm.DB

// Fungsi untuk menginisialisasi koneksi ke Postgres
func ConnectDB(cfg config.Config) {
	var err error
	
	// Data Source Name (DSN) string
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Jakarta",
		cfg.DBHost,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBName,
		cfg.DBPort,
	)

	// Buka koneksi
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	log.Println("Database connection successfully established")

	// AutoMigrate: Otomatis membuat/update tabel di database
	log.Println("Running database migrations...")
	DB.AutoMigrate(&model.User{}, &model.Field{}, &model.Booking{})
}