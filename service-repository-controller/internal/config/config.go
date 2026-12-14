package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config holds application configuration loaded from environment variables.
type Config struct {
	AppPort       string
	GinMode       string
	DBDriver      string
	DBDSN         string
	JWTSecret     string
	JWTExpiration time.Duration
}

// Load reads configuration from environment variables (and an optional .env file).
func Load() (*Config, error) {
	// Ignore error if .env does not exist; rely on process environment variables.
	_ = godotenv.Load()

	expHours, err := parsePositiveIntEnv("JWT_EXPIRATION_HOURS", 24)
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		AppPort:       getEnv("APP_PORT", "8080"),
		GinMode:       getEnv("GIN_MODE", "debug"),
		DBDriver:      strings.ToLower(getEnv("DB_DRIVER", "sqlite")),
		DBDSN:         getEnv("DB_DSN", "app.db"),
		JWTSecret:     getEnv("JWT_SECRET", "dev-insecure-secret-change-in-production"),
		JWTExpiration: time.Duration(expHours) * time.Hour,
	}

	if cfg.DBDriver != "sqlite" && cfg.DBDriver != "postgres" {
		return nil, fmt.Errorf("unsupported DB_DRIVER %q: must be 'sqlite' or 'postgres'", cfg.DBDriver)
	}

	if cfg.DBDSN == "" {
		return nil, fmt.Errorf("DB_DSN must not be empty")
	}

	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET must not be empty")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return strings.TrimSpace(val)
	}
	return fallback
}

func parsePositiveIntEnv(key string, fallback int) (int, error) {
	raw, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(raw) == "" {
		return fallback, nil
	}
	v, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || v <= 0 {
		return 0, fmt.Errorf("%s must be a positive integer, got %q", key, raw)
	}
	return v, nil
}
