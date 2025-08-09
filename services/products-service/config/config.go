package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port          int
	DBHost        string
	DBPort        int
	DBUser        string
	DBPassword    string
	DBName        string
	RedisHost     string
	RedisPort     int
	RedisPassword string
	RedisTTL      time.Duration
	JWTSecret     string
}

func LoadConfig() *Config {
	return &Config{
		Port:          getEnvAsInt("PRODUCTS_PORT", 3009),
		DBHost:        getEnv("POSTGRES_HOST", "localhost"),
		DBPort:        getEnvAsInt("POSTGRES_PORT", 5432),
		DBUser:        getEnv("POSTGRES_USER", "postgres"),
		DBPassword:    getEnv("POSTGRES_PASSWORD", "postgres123"),
		DBName:        getEnv("POSTGRES_DB", "products_db"),
		RedisHost:     getEnv("REDIS_HOST", "localhost"),
		RedisPort:     getEnvAsInt("REDIS_PORT", 6379),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		RedisTTL:      time.Duration(getEnvAsInt("REDIS_TTL_MINUTES", 60)) * time.Minute,
		JWTSecret:     getEnv("JWT_SECRET", "your_super_secret_jwt_key"),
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