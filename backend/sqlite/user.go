package sqlite

import (
	"database/sql"
	"time"

	"github.com/monirz/goreact/backend"
)

var _ backend.UserService = (*UserService)(nil)

type UserService struct {
	db *sql.DB
}

func NewUserService(db *sql.DB) *UserService {
	return &UserService{db: db}
}

func (s *UserService) CreateUser(user *backend.User) (int64, error) {
	now := time.Now()
	result, err := s.db.Exec(
		`INSERT INTO users (email, onboarding_complete, created_at, updated_at) VALUES (?, ?, ?, ?)`,
		user.Email, false, now, now,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (s *UserService) FindUserByID(id int64) (*backend.User, error) {
	user := &backend.User{}
	err := s.db.QueryRow(
		`SELECT id, email, onboarding_complete, created_at, updated_at FROM users WHERE id = ?`,
		id,
	).Scan(&user.ID, &user.Email, &user.OnboardingComplete, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) FindUserByEmail(email string) (*backend.User, error) {
	user := &backend.User{}
	err := s.db.QueryRow(
		`SELECT id, email, onboarding_complete, created_at, updated_at FROM users WHERE email = ?`,
		email,
	).Scan(&user.ID, &user.Email, &user.OnboardingComplete, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) UpdateOnboardingComplete(userID int64) error {
	_, err := s.db.Exec(
		`UPDATE users SET onboarding_complete = ?, updated_at = ? WHERE id = ?`,
		true, time.Now(), userID,
	)
	return err
}
