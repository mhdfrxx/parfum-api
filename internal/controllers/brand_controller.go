package controllers

import (
	"net/http"
	"parfum-api/internal/dto"
	"parfum-api/internal/services"

	"github.com/gin-gonic/gin"
)

type BrandController struct {
	service services.BrandService
}

func NewBrandController(s services.BrandService) *BrandController {
	return &BrandController{service: s}
}

func (ctl *BrandController) Create(c *gin.Context) {
	var req dto.CreateBrandDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid"})
		return
	}
	b, err := ctl.service.Create(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": b})
}

func (ctl *BrandController) List(c *gin.Context) {
	list, err := ctl.service.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list})
}
