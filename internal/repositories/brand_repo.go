package repositories

import (
	"parfum-api/internal/models"

	"gorm.io/gorm"
)

type BrandRepository interface {
	Create(b *models.Brand) error
	FindAll() ([]models.Brand, error)
	FindByID(id uint) (*models.Brand, error)
	FindBySlug(slug string) (*models.Brand, error)
}

type brandRepo struct {
	db *gorm.DB
}

func NewBrandRepository(db *gorm.DB) BrandRepository {
	return &brandRepo{db: db}
}

func (r *brandRepo) Create(b *models.Brand) error {
	return r.db.Create(b).Error
}

func (r *brandRepo) FindAll() ([]models.Brand, error) {
	var out []models.Brand
	if err := r.db.Order("created_at desc").Find(&out).Error; err != nil {
		return nil, err
	}
	return out, nil
}

func (r *brandRepo) FindByID(id uint) (*models.Brand, error) {
	var b models.Brand
	if err := r.db.First(&b, id).Error; err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *brandRepo) FindBySlug(slug string) (*models.Brand, error) {
	var b models.Brand
	if err := r.db.Where("slug = ?", slug).First(&b).Error; err != nil {
		return nil, err
	}
	return &b, nil
}
