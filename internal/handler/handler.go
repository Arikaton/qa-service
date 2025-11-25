package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"qa-service/internal/entities"
	"qa-service/internal/handler/models"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

type Handler struct {
	usecase Usecase
	logger  *log.Logger
}

func New(u Usecase, l *log.Logger) *Handler {
	return &Handler{usecase: u, logger: l}
}

type Usecase interface {
	GetQuestion(ctx context.Context, id int) (*entities.Question, error)
	GetQuestions(ctx context.Context) ([]*entities.Question, error)
	CreateQuestion(ctx context.Context, text string) error
	DeleteQuestion(ctx context.Context, id int) error
	CreateAnswer(ctx context.Context, id int, text, userId string) error
	GetAnswer(ctx context.Context, id int) (*entities.Answer, error)
	DeleteAnswer(ctx context.Context, id int) error
}

type errorResponse struct {
	Message string
}

func (h *Handler) LoggingMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			h.logger.Printf("%s %s %s\n", r.Method, r.URL.Path, r.RemoteAddr)
			next.ServeHTTP(w, r)
			h.logger.Printf("Completed in %v\n", time.Since(start))
		})
	}
}

func (h *Handler) CreateQuestionHandlerFunc(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req models.CreateQuestionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, &errorResponse{Message: fmt.Sprintf("invalid json %s", err)})
		return
	}
	if strings.TrimSpace(req.Text) == "" {
		writeJSON(w, http.StatusBadRequest, &errorResponse{Message: "text shouldn't be empty"})
		return
	}

	err := h.usecase.CreateQuestion(ctx, req.Text)
	if err != nil {
		h.logger.Printf("failed to create a question: %s\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (h *Handler) DeleteQuestionHandlerFunc(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := getId(r)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, &errorResponse{Message: "id should be greater then 0"})
		return
	}

	err = h.usecase.DeleteQuestion(ctx, id)
	if err != nil {
		h.logger.Printf("failed to delete question: %s\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (h *Handler) GetQuestionHandlerFunc(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := getId(r)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, &errorResponse{Message: "id should be greater then 0"})
		return
	}

	question, err := h.usecase.GetQuestion(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if err != nil {
		h.logger.Printf("failed to get question: %s\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, question)
}

func (h *Handler) GetQuestionsHandlerFunc(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	questions, err := h.usecase.GetQuestions(ctx)
	if err != nil {
		h.logger.Printf("failed to get quesetions")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, questions)
}

func (h *Handler) CreateAnswerHandlerFunc(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := getId(r)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, &errorResponse{Message: "id should be greater then 0"})
		return
	}

	var req models.CreateAnswerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, &errorResponse{Message: fmt.Sprintf("invalid json %s", err)})
		return
	}

	if strings.TrimSpace(req.Text) == "" {
		writeJSON(w, http.StatusBadRequest, &errorResponse{Message: "text shouldn't be empty"})
		return
	}

	err = h.usecase.CreateAnswer(ctx, id, req.Text, req.UserID)
	if err != nil {
		h.logger.Printf("failed to create answer: %s\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (h *Handler) DeleteAnswerHandlerFunc(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := getId(r)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, &errorResponse{Message: "id should be greater then 0"})
		return
	}

	err = h.usecase.DeleteAnswer(ctx, id)
	if err != nil {
		h.logger.Printf("failed to delete answer: %s\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (h *Handler) GetAnswerHandlerFunc(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, err := getId(r)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, &errorResponse{Message: "id should be greater then 0"})
		return
	}
	answer, err := h.usecase.GetAnswer(ctx, id)
	if errors.Is(gorm.ErrRecordNotFound, err) {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if err != nil {
		h.logger.Printf("failed to get answer: %s\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, answer)
}

func getId(r *http.Request) (int, error) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	return id, err
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
