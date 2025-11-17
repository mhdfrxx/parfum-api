package config

import (
	"log"
	"os"

	"parfum-api/internal/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func ConnectDB() *gorm.DB {
	dsn := os.Getenv("MYSQL_DSN")
	if dsn == "" {
		log.Fatal("MYSQL_DSN not set")
	}
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect db:", err)
	}

	// Automigrate models
	if err := db.AutoMigrate(&models.Brand{}, &models.Perfume{}, &models.Admin{}); err != nil {
		log.Fatal("migrate failed:", err)
	}

	return db
}
