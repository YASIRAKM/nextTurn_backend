package routes

import (
	"nextturn-backend/internal/config"
	"nextturn-backend/internal/middleware"
	"nextturn-backend/internal/modules/auth"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

func RegisterRoutes(e *echo.Echo, db *gorm.DB, cfg config.Config) {
	//groups
	authGroup := e.Group("/api/auth")

	authGroup.Use(middleware.DecryptPayload)
	authGroup.Use(middleware.RequestLogger)
	// authRepo := auth.New
	authRepo := auth.NewAuthRepository(db)
	authService := auth.NewAuthService(authRepo)
	authHandler := auth.NewAuthHandler(authService, cfg)

	// Auth routes
	authGroup.POST("/register", authHandler.Register)
	authGroup.POST("/login", authHandler.Login)
	authGroup.POST("/refreshToken", authHandler.RefreshToken)
}
