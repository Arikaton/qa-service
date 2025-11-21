package http

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"qa-service/internal/models"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

type Handler struct {
	db  *gorm.DB
	log *log.Logger
}

func NewHandler(db *gorm.DB, logger *log.Logger) *Handler {
	return &Handler{db: db, log: logger}
}

func loggingMiddleware(logger *log.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		logger.Printf("%s %s %s", r.Method, r.URL.Path, r.RemoteAddr)
		next.ServeHTTP(w, r)
		logger.Printf("Completed in %v", time.Since(start))
	})
}

type AppError struct {
	Status  int
	Message string
}

func (e *AppError) Error() string {
	return e.Message
}

// Новый тип хендлера, возвращающий ошибку
// вместо обычного http.HandlerFunc
type AppHandlerFunc func(w http.ResponseWriter, r *http.Request) *AppError

func errorMiddleware(next AppHandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := next(w, r); err != nil {
			writeJSON(w, err.Status, map[string]string{"error": err.Message})
		}
	})
}

// Обновляем регистрацию маршрутов
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.Handle("/questions", loggingMiddleware(h.log, errorMiddleware(h.handleQuestions)))
	mux.Handle("/questions/", loggingMiddleware(h.log, errorMiddleware(h.handleQuestionWithSubroutes)))
	mux.Handle("/answers", loggingMiddleware(h.log, errorMiddleware(h.handleAnswerByID)))
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func (h *Handler) handleQuestions(w http.ResponseWriter, r *http.Request) *AppError {
	switch r.Method {
	case http.MethodGet:
		return h.listQuestions(w)
	case http.MethodPost:
		return h.createQuestion(w, r)
	default:
		return &AppError{Status: http.StatusMethodNotAllowed, Message: "method not allowed"}
	}
}

func (h *Handler) listQuestions(w http.ResponseWriter) *AppError {
	var questions []models.Question
	if err := h.db.Order("created_at DESC").Find(&questions).Error; err != nil {
		h.log.Println("listQuestions: ", err)
		return &AppError{Status: http.StatusInternalServerError, Message: "internal error"}
	}
	writeJSON(w, http.StatusOK, questions)
	return nil
}

type createQuestionRequest struct {
	Text string `json:"text"`
}

func (h *Handler) createQuestion(w http.ResponseWriter, r *http.Request) *AppError {
	var req createQuestionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return &AppError{Status: http.StatusBadRequest, Message: "invalid JSON"}
	}
	if strings.TrimSpace(req.Text) == "" {
		return &AppError{Status: http.StatusBadRequest, Message: "text is required"}
	}

	q := models.Question{
		Text:      req.Text,
		CreatedAt: time.Now().UTC(),
	}

	if err := h.db.Create(&q).Error; err != nil {
		h.log.Println("createQuestion: ", err)
		return &AppError{Status: http.StatusInternalServerError, Message: "internal error"}
	}

	writeJSON(w, http.StatusCreated, q)
	return nil
}

func (h *Handler) handleQuestionWithSubroutes(w http.ResponseWriter, r *http.Request) *AppError {
	path := strings.TrimPrefix(r.URL.Path, "/questions/")
	if path == "" {
		return &AppError{Status: http.StatusNotFound, Message: "not found"}
	}

	if strings.HasSuffix(path, "/answers") || strings.HasSuffix(path, "/answers/") {
		idPart := strings.TrimSuffix(path, "/answers")
		idPart = strings.TrimSuffix(idPart, "/")
		return h.handleAnswersForQuestion(w, r, idPart)
	}

	idStr := strings.Trim(path, "/")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		return &AppError{Status: http.StatusBadRequest, Message: "invalid question ID"}
	}

	switch r.Method {
	case http.MethodGet:
		return h.getQuestion(w, uint(id))
	case http.MethodDelete:
		return h.deleteQuestion(w, uint(id))
	default:
		return &AppError{Status: http.StatusMethodNotAllowed, Message: "method not allowed"}
	}
}

func (h *Handler) getQuestion(w http.ResponseWriter, id uint) *AppError {
	var q models.Question
	if err := h.db.Preload("Answers").First(&q, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &AppError{Status: http.StatusNotFound, Message: "question not found"}
		}
		h.log.Println("getQuestion: ", err)
		return &AppError{Status: http.StatusInternalServerError, Message: "internal error"}
	}

	writeJSON(w, http.StatusOK, q)
	return nil
}

func (h *Handler) deleteQuestion(w http.ResponseWriter, id uint) *AppError {
	if err := h.db.Delete(&models.Question{}, id).Error; err != nil {
		h.log.Println("deleteQuestion: ", err)
		return &AppError{Status: http.StatusInternalServerError, Message: "internal error"}
	}

	w.WriteHeader(http.StatusNoContent)
	return nil
}

// ---------- /questions/{id}/answers (create) ----------

type createAnswerRequest struct {
	UserID string `json:"user_id"`
	Text   string `json:"text"`
}

func (h *Handler) handleAnswersForQuestion(w http.ResponseWriter, r *http.Request, questionIDStr string) *AppError {
	id, err := strconv.Atoi(questionIDStr)
	if err != nil || id <= 0 {
		return &AppError{Status: http.StatusBadRequest, Message: "invalid question id"}
	}

	switch r.Method {
	case http.MethodPost:
		return h.createAnswer(w, r, uint(id))
	default:
		return &AppError{Status: http.StatusMethodNotAllowed, Message: "method not allowed"}
	}
}

func (h *Handler) createAnswer(w http.ResponseWriter, r *http.Request, questionID uint) *AppError {
	var q models.Question
	if err := h.db.First(&q, questionID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &AppError{Status: http.StatusNotFound, Message: "question not found"}
		}
		h.log.Println("createAnswer (load question):", err)
		return &AppError{Status: http.StatusInternalServerError, Message: "internal error"}
	}

	var req createAnswerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return &AppError{Status: http.StatusBadRequest, Message: "invalid JSON"}
	}

	if strings.TrimSpace(req.UserID) == "" || strings.TrimSpace(req.Text) == "" {
		return &AppError{Status: http.StatusBadRequest, Message: "user_id and text are required"}
	}

	a := models.Answer{
		QuestionID: questionID,
		UserID:     req.UserID,
		Text:       req.Text,
		CreatedAt:  time.Now().UTC(),
	}

	if err := h.db.Create(&a).Error; err != nil {
		h.log.Println("createAnswer:", err)
		return &AppError{Status: http.StatusInternalServerError, Message: "internal error"}
	}

	writeJSON(w, http.StatusCreated, a)
	return nil
}

// ---------- /answers/{id} (get + delete) ----------

func (h *Handler) handleAnswerByID(w http.ResponseWriter, r *http.Request) *AppError {
	path := strings.TrimPrefix(r.URL.Path, "/answers/")
	idStr := strings.Trim(path, "/")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		return &AppError{Status: http.StatusBadRequest, Message: "invalid answer id"}
	}

	switch r.Method {
	case http.MethodGet:
		return h.getAnswer(w, uint(id))
	case http.MethodDelete:
		return h.deleteAnswer(w, uint(id))
	default:
		return &AppError{Status: http.StatusMethodNotAllowed, Message: "method not allowed"}
	}
}

func (h *Handler) getAnswer(w http.ResponseWriter, id uint) *AppError {
	var a models.Answer
	if err := h.db.First(&a, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &AppError{Status: http.StatusNotFound, Message: "answer not found"}
		}
		h.log.Println("getAnswer:", err)
		return &AppError{Status: http.StatusInternalServerError, Message: "internal error"}
	}
	writeJSON(w, http.StatusOK, a)
	return nil
}

func (h *Handler) deleteAnswer(w http.ResponseWriter, id uint) *AppError {
	if err := h.db.Delete(&models.Answer{}, id).Error; err != nil {
		h.log.Println("deleteAnswer:", err)
		return &AppError{Status: http.StatusInternalServerError, Message: "internal error"}
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
