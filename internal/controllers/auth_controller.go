package controllers

import (
	"net/http"
	"parfum-api/internal/dto"
	"parfum-api/internal/repositories"
	"parfum-api/internal/util"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type AuthController struct {
	adminRepo repositories.AdminRepository
}

func NewAuthController(ar repositories.AdminRepository) *AuthController {
	return &AuthController{adminRepo: ar}
}

func (ctl *AuthController) Login(c *gin.Context) {
	var req dto.AdminLoginDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid"})
		return
	}
	a, err := ctl.adminRepo.FindByUsername(req.Username)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(a.PasswordHash), []byte(req.Password)) != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	token, _ := util.CreateToken(a.ID, a.Username)
	c.JSON(http.StatusOK, gin.H{"token": token})
}
