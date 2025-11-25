package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"qa-service/internal/config"
	"qa-service/internal/handler"
	"qa-service/internal/repository"
	"qa-service/internal/usecase"

	"github.com/go-chi/chi/v5"
)

func main() {
	logger := log.New(os.Stdout, "[qa-service] ", log.Lshortfile|log.LstdFlags)
	cfg := config.Load()

	repo := repository.New(cfg.DatabaseURL)
	uc := usecase.New(repo)
	h := handler.New(uc, logger)

	fmt.Printf("Starting HTTP server on %s", cfg.HTTPAddr)
	if err := http.ListenAndServe(cfg.HTTPAddr, registerRoutes(h)); err != nil {
		logger.Fatalf("HTTP server failed: %v", err)
	}
}

func registerRoutes(h *handler.Handler) http.Handler {
	r := chi.NewRouter()
	r.Use(h.LoggingMiddleware())

	r.Get("/questions", h.GetQuestionsHandlerFunc)
	r.Post("/question", h.CreateQuestionHandlerFunc)
	r.Get("/question/{id}", h.GetQuestionHandlerFunc)
	r.Delete("/question/{id}", h.DeleteQuestionHandlerFunc)

	r.Post("/questions/{id}/answer", h.CreateAnswerHandlerFunc)
	r.Get("/answers/{id}", h.GetAnswerHandlerFunc)
	r.Delete("/answers/{id}", h.DeleteAnswerHandlerFunc)

	return r
}
