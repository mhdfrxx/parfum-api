package dto

type CreatePerfumeDTO struct {
	Name        string  `form:"name" binding:"required"`
	Slug        string  `form:"slug"`
	Price       float64 `form:"price"`
	Description string  `form:"description"`
	Notes       string  `form:"notes"`
	BrandID     uint    `form:"brand_id"`
}

type UpdatePerfumeDTO struct {
	Name        *string  `json:"name"`
	Description *string  `json:"description"`
	Price       *float64 `json:"price"`
	Notes       *string  `json:"notes"`
	ImagePath   *string  `json:"image_path"`
	BrandID     *uint    `json:"brand_id"`
	Slug        *string  `json:"slug"`
}
