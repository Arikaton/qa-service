package models

type CreateQuestionRequest struct {
	Text string `json:"text"`
}

type CreateAnswerRequest struct {
	UserID string `json:"user_id"`
	Text   string `json:"text"`
}
