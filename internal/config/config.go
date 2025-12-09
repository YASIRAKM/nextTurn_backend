package config

import "os"

type Config struct {
	DBUser     string
	DBPass     string
	DBHost   string
	DBPort   string
	DBName   string
	JWTSecret string
	Port     string
}
func Load() Config {	
	return  Config{
		DBUser:   getEnv("DB_USER", "nextTurn_connect_severalto"),
		DBPass:   getEnv("DB_PASS", "bf2be15274e6c62c673bf0f281526d4d6df7a1da"),
		DBHost:   getEnv("DB_HOST", "2h87ff.h.filess.io"),
		DBPort:   getEnv("DB_PORT", "3307"),
		DBName:   getEnv("DB_NAME", "nextTurn_connect_severalto"),
		JWTSecret: getEnv("JWT_SECRET", "SecretKeyForJWTSigning"),
		Port:      getEnv("PORT", "8080"),
	}

}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}		
	return fallback
}