package main

import (
	"log"
	"nextturn-backend/internal/config"
	"nextturn-backend/internal/database"
	"nextturn-backend/internal/server"
)

func main() {
	cfg := config.Load()
	db := database.Connect(cfg)
	e := server.NewServer(cfg, db)
	log.Println("🚀 NextTurn Connect Backend running on port", cfg.Port)
	e.Logger.Fatal(e.Start(":" + cfg.Port))
}
