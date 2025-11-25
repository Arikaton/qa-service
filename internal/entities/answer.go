package entities

import "time"

type Answer struct {
	ID         uint
	QuestionID uint
	UserID     string
	Text       string
	CreatedAt  time.Time
}
