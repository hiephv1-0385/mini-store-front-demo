package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds the application configuration
type Config struct {
	Port       int
	DBPath     string
	JWTSecret  string
	CORSOrigin string
	Env        string
}

// Load reads configuration from environment variables with defaults
func Load() (*Config, error) {
	cfg := &Config{
		Port:       8080,
		DBPath:     "./db/store.db",
		JWTSecret:  "",
		CORSOrigin: "http://localhost:3000",
		Env:        "development",
	}

	// Load PORT
	if portStr := os.Getenv("PORT"); portStr != "" {
		port, err := strconv.Atoi(portStr)
		if err != nil {
			return nil, fmt.Errorf("invalid PORT value: %w", err)
		}
		cfg.Port = port
	}

	// Load DB_PATH
	if dbPath := os.Getenv("DB_PATH"); dbPath != "" {
		cfg.DBPath = dbPath
	}

	// Load JWT_SECRET (required)
	if jwtSecret := os.Getenv("JWT_SECRET"); jwtSecret != "" {
		cfg.JWTSecret = jwtSecret
	} else {
		return nil, fmt.Errorf("JWT_SECRET environment variable is required")
	}

	// Validate JWT secret length
	if len(cfg.JWTSecret) < 32 {
		return nil, fmt.Errorf("JWT_SECRET must be at least 32 characters long")
	}

	// Load CORS_ORIGIN
	if corsOrigin := os.Getenv("CORS_ORIGIN"); corsOrigin != "" {
		cfg.CORSOrigin = corsOrigin
	}

	// Load ENV
	if env := os.Getenv("ENV"); env != "" {
		cfg.Env = env
	}

	return cfg, nil
}
