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
	JWTSecret     string
	JWTExpiration time.Duration
	BcryptRounds  int
}

func LoadConfig() *Config {
	return &Config{
		Port:          getEnvAsInt("AUTH_PORT", 3001),
		DBHost:        getEnv("POSTGRES_HOST", "localhost"),
		DBPort:        getEnvAsInt("POSTGRES_PORT", 5432),
		DBUser:        getEnv("POSTGRES_USER", "postgres"),
		DBPassword:    getEnv("POSTGRES_PASSWORD", "postgres123"),
		DBName:        getEnv("POSTGRES_DB", "users_db"),
		RedisHost:     getEnv("REDIS_HOST", "localhost"),
		RedisPort:     getEnvAsInt("REDIS_PORT", 6379),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		JWTSecret:     getEnv("JWT_SECRET", "your_super_secret_jwt_key"),
		JWTExpiration: getEnvAsDuration("JWT_EXPIRATION", "7d"),
		BcryptRounds:  getEnvAsInt("BCRYPT_ROUNDS", 10),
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

func getEnvAsDuration(key, defaultValue string) time.Duration {
	valueStr := getEnv(key, defaultValue)
	
	// Parse duration strings like "7d", "24h", etc.
	if len(valueStr) > 0 {
		lastChar := valueStr[len(valueStr)-1]
		if lastChar == 'd' {
			days, _ := strconv.Atoi(valueStr[:len(valueStr)-1])
			return time.Duration(days) * 24 * time.Hour
		}
		
		duration, err := time.ParseDuration(valueStr)
		if err == nil {
			return duration
		}
	}
	
	return 7 * 24 * time.Hour // Default to 7 days
}