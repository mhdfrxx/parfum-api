package models

import "time"

type Brand struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `json:"name"`
	Slug      string    `gorm:"type:varchar(191);unique" json:"slug"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Perfume struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `json:"name"`
	BrandID     uint      `json:"brand_id"`
	Brand       Brand     `gorm:"foreignKey:BrandID;references:ID" json:"brand"`
	Slug        string    `gorm:"type:varchar(191);unique" json:"slug"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	Notes       string    `json:"notes"`
	ImagePath   string    `json:"image_path"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Admin struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Username     string    `gorm:"type:varchar(191);unique" json:"username"`
	PasswordHash string    `gorm:"type:text" json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}
