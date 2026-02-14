package backend

import "time"

type AuthService interface {
	CreateAuthToken(userID int64, email string) (*AuthToken, error)
	ValidateToken(token string) (*AuthToken, error)
	MarkTokenUsed(token string) error
	GetRequestCount(email string, window time.Duration) (int, error)
	IncrementRequestCount(email string) error
}

type AuthToken struct {
	ID        int64     `json:"id,omitempty"`
	UserID    int64     `json:"user_id"`
	Email     string    `json:"email"`
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	Used      bool      `json:"used"`
	CreatedAt time.Time `json:"created_at"`
}

func (t *AuthToken) IsExpired() bool {
	return time.Now().After(t.ExpiresAt)
}
