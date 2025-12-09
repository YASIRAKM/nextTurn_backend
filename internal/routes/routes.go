package routes

import (
	"nextturn-backend/internal/config"
	"nextturn-backend/internal/modules/auth"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

func RegisterRoutes(e *echo.Echo, db *gorm.DB, cfg config.Config) {
	// authRepo := auth.New
	authRepo := auth.NewAuthRepository(db)
	authService := auth.NewAuthService(authRepo)
	authHandler := auth.NewAuthHandler(authService,cfg)

	// Auth routes
	e.POST("/register", authHandler.Register)
	e.POST("/login", authHandler.Login)
	e.POST("/refresToken", authHandler.RefreshToken)
}
