package routes

import (
	"github.com/gin-api/internal/delivery/http/handlers"
	"github.com/gin-api/internal/middleware"
	"github.com/gin-api/internal/repository"
	"github.com/gin-api/internal/usecase"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRoutes(router *gin.Engine, db *gorm.DB, jwtSecret string) {
	userRepo := repository.NewMockUserRepository()
	userUsecase := usecase.NewUserUsecase(userRepo)

	v1 := router.Group("/api/v1")
	{
		// public routes
		v1.GET("/health", handlers.HealthCheck)

		// protected routes
		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware(jwtSecret))
		{
			handlers.NewUserHandler(protected, userUsecase)
			// TODO: เพิ่ม workspace, space, list, task routes ตรงนี้
		}
	}
}
