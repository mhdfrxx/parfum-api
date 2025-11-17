package seeds

import (
	"log"
	"time"

	"parfum-api/internal/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func SeedAdmin(db *gorm.DB) {
	var count int64
	db.Model(&models.Admin{}).Count(&count)
	if count > 0 {
		return
	}
	log.Println("Seeding default admin...")

	hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal("failed to hash password:", err)
	}

	admin := models.Admin{
		Username:     "admin",
		PasswordHash: string(hash),
		CreatedAt:    time.Now(),
	}

	if err := db.Create(&admin).Error; err != nil {
		log.Fatal("failed to create admin:", err)
	}
	log.Println("Default admin created → username: admin, password: admin123")
}
