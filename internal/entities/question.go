package entities

import "time"

type Question struct {
	ID        uint
	Text      string
	CreatedAt time.Time

	Answers []Answer
}
