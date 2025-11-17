package routes

import (
	"parfum-api/internal/controllers"
	"parfum-api/internal/middleware"
	"parfum-api/internal/repositories"
	"parfum-api/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterAPIRoutes(r *gin.Engine, db *gorm.DB) {
	// repositories
	brandRepo := repositories.NewBrandRepository(db)
	perfumeRepo := repositories.NewPerfumeRepository(db)
	adminRepo := repositories.NewAdminRepository(db)

	// services
	brandSvc := services.NewBrandService(brandRepo)
	perfumeSvc := services.NewPerfumeService(perfumeRepo)

	// controllers
	brandCtl := controllers.NewBrandController(brandSvc)
	perfumeCtl := controllers.NewPerfumeController(perfumeSvc)
	authCtl := controllers.NewAuthController(adminRepo) // requires constructor NewAuthController

	api := r.Group("/api")
	{
		api.GET("/perfumes", perfumeCtl.ListPublic)
		api.GET("/perfumes/:slug", perfumeCtl.GetBySlug)
	}

	admin := r.Group("/api/admin")
	{
		// auth
		admin.POST("/login", authCtl.Login)

		// protected admin routes
		admin.GET("/brands", middleware.AdminAuthMiddleware(), brandCtl.List)
		admin.POST("/brands", middleware.AdminAuthMiddleware(), brandCtl.Create)

		admin.GET("/perfumes", middleware.AdminAuthMiddleware(), perfumeCtl.AdminList)
		admin.POST("/perfumes", middleware.AdminAuthMiddleware(), perfumeCtl.Create)
		admin.PUT("/perfumes/:id", middleware.AdminAuthMiddleware(), perfumeCtl.Update)
		admin.DELETE("/perfumes/:id", middleware.AdminAuthMiddleware(), perfumeCtl.Delete)
	}
}
