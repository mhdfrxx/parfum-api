package services

import (
	"errors"
	"os"
	"parfum-api/internal/dto"
	"parfum-api/internal/models"
	"parfum-api/internal/repositories"
	"parfum-api/internal/util"
	"time"
)

type PerfumeService interface {
	Create(d dto.CreatePerfumeDTO, imagePath string) (*models.Perfume, error)
	List(q string) ([]models.Perfume, error)
	GetBySlug(slug string) (*models.Perfume, error)
	GetByID(id uint) (*models.Perfume, error)
	Update(id uint, d dto.UpdatePerfumeDTO, imagePath string) (*models.Perfume, error)
	Delete(id uint) error
}

type perfumeService struct {
	repo repositories.PerfumeRepository
}

func NewPerfumeService(r repositories.PerfumeRepository) PerfumeService {
	return &perfumeService{repo: r}
}

func (s *perfumeService) Create(d dto.CreatePerfumeDTO, imagePath string) (*models.Perfume, error) {
	if d.Name == "" {
		return nil, errors.New("name required")
	}

	slug := util.Slugify(d.Name)
	// allow slug override if provided (dto may include slug)
	if d.Slug != "" {
		slug = util.Slugify(d.Slug)
	}

	p := &models.Perfume{
		Name:        d.Name,
		Slug:        slug,
		Description: d.Description,
		Price:       d.Price,
		Notes:       d.Notes,
		ImagePath:   imagePath,
		BrandID:     d.BrandID,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.repo.Create(p); err != nil {
		return nil, err
	}
	return s.repo.FindByID(p.ID)
}

func (s *perfumeService) List(q string) ([]models.Perfume, error) {
	return s.repo.FindAll(q)
}

func (s *perfumeService) GetBySlug(slug string) (*models.Perfume, error) {
	return s.repo.FindBySlug(slug)
}

func (s *perfumeService) GetByID(id uint) (*models.Perfume, error) {
	return s.repo.FindByID(id)
}

func (s *perfumeService) Update(id uint, d dto.UpdatePerfumeDTO, imagePath string) (*models.Perfume, error) {
	ex, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if d.Name != nil {
		ex.Name = *d.Name
		// regenerate slug when name changes unless explicit slug provided
		ex.Slug = util.Slugify(ex.Name)
	}
	if d.Description != nil {
		ex.Description = *d.Description
	}
	if d.Notes != nil {
		ex.Notes = *d.Notes
	}
	if d.Price != nil {
		ex.Price = *d.Price
	}
	if d.BrandID != nil && *d.BrandID != 0 {
		ex.BrandID = *d.BrandID
	}
	if imagePath != "" {
		// delete old file on disk (best effort)
		if ex.ImagePath != "" {
			_ = os.Remove("." + ex.ImagePath)
		}
		ex.ImagePath = imagePath
	}

	ex.UpdatedAt = time.Now()
	if err := s.repo.Update(ex); err != nil {
		return nil, err
	}
	return s.repo.FindByID(ex.ID)
}

func (s *perfumeService) Delete(id uint) error {
	p, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if p.ImagePath != "" {
		_ = os.Remove("." + p.ImagePath)
	}
	return s.repo.Delete(id)
}
