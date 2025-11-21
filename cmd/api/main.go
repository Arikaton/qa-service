package main

import (
	"log"
	"net/http"
	"os"

	appconfig "qa-service/internal/config"
	appdb "qa-service/internal/db"
	apphttp "qa-service/internal/http"
)

func main() {
	logger := log.New(os.Stdout, "[qa-service] ", log.Lshortfile|log.LstdFlags)

	cfg := appconfig.Load()

	db, err := appdb.Open(cfg.DatabaseURL)

	if err != nil {
		logger.Fatalf("failed to conntect db: %v", err)
	}

	mux := http.NewServeMux()
	handler := apphttp.NewHandler(db, logger)
	handler.RegisterRoutes(mux)

	logger.Printf("Starting HTTP server on %s", cfg.HTTPAddr)
	if err := http.ListenAndServe(cfg.HTTPAddr, mux); err != nil {
		logger.Fatalf("HTTP server failed: %v", err)
	}
}
