package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	DatabaseURL string
}

func Load() (Config, error) {
	_ = godotenv.Load()

	cfg := Config{
		Port: getenv("APP_PORT", "3000"),
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		host := getenv("POSTGRES_HOST", "localhost")
		port := getenv("POSTGRES_PORT", "5432")
		user := os.Getenv("POSTGRES_USER")
		password := os.Getenv("POSTGRES_PASSWORD")
		db := os.Getenv("POSTGRES_DB")

		if user == "" || password == "" || db == "" {
			return cfg, fmt.Errorf("DATABASE_URL or POSTGRES_USER/POSTGRES_PASSWORD/POSTGRES_DB are required")
		}

		dbURL = fmt.Sprintf(
			"postgres://%s:%s@%s:%s/%s?sslmode=disable",
			user, password, host, port, db,
		)
	}

	cfg.DatabaseURL = dbURL

	return cfg, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
