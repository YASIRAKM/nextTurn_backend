package server

import (
	"nextturn-backend/internal/config"
	"nextturn-backend/internal/middleware"
	"nextturn-backend/internal/routes"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

func NewServer(cfg config.Config, db *gorm.DB) *echo.Echo {
	e := echo.New()

	// // Middleware
	e.Use(middleware.CORS)

	// // Register routes
	routes.RegisterRoutes(e, db, cfg)

	return e
}
