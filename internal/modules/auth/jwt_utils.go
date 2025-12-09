package auth

import (
	"time"
	"nextturn-backend/internal/config"

	"github.com/golang-jwt/jwt/v5"
)


func GenerateAccessToken(userId uint, role string, cfg config.Config) (string, error){
	claims := jwt.MapClaims{
		"id": userId,
		"role": role,
		"exp":  time.Now().Add(time.Minute * 30).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return  token.SignedString([]byte(cfg.JWTSecret))
}

func GenerateRefreshToken(userId uint,cfg config.Config) (string, error){

	claims := jwt.MapClaims{
		"id": userId,
		"exp":  time.Now().Add(time.Hour * 24 *7).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return  token.SignedString([]byte(cfg.JWTSecret))
	}
