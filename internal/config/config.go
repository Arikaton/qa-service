package config

import (
	"log"
	"os"
)

type Config struct {
	DatabaseURL string
	HTTPAddr    string
}

func Load() Config {
	cfg := Config{
		DatabaseURL: getEnv("DATABASE_URL", "postgres://postgres:postgres@db:5432/qa?sslmode=disable"),
		HTTPAddr:    getEnv("HTTP_ADDR", ":8080"),
	}
	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}
	return cfg
}

func getEnv(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}
