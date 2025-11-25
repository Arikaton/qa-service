package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"qa-service/internal/entities"
	"qa-service/internal/handler/models"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"gorm.io/gorm"
)

var (
	logger = log.New(os.Stdout, "[test]", log.Lshortfile)
)

func TestHandler_CreateQuestionHandlerFunc(t *testing.T) {
	ctrl := gomock.NewController(t)

	cases := map[string]struct {
		wantStatus int
		times      int
		repoErr    error
		text       string
	}{
		"ok": {
			wantStatus: http.StatusCreated,
			times:      1,
			text:       "to be or not to be?",
		},
		"empty text": {
			wantStatus: http.StatusBadRequest,
			times:      0,
			text:       "",
		},
		"repository error": {
			wantStatus: http.StatusInternalServerError,
			repoErr:    fmt.Errorf("test error"),
			text:       "to be or not to be?",
			times:      1,
		},
	}

	for k, v := range cases {
		t.Run(k, func(t *testing.T) {
			body, err := json.Marshal(&models.CreateQuestionRequest{Text: v.text})
			assert.NoError(t, err)
			req := httptest.NewRequest(http.MethodPost, "/question", bytes.NewBuffer(body))

			mockUsecase := NewMockUsecase(ctrl)
			mockUsecase.EXPECT().CreateQuestion(gomock.Any(), v.text).Return(v.repoErr).Times(v.times)
			h := New(mockUsecase, logger)

			w := httptest.NewRecorder()
			h.CreateQuestionHandlerFunc(w, req)
			res := w.Result()

			defer res.Body.Close()

			assert.Equal(t, v.wantStatus, res.StatusCode)
		})
	}
}

func TestHandler_GetQuestionHandlerFunc(t *testing.T) {
	ctrl := gomock.NewController(t)

	cases := map[string]struct {
		id         string
		wantStatus int
		wantRes    *entities.Question
		times      int
		repoErr    error
	}{
		"ok": {
			id:         "1",
			wantStatus: http.StatusOK,
			wantRes: &entities.Question{
				ID:        1,
				Text:      "to be or not to be?",
				Answers:   nil,
				CreatedAt: time.Time{},
			},
			times: 1,
		},
		"invalid id": {
			id:         "0",
			wantStatus: http.StatusBadRequest,
			times:      0,
		},
		"repository error": {
			id:         "1",
			wantStatus: http.StatusInternalServerError,
			repoErr:    fmt.Errorf("test error"),
			times:      1,
		},
		"record not found": {
			id:         "2",
			wantStatus: http.StatusNotFound,
			repoErr:    gorm.ErrRecordNotFound,
			times:      1,
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/questions/{id}", nil)
	chiCtx := chi.NewRouteContext()

	for k, v := range cases {
		t.Run(k, func(t *testing.T) {

			mockUsecase := NewMockUsecase(ctrl)
			mockUsecase.EXPECT().GetQuestion(gomock.Any(), gomock.Any()).Return(v.wantRes, v.repoErr).Times(v.times)
			h := New(mockUsecase, logger)

			chiCtx.URLParams.Add("id", v.id)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, chiCtx))

			w := httptest.NewRecorder()
			h.GetQuestionHandlerFunc(w, req)
			res := w.Result()

			defer res.Body.Close()

			if v.repoErr == nil {
				var q entities.Question
				err := json.NewDecoder(res.Body).Decode(&q)
				assert.NoError(t, err)

				if v.wantRes != nil {
					assert.Equal(t, v.wantRes, &q)
				}
			}

			assert.Equal(t, v.wantStatus, res.StatusCode)
		})
	}
}

func TestHandler_GetQuestionsHandlerFunc(t *testing.T) {
	ctrl := gomock.NewController(t)

	cases := map[string]struct {
		id         string
		wantStatus int
		wantRes    []*entities.Question
		times      int
		repoErr    error
	}{
		"ok": {
			id:         "1",
			wantStatus: http.StatusOK,
			wantRes: []*entities.Question{
				{
					ID:        1,
					Text:      "to be or not to be?",
					Answers:   nil,
					CreatedAt: time.Time{},
				},
			},
			times: 1,
		},
		"repository error": {
			id:         "1",
			wantStatus: http.StatusInternalServerError,
			repoErr:    fmt.Errorf("test error"),
			times:      1,
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/questions", nil)
	chiCtx := chi.NewRouteContext()

	for k, v := range cases {
		t.Run(k, func(t *testing.T) {

			mockUsecase := NewMockUsecase(ctrl)
			mockUsecase.EXPECT().GetQuestions(gomock.Any()).Return(v.wantRes, v.repoErr).Times(v.times)
			h := New(mockUsecase, logger)

			chiCtx.URLParams.Add("id", v.id)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, chiCtx))

			w := httptest.NewRecorder()
			h.GetQuestionsHandlerFunc(w, req)
			res := w.Result()

			defer res.Body.Close()

			if v.repoErr == nil {
				var q []*entities.Question
				err := json.NewDecoder(res.Body).Decode(&q)
				assert.NoError(t, err)

				if v.wantRes != nil {
					assert.Equal(t, v.wantRes, q)
				}
			}

			assert.Equal(t, v.wantStatus, res.StatusCode)
		})
	}
}

func TestHandler_DeleteQuestionHandlerFunc(t *testing.T) {
	ctrl := gomock.NewController(t)

	cases := map[string]struct {
		id         string
		wantStatus int
		times      int
		repoErr    error
	}{
		"ok": {
			id:         "1",
			wantStatus: http.StatusOK,
			times:      1,
		},
		"invalid id": {
			id:         "0",
			wantStatus: http.StatusBadRequest,
			times:      0,
		},
		"repository error": {
			id:         "1",
			wantStatus: http.StatusInternalServerError,
			repoErr:    fmt.Errorf("test error"),
			times:      1,
		},
	}

	req := httptest.NewRequest(http.MethodDelete, "/questions/{id}", nil)
	chiCtx := chi.NewRouteContext()

	for k, v := range cases {
		t.Run(k, func(t *testing.T) {

			mockUsecase := NewMockUsecase(ctrl)
			mockUsecase.EXPECT().DeleteQuestion(gomock.Any(), gomock.Any()).Return(v.repoErr).Times(v.times)
			h := New(mockUsecase, logger)

			chiCtx.URLParams.Add("id", v.id)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, chiCtx))

			w := httptest.NewRecorder()
			h.DeleteQuestionHandlerFunc(w, req)
			res := w.Result()

			defer res.Body.Close()

			assert.Equal(t, v.wantStatus, res.StatusCode)
		})
	}
}

func TestHandler_CreateAnswerHandlerFuncHandlerFunc(t *testing.T) {
	ctrl := gomock.NewController(t)

	cases := map[string]struct {
		wantStatus int
		times      int
		repoErr    error
		text       string
	}{
		"ok": {
			wantStatus: http.StatusCreated,
			times:      1,
			text:       "42",
		},
		"empty text": {
			wantStatus: http.StatusBadRequest,
			times:      0,
			text:       "",
		},
		"repository error": {
			wantStatus: http.StatusInternalServerError,
			repoErr:    fmt.Errorf("test error"),
			text:       "42",
			times:      1,
		},
	}

	for k, v := range cases {
		t.Run(k, func(t *testing.T) {
			chiCtx := chi.NewRouteContext()
			chiCtx.URLParams.Add("id", "1")

			body, err := json.Marshal(&models.CreateAnswerRequest{Text: v.text, UserID: "123"})
			assert.NoError(t, err)
			req := httptest.NewRequest(http.MethodPost, "/questions/{id}/answer", bytes.NewBuffer(body))
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, chiCtx))

			mockUsecase := NewMockUsecase(ctrl)
			mockUsecase.EXPECT().CreateAnswer(gomock.Any(), gomock.Any(), v.text, gomock.Any()).Return(v.repoErr).Times(v.times)
			h := New(mockUsecase, logger)

			w := httptest.NewRecorder()
			h.CreateAnswerHandlerFunc(w, req)
			res := w.Result()

			defer res.Body.Close()

			assert.Equal(t, v.wantStatus, res.StatusCode)
		})
	}
}

func TestHandler_GetAnswerHandlerFunc(t *testing.T) {
	ctrl := gomock.NewController(t)

	cases := map[string]struct {
		id         string
		wantStatus int
		wantRes    *entities.Answer
		times      int
		repoErr    error
	}{
		"ok": {
			id:         "1",
			wantStatus: http.StatusOK,
			wantRes: &entities.Answer{
				ID:         1,
				QuestionID: 1,
				UserID:     "123",
				Text:       "to be or not to be?",
				CreatedAt:  time.Time{},
			},
			times: 1,
		},
		"invalid id": {
			id:         "0",
			wantStatus: http.StatusBadRequest,
			times:      0,
		},
		"repository error": {
			id:         "1",
			wantStatus: http.StatusInternalServerError,
			repoErr:    fmt.Errorf("test error"),
			times:      1,
		},
		"record not found": {
			id:         "2",
			wantStatus: http.StatusNotFound,
			repoErr:    gorm.ErrRecordNotFound,
			times:      1,
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/answers/{id}", nil)
	chiCtx := chi.NewRouteContext()

	for k, v := range cases {
		t.Run(k, func(t *testing.T) {

			mockUsecase := NewMockUsecase(ctrl)
			mockUsecase.EXPECT().GetAnswer(gomock.Any(), gomock.Any()).Return(v.wantRes, v.repoErr).Times(v.times)
			h := New(mockUsecase, logger)

			chiCtx.URLParams.Add("id", v.id)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, chiCtx))

			w := httptest.NewRecorder()
			h.GetAnswerHandlerFunc(w, req)
			res := w.Result()

			defer res.Body.Close()

			if v.repoErr == nil {
				var a entities.Answer
				err := json.NewDecoder(res.Body).Decode(&a)
				assert.NoError(t, err)

				if v.wantRes != nil {
					assert.Equal(t, v.wantRes, &a)
				}
			}

			assert.Equal(t, v.wantStatus, res.StatusCode)
		})
	}
}

func TestHandler_DeleteAnswerHandlerFunc(t *testing.T) {
	ctrl := gomock.NewController(t)

	cases := map[string]struct {
		id         string
		wantStatus int
		times      int
		repoErr    error
	}{
		"ok": {
			id:         "1",
			wantStatus: http.StatusOK,
			times:      1,
		},
		"invalid id": {
			id:         "0",
			wantStatus: http.StatusBadRequest,
			times:      0,
		},
		"repository error": {
			id:         "1",
			wantStatus: http.StatusInternalServerError,
			repoErr:    fmt.Errorf("test error"),
			times:      1,
		},
	}

	req := httptest.NewRequest(http.MethodDelete, "/answers/{id}", nil)
	chiCtx := chi.NewRouteContext()

	for k, v := range cases {
		t.Run(k, func(t *testing.T) {

			mockUsecase := NewMockUsecase(ctrl)
			mockUsecase.EXPECT().DeleteAnswer(gomock.Any(), gomock.Any()).Return(v.repoErr).Times(v.times)
			h := New(mockUsecase, logger)

			chiCtx.URLParams.Add("id", v.id)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, chiCtx))

			w := httptest.NewRecorder()
			h.DeleteAnswerHandlerFunc(w, req)
			res := w.Result()

			defer res.Body.Close()

			assert.Equal(t, v.wantStatus, res.StatusCode)
		})
	}
}
