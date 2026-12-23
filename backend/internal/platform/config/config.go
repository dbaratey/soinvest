package config

import (
	"errors"
	"os"
	"strconv"
)

type Config struct {
	DatabaseURL    string
	HTTPAddr       string
	JWTSecret      string
	MigrationsPath string
	DadataAPIKey   string
	UploadDir      string
	SeedDemoUsers  bool
}

func Load() (Config, error) {
	c := Config{
		DatabaseURL:    env("DATABASE_URL", "postgres://soinvest:soinvest@localhost:55432/soinvest?sslmode=disable"),
		HTTPAddr:       env("HTTP_ADDR", "127.0.0.1:8093"),
		JWTSecret:      os.Getenv("JWT_SECRET"),
		MigrationsPath: env("MIGRATIONS_PATH", "migrations"),
		DadataAPIKey:   os.Getenv("DADATA_API_KEY"),
		UploadDir:      env("UPLOAD_DIR", "data/uploads"),
	}
	if len(c.JWTSecret) < 32 {
		return Config{}, errors.New("JWT_SECRET must be set to a unique secret of at least 32 bytes")
	}
	seed, err := strconv.ParseBool(env("SEED_DEMO_USERS", "false"))
	if err != nil {
		return Config{}, errors.New("SEED_DEMO_USERS must be true or false")
	}
	c.SeedDemoUsers = seed
	return c, nil
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
