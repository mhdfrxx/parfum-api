package repositories

import (
	"parfum-api/internal/models"

	"gorm.io/gorm"
)

type AdminRepository interface {
	FindByUsername(username string) (*models.Admin, error)
	Create(a *models.Admin) error
}

type adminRepo struct {
	db *gorm.DB
}

func NewAdminRepository(db *gorm.DB) AdminRepository {
	return &adminRepo{db: db}
}

func (r *adminRepo) FindByUsername(username string) (*models.Admin, error) {
	var a models.Admin
	if err := r.db.Where("username = ?", username).First(&a).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *adminRepo) Create(a *models.Admin) error {
	return r.db.Create(a).Error
}
