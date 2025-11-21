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

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.Handle("/questions", loggingMiddleware(h.log, http.HandlerFunc(h.handleQuestions)))
	mux.Handle("/questions/", loggingMiddleware(h.log, http.HandlerFunc(h.handleQuestionWithSubroutes)))
	mux.Handle("/answers", loggingMiddleware(h.log, http.HandlerFunc(h.handleAnswerByID)))
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func (h *Handler) handleQuestions(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.listQuestions(w)
	case http.MethodPost:
		h.createQuestion(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (h *Handler) listQuestions(w http.ResponseWriter) {
	var questions []models.Question
	if err := h.db.Order("created_at DESC").Find(&questions).Error; err != nil {
		h.log.Println("listQuestions: ", err)
		writeError(w, http.StatusInternalServerError, "internal error")
	}
	writeJSON(w, http.StatusOK, questions)
}

type createQuestionRequest struct {
	Text string `json:"text"`
}

func (h *Handler) createQuestion(w http.ResponseWriter, r *http.Request) {
	var req createQuestionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if strings.TrimSpace(req.Text) == "" {
		writeError(w, http.StatusBadRequest, "text is required")
		return
	}

	q := models.Question{
		Text:      req.Text,
		CreatedAt: time.Now().UTC(),
	}

	if err := h.db.Create(&q).Error; err != nil {
		h.log.Println("createQuestion: ", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusCreated, q)
}

func (h *Handler) handleQuestionWithSubroutes(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/questions/")
	if path == "" {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	if strings.HasSuffix(path, "/answers") || strings.HasSuffix(path, "/answers/") {
		idPart := strings.TrimSuffix(path, "/answers")
		idPart = strings.TrimSuffix(idPart, "/")
		h.handleAnswersForQuestion(w, r, idPart)
		return
	}

	idStr := strings.Trim(path, "/")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid question ID")
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.getQuestion(w, uint(id))
	case http.MethodDelete:
		h.deleteQuestion(w, uint(id))
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (h *Handler) getQuestion(w http.ResponseWriter, id uint) {
	var q models.Question
	if err := h.db.Preload("Answers").First(&q, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeError(w, http.StatusNotFound, "question not found")
			return
		}
		h.log.Println("getQuestion: ", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusOK, q)
}

func (h *Handler) deleteQuestion(w http.ResponseWriter, id uint) {
	if err := h.db.Delete(&models.Question{}, id).Error; err != nil {
		h.log.Println("deleteQuestion: ", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ---------- /questions/{id}/answers (create) ----------

type createAnswerRequest struct {
	UserID string `json:"user_id"`
	Text   string `json:"text"`
}

func (h *Handler) handleAnswersForQuestion(w http.ResponseWriter, r *http.Request, questionIDStr string) {
	id, err := strconv.Atoi(questionIDStr)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid question id")
		return
	}

	switch r.Method {
	case http.MethodPost:
		h.createAnswer(w, r, uint(id))
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (h *Handler) createAnswer(w http.ResponseWriter, r *http.Request, questionID uint) {
	// Проверяем, что вопрос существует
	var q models.Question
	if err := h.db.First(&q, questionID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeError(w, http.StatusNotFound, "question not found")
			return
		}
		h.log.Println("createAnswer (load question):", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	var req createAnswerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	if strings.TrimSpace(req.UserID) == "" || strings.TrimSpace(req.Text) == "" {
		writeError(w, http.StatusBadRequest, "user_id and text are required")
		return
	}

	a := models.Answer{
		QuestionID: questionID,
		UserID:     req.UserID,
		Text:       req.Text,
		CreatedAt:  time.Now().UTC(),
	}

	if err := h.db.Create(&a).Error; err != nil {
		h.log.Println("createAnswer:", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	writeJSON(w, http.StatusCreated, a)
}

// ---------- /answers/{id} (get + delete) ----------

func (h *Handler) handleAnswerByID(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/answers/")
	idStr := strings.Trim(path, "/")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid answer id")
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.getAnswer(w, uint(id))
	case http.MethodDelete:
		h.deleteAnswer(w, uint(id))
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (h *Handler) getAnswer(w http.ResponseWriter, id uint) {
	var a models.Answer
	if err := h.db.First(&a, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeError(w, http.StatusNotFound, "answer not found")
			return
		}
		h.log.Println("getAnswer:", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (h *Handler) deleteAnswer(w http.ResponseWriter, id uint) {
	if err := h.db.Delete(&models.Answer{}, id).Error; err != nil {
		h.log.Println("deleteAnswer:", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
