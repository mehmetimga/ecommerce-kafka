package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port         int
	DBHost       string
	DBPort       int
	DBUser       string
	DBPassword   string
	DBName       string
	JWTSecret    string
	KafkaBrokers string
	KafkaGroupID string
}

func LoadConfig() *Config {
	return &Config{
		Port:         getEnvAsInt("STOCK_PORT", 3008),
		DBHost:       getEnv("POSTGRES_HOST", "localhost"),
		DBPort:       getEnvAsInt("POSTGRES_PORT", 5432),
		DBUser:       getEnv("POSTGRES_USER", "postgres"),
		DBPassword:   getEnv("POSTGRES_PASSWORD", "postgres123"),
		DBName:       getEnv("POSTGRES_DB", "stock_db"),
		JWTSecret:    getEnv("JWT_SECRET", "your_super_secret_jwt_key"),
		KafkaBrokers: getEnv("KAFKA_BROKER", "localhost:9092"),
		KafkaGroupID: getEnv("KAFKA_GROUP_ID", "stock-service-group"),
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