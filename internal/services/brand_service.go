package services

import (
	"errors"
	"parfum-api/internal/dto"
	"parfum-api/internal/models"
	"parfum-api/internal/repositories"
)

type BrandService interface {
	Create(dto dto.CreateBrandDTO) (*models.Brand, error)
	List() ([]models.Brand, error)
	GetBySlug(slug string) (*models.Brand, error)
}

type brandService struct {
	repo repositories.BrandRepository
}

func NewBrandService(r repositories.BrandRepository) BrandService {
	return &brandService{repo: r}
}

func (s *brandService) Create(d dto.CreateBrandDTO) (*models.Brand, error) {
	// basic validation
	if d.Name == "" || d.Slug == "" {
		return nil, errors.New("invalid payload")
	}
	b := &models.Brand{
		Name: d.Name,
		Slug: d.Slug,
	}
	if err := s.repo.Create(b); err != nil {
		return nil, err
	}
	return b, nil
}

func (s *brandService) List() ([]models.Brand, error) {
	return s.repo.FindAll()
}

func (s *brandService) GetBySlug(slug string) (*models.Brand, error) {
	return s.repo.FindBySlug(slug)
}
