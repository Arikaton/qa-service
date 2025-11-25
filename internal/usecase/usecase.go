package usecase

import (
	"context"
	"fmt"
	"qa-service/internal/entities"
	"qa-service/internal/models"
)

type Repository interface {
	CreateQuestion(ctx context.Context, text string) error
	GetAllQuestions(ctx context.Context) ([]*models.Question, error)

	GetQuestion(ctx context.Context, id int) (*models.Question, error)

	DeleteQuestion(ctx context.Context, id int) error

	CreateAnswer(ctx context.Context, id int, text, userId string) error

	GetAnswer(ctx context.Context, id int) (*models.Answer, error)

	DeleteAnswer(ctx context.Context, id int) error
}

type Usecase struct {
	repo Repository
}

func New(repo Repository) *Usecase {
	return &Usecase{repo: repo}
}

func (u *Usecase) GetQuestion(ctx context.Context, id int) (*entities.Question, error) {
	questionModel, err := u.repo.GetQuestion(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get question: %w", err)
	}

	return &entities.Question{
		ID:        questionModel.ID,
		Text:      questionModel.Text,
		CreatedAt: questionModel.CreatedAt,
		Answers:   transformAnswerModelsToEntities(questionModel.Answers),
	}, nil
}

func (u *Usecase) GetQuestions(ctx context.Context) ([]*entities.Question, error) {
	questions, err := u.repo.GetAllQuestions(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get questions: %w", err)
	}
	return transformQuestionModelsToEntities(questions), nil
}

func (u *Usecase) CreateQuestion(ctx context.Context, text string) error {
	if err := u.repo.CreateQuestion(ctx, text); err != nil {
		return fmt.Errorf("failed to create question: %w", err)
	}
	return nil
}

func (u *Usecase) DeleteQuestion(ctx context.Context, id int) error {
	if err := u.repo.DeleteQuestion(ctx, id); err != nil {
		return fmt.Errorf("failed to delete question: %w", err)
	}
	return nil
}

func (u *Usecase) CreateAnswer(ctx context.Context, id int, text, userId string) error {
	if err := u.repo.CreateAnswer(ctx, id, text, userId); err != nil {
		return fmt.Errorf("failed to create answer: %w", err)
	}
	return nil
}

func (u *Usecase) GetAnswer(ctx context.Context, id int) (*entities.Answer, error) {
	answer, err := u.repo.GetAnswer(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get answer: %w", err)
	}
	return &entities.Answer{
		ID:         answer.ID,
		QuestionID: answer.QuestionID,
		UserID:     answer.UserID,
		Text:       answer.Text,
		CreatedAt:  answer.CreatedAt,
	}, nil
}

func (u *Usecase) DeleteAnswer(ctx context.Context, id int) error {
	if err := u.repo.DeleteAnswer(ctx, id); err != nil {
		return fmt.Errorf("failed to delete answer: %w", err)
	}
	return nil
}

func transformQuestionModelsToEntities(questions []*models.Question) []*entities.Question {
	result := make([]*entities.Question, 0, len(questions))
	for _, question := range questions {
		result = append(result, &entities.Question{
			ID:        question.ID,
			Text:      question.Text,
			CreatedAt: question.CreatedAt,
			Answers:   transformAnswerModelsToEntities(question.Answers),
		})
	}
	return result
}

func transformAnswerModelsToEntities(answers []models.Answer) []entities.Answer {
	result := make([]entities.Answer, 0, len(answers))
	for _, answer := range answers {
		result = append(result, entities.Answer{
			ID:         answer.ID,
			QuestionID: answer.QuestionID,
			CreatedAt:  answer.CreatedAt,
		})
	}
	return result
}
