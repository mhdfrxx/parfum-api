package controllers

import (
	"fmt"
	"net/http"
	"parfum-api/internal/dto"
	"parfum-api/internal/services"
	"parfum-api/internal/util"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type PerfumeController struct {
	service services.PerfumeService
}

func NewPerfumeController(s services.PerfumeService) *PerfumeController {
	return &PerfumeController{service: s}
}

func (ctl *PerfumeController) ListPublic(c *gin.Context) {
	q := c.Query("q")
	list, err := ctl.service.List(q)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list})
}

func (ctl *PerfumeController) GetBySlug(c *gin.Context) {
	slug := c.Param("slug")
	p, err := ctl.service.GetBySlug(slug)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": p})
}

func (ctl *PerfumeController) AdminList(c *gin.Context) {
	list, err := ctl.service.List("")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list})
}

func (ctl *PerfumeController) Create(c *gin.Context) {
	name := c.PostForm("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name required"})
		return
	}
	desc := c.PostForm("description")
	notes := c.PostForm("notes")
	priceStr := c.PostForm("price")
	brandIDStr := c.PostForm("brand_id")

	var price float64
	if priceStr != "" {
		if v, err := strconv.ParseFloat(priceStr, 64); err == nil {
			price = v
		}
	}
	var brandID uint
	if brandIDStr != "" {
		if v, err := strconv.Atoi(brandIDStr); err == nil {
			brandID = uint(v)
		}
	}

	// handle file upload
	file, err := c.FormFile("image")
	imagePath := ""
	if err == nil && file != nil {
		uploads := "./uploads"
		_ = util.MakeDirIfNotExists(uploads) // helper in util
		ext := strings.ToLower(filepath.Ext(file.Filename))
		nameFile := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
		dst := filepath.Join(uploads, nameFile)
		if err := c.SaveUploadedFile(file, dst); err == nil {
			imagePath = "/uploads/" + nameFile
		}
	}

	dtoObj := dto.CreatePerfumeDTO{
		Name:        name,
		Slug:        util.Slugify(name),
		Price:       price,
		Description: desc,
		Notes:       notes,
		BrandID:     brandID,
	}

	p, err := ctl.service.Create(dtoObj, imagePath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": p})
}

func (ctl *PerfumeController) Update(c *gin.Context) {
	idStr := c.Param("id")
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	id := uint(id64)

	var update dto.UpdatePerfumeDTO
	if name := c.PostForm("name"); name != "" {
		update.Name = &name
	}
	if desc := c.PostForm("description"); desc != "" {
		update.Description = &desc
	}
	if notes := c.PostForm("notes"); notes != "" {
		update.Notes = &notes
	}
	if priceStr := c.PostForm("price"); priceStr != "" {
		if v, err := strconv.ParseFloat(priceStr, 64); err == nil {
			update.Price = &v
		}
	}
	if brandIDStr := c.PostForm("brand_id"); brandIDStr != "" {
		if v, err := strconv.Atoi(brandIDStr); err == nil {
			u := uint(v)
			update.BrandID = &u
		}
	}

	// file
	file, err := c.FormFile("image")
	imagePath := ""
	if err == nil && file != nil {
		uploads := "./uploads"
		_ = util.MakeDirIfNotExists(uploads)
		ext := strings.ToLower(filepath.Ext(file.Filename))
		nameFile := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
		dst := filepath.Join(uploads, nameFile)
		if err := c.SaveUploadedFile(file, dst); err == nil {
			imagePath = "/uploads/" + nameFile
		}
	}

	p, err := ctl.service.Update(id, update, imagePath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": p})
}

func (ctl *PerfumeController) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	id := uint(id64)

	if err := ctl.service.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
