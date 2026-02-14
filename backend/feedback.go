package backend

import "time"

type FeedbackService interface {
	CreateFeedback(feedback *Feedback) (int64, error)
	GetFeedbackByUserID(userID int64) ([]Feedback, error)
}

type Feedback struct {
	ID            int64     `json:"id,omitempty"`
	UserID        int64     `json:"user_id"`
	Content       string    `json:"content"`
	IdempotencyKey string    `json:"idempotency_key,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}
