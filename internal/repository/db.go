package repository

import (
	"context"
	"log"
	"qa-service/internal/models"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Repository struct {
	connect *gorm.DB
}

func New(dsn string) *Repository {
	gormCfg := &gorm.Config{}

	db, err := gorm.Open(postgres.Open(dsn), gormCfg)
	if err != nil {
		log.Fatal("failed to open connection")
	}

	sqlDb, err := db.DB()
	if err != nil {
		log.Fatal("failed to get connection")
	}

	sqlDb.SetMaxOpenConns(10)
	sqlDb.SetMaxIdleConns(5)
	sqlDb.SetConnMaxLifetime(time.Hour)

	log.Println("connected to database")

	return &Repository{
		connect: db,
	}
}

func (r *Repository) CreateQuestion(ctx context.Context, text string) error {

	q := models.Question{
		Text:      text,
		CreatedAt: time.Now(),
	}

	if err := r.connect.Create(&q).WithContext(ctx).Error; err != nil {
		return err
	}

	return nil
}

func (r *Repository) GetAllQuestions(ctx context.Context) ([]*models.Question, error) {
	var questions []*models.Question
	if err := r.connect.Order("created_at DESC").Find(&questions).WithContext(ctx).Error; err != nil {
		log.Println("listQuestions: ", err)
		return nil, err
	}
	return questions, nil
}

func (r *Repository) GetQuestion(ctx context.Context, id int) (*models.Question, error) {
	var q *models.Question
	if err := r.connect.Preload("Answers").First(&q, id).WithContext(ctx).Error; err != nil {
		return nil, err
	}
	return q, nil
}

func (r *Repository) DeleteQuestion(ctx context.Context, id int) error {
	if err := r.connect.Delete(&models.Question{}, id).WithContext(ctx).Error; err != nil {
		return err
	}
	return nil
}

func (r *Repository) CreateAnswer(ctx context.Context, id int, text, userId string) error {
	if err := r.connect.First(&models.Question{}, id).WithContext(ctx).Error; err != nil {
		return err
	}

	a := models.Answer{
		QuestionID: uint(id),
		UserID:     userId,
		Text:       text,
		CreatedAt:  time.Now().UTC(),
	}
	if err := r.connect.Create(&a).WithContext(ctx).Error; err != nil {
		return err
	}
	return nil
}

func (r *Repository) GetAnswer(ctx context.Context, id int) (*models.Answer, error) {
	var a *models.Answer
	if err := r.connect.First(&a, id).WithContext(ctx).Error; err != nil {
		return nil, err
	}
	return a, nil
}

func (r *Repository) DeleteAnswer(ctx context.Context, id int) error {
	if err := r.connect.Delete(&models.Answer{}, id).WithContext(ctx).Error; err != nil {
		return err
	}
	return nil
}
