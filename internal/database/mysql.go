package database

import (
	"fmt"
	"log"
	"nextturn-backend/internal/config"
	"nextturn-backend/internal/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func Connect(cfg config.Config) *gorm.DB {
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser,
		cfg.DBPass,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
	)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("❌ Failed to connect to MySQL:", err)
	}
	autoMigrate(db)
	log.Println("✅ Connected to MySQL successfully!")
	return db
}

func autoMigrate(db *gorm.DB) {
	err := db.AutoMigrate(&models.User{})
	if err != nil {
		log.Println("❌ Migration failed:", err)
	} else {
		log.Println("📦 Migration successful: users table created/updated")
	}
}
