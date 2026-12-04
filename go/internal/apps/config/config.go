package config

import (
	"os"

	"github.com/joho/godotenv"
)

func Load() { _ = godotenv.Load() }

func Get(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
