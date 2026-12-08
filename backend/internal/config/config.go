package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config holds runtime configuration loaded from environment variables.
type Config struct {
	AppEnv         string
	AppPort        string
	Timezone       *time.Location
	DatabaseURL    string
	JWTSecret      string
	AccessTTL      time.Duration
	RefreshTTL     time.Duration
	ReadTimeout    time.Duration
	WriteTimeout   time.Duration
}

// Load reads environment variables and applies safe local defaults.
func Load() (Config, error) {
	tzName := getEnv("APP_TIMEZONE", "Asia/Jakarta")
	loc, err := time.LoadLocation(tzName)
	if err != nil {
		return Config{}, fmt.Errorf("invalid APP_TIMEZONE %q: %w", tzName, err)
	}

	accessMinutes := getEnvInt("JWT_ACCESS_TTL_MINUTES", 60)
	refreshHours := getEnvInt("JWT_REFRESH_TTL_HOURS", 720)

	return Config{
		AppEnv:       getEnv("APP_ENV", "development"),
		AppPort:      getEnv("APP_PORT", "8080"),
		Timezone:     loc,
		DatabaseURL:  getEnv("DATABASE_URL", "postgres://payroll:payroll_secret@localhost:5432/factory_payroll?sslmode=disable"),
		JWTSecret:    getEnv("JWT_SECRET", "dev-only-secret-change-in-prod"),
		AccessTTL:    time.Duration(accessMinutes) * time.Minute,
		RefreshTTL:   time.Duration(refreshHours) * time.Hour,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
	}, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}
