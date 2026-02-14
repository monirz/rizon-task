package sqlite

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"time"

	"github.com/monirz/goreact/backend"
)

var _ backend.AuthService = (*AuthService)(nil)

type AuthService struct {
	db          *sql.DB
	tokenExpiry time.Duration
}

func NewAuthService(db *sql.DB, tokenExpiryMin int) *AuthService {
	return &AuthService{
		db:          db,
		tokenExpiry: time.Duration(tokenExpiryMin) * time.Minute,
	}
}

func (s *AuthService) CreateAuthToken(userID int64, email string) (*backend.AuthToken, error) {
	token, err := generateToken()
	if err != nil {
		return nil, err
	}

	now := time.Now()
	expiresAt := now.Add(s.tokenExpiry)

	result, err := s.db.Exec(
		`INSERT INTO auth_tokens (user_id, email, token, expires_at, used, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		userID, email, token, expiresAt, false, now,
	)
	if err != nil {
		return nil, err
	}

	id, _ := result.LastInsertId()
	return &backend.AuthToken{
		ID:        id,
		UserID:    userID,
		Email:     email,
		Token:     token,
		ExpiresAt: expiresAt,
		Used:      false,
		CreatedAt: now,
	}, nil
}

func (s *AuthService) ValidateToken(token string) (*backend.AuthToken, error) {
	authToken := &backend.AuthToken{}
	err := s.db.QueryRow(
		`SELECT id, user_id, email, token, expires_at, used, created_at FROM auth_tokens WHERE token = ?`,
		token,
	).Scan(&authToken.ID, &authToken.UserID, &authToken.Email, &authToken.Token, &authToken.ExpiresAt, &authToken.Used, &authToken.CreatedAt)
	if err != nil {
		return nil, err
	}
	return authToken, nil
}

func (s *AuthService) MarkTokenUsed(token string) error {
	_, err := s.db.Exec(`UPDATE auth_tokens SET used = ? WHERE token = ?`, true, token)
	return err
}

func (s *AuthService) GetRequestCount(email string, window time.Duration) (int, error) {
	since := time.Now().Add(-window)
	var count int
	err := s.db.QueryRow(
		`SELECT COUNT(*) FROM rate_limits WHERE email = ? AND created_at > ?`,
		email, since,
	).Scan(&count)
	return count, err
}

func (s *AuthService) IncrementRequestCount(email string) error {
	_, err := s.db.Exec(
		`INSERT INTO rate_limits (email, created_at) VALUES (?, ?)`,
		email, time.Now(),
	)
	return err
}

func generateToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
