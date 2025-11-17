package repositories

import (
	"parfum-api/internal/models"

	"gorm.io/gorm"
)

type PerfumeRepository interface {
	Create(p *models.Perfume) error
	FindAll(q string) ([]models.Perfume, error)
	FindByID(id uint) (*models.Perfume, error)
	FindBySlug(slug string) (*models.Perfume, error)
	Update(p *models.Perfume) error
	Delete(id uint) error
}

type perfumeRepo struct {
	db *gorm.DB
}

func NewPerfumeRepository(db *gorm.DB) PerfumeRepository {
	return &perfumeRepo{db: db}
}

func (r *perfumeRepo) Create(p *models.Perfume) error {
	return r.db.Create(p).Error
}

func (r *perfumeRepo) FindAll(q string) ([]models.Perfume, error) {
	var out []models.Perfume
	tx := r.db.Preload("Brand").Order("created_at desc")
	if q != "" {
		like := "%" + q + "%"
		tx = tx.Where("name LIKE ? OR notes LIKE ? OR description LIKE ?", like, like, like)
	}
	if err := tx.Find(&out).Error; err != nil {
		return nil, err
	}
	return out, nil
}

func (r *perfumeRepo) FindByID(id uint) (*models.Perfume, error) {
	var p models.Perfume
	if err := r.db.Preload("Brand").First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *perfumeRepo) FindBySlug(slug string) (*models.Perfume, error) {
	var p models.Perfume
	if err := r.db.Preload("Brand").Where("slug = ?", slug).First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *perfumeRepo) Update(p *models.Perfume) error {
	return r.db.Save(p).Error
}

func (r *perfumeRepo) Delete(id uint) error {
	return r.db.Delete(&models.Perfume{}, id).Error
}
