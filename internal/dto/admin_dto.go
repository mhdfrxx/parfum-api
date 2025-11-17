package dto

// Untuk login admin
type AdminLoginDTO struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// Untuk membuat admin baru (opsional, jika ada fitur register admin)
type CreateAdminDTO struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}
