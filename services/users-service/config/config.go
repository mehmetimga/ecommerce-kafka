package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port       int
	DBHost     string
	DBPort     int
	DBUser     string
	DBPassword string
	DBName     string
	JWTSecret  string
}

func LoadConfig() *Config {
	return &Config{
		Port:       getEnvAsInt("USERS_PORT", 3010),
		DBHost:     getEnv("POSTGRES_HOST", "localhost"),
		DBPort:     getEnvAsInt("POSTGRES_PORT", 5432),
		DBUser:     getEnv("POSTGRES_USER", "postgres"),
		DBPassword: getEnv("POSTGRES_PASSWORD", "postgres123"),
		DBName:     getEnv("POSTGRES_DB", "users_db"),
		JWTSecret:  getEnv("JWT_SECRET", "your_super_secret_jwt_key"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}
	return defaultValue
}