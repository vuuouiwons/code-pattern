package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all application runtime configuration loaded from environment variables.
type Config struct {
	AppPort        string
	GinMode        string
	DBDriver       string
	DBDSN          string
	JWTSecret      string
	JWTExpiration  time.Duration
}

// Load reads environment variables (with optional .env file support) and returns a validated Config.
func Load() (*Config, error) {
	// Load .env if present; ignore error when running in environments using native env vars.
	_ = godotenv.Load()

	expHours, err := strconv.Atoi(getEnv("JWT_EXPIRATION_HOURS", "24"))
	if err != nil || expHours <= 0 {
		return nil, fmt.Errorf("invalid JWT_EXPIRATION_HOURS: must be a positive integer")
	}

	jwtSecret := getEnv("JWT_SECRET", "dev-secret-change-in-production-32chars")
	if len(jwtSecret) < 16 {
		return nil, fmt.Errorf("JWT_SECRET must be at least 16 characters")
	}

	return &Config{
		AppPort:       getEnv("APP_PORT", "8080"),
		GinMode:       getEnv("GIN_MODE", "debug"),
		DBDriver:      getEnv("DB_DRIVER", "sqlite"),
		DBDSN:         getEnv("DB_DSN", "app.db"),
		JWTSecret:     jwtSecret,
		JWTExpiration: time.Duration(expHours) * time.Hour,
	}, nil
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return fallback
}
