package sqlite

import (
	"database/sql"
	"errors"
	"time"

	"github.com/mattn/go-sqlite3"
	"github.com/monirz/goreact/backend"
)

var _ backend.FeedbackService = (*FeedbackService)(nil)

var ErrDuplicateIdempotencyKey = errors.New("duplicate idempotency key")

type FeedbackService struct {
	db *sql.DB
}

func NewFeedbackService(db *sql.DB) *FeedbackService {
	return &FeedbackService{db: db}
}

func (s *FeedbackService) CreateFeedback(feedback *backend.Feedback) (int64, error) {
	now := time.Now()
	result, err := s.db.Exec(
		`INSERT INTO feedback (user_id, content, idempotency_key, created_at) VALUES (?, ?, ?, ?)`,
		feedback.UserID, feedback.Content, feedback.IdempotencyKey, now,
	)
	if err != nil {
		var sqliteErr sqlite3.Error
		if errors.As(err, &sqliteErr) && sqliteErr.ExtendedCode == sqlite3.ErrConstraintUnique {
			return 0, ErrDuplicateIdempotencyKey
		}
		return 0, err
	}
	return result.LastInsertId()
}

func (s *FeedbackService) GetFeedbackByUserID(userID int64) ([]backend.Feedback, error) {
	rows, err := s.db.Query(
		`SELECT id, user_id, content, created_at FROM feedback WHERE user_id = ? ORDER BY created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var feedbacks []backend.Feedback
	for rows.Next() {
		var f backend.Feedback
		if err := rows.Scan(&f.ID, &f.UserID, &f.Content, &f.CreatedAt); err != nil {
			return nil, err
		}
		feedbacks = append(feedbacks, f)
	}
	return feedbacks, rows.Err()
}
