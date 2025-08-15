package config

import (
    "os"
    "strconv"
)

type Config struct {
    Port         string
    Environment  string
    DatabaseURL  string
    RedisURL     string
    JWTSecret    string
    JWTExpiry    int
}

func LoadConfig() *Config {
    jwtExpiry, _ := strconv.Atoi(getEnv("JWT_EXPIRY_HOURS", "24"))

    return &Config{
        Port:        getEnv("PORT", "8080"),
        Environment: getEnv("ENVIRONMENT", "development"),
        DatabaseURL: getEnv("DATABASE_URL", "postgres://user:password@localhost:5432/backend_db?sslmode=disable"),
        RedisURL:    getEnv("REDIS_URL", "redis://localhost:6379"),
        JWTSecret:   getEnv("JWT_SECRET", "your-super-secret-key"),
        JWTExpiry:   jwtExpiry,
    }
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}
