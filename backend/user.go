package backend

import (
	"errors"
	"regexp"
	"time"
)

type UserService interface {
	CreateUser(user *User) (int64, error)
	FindUserByID(id int64) (*User, error)
	FindUserByEmail(email string) (*User, error)
	UpdateOnboardingComplete(userID int64) error
}

type User struct {
	ID                 int64     `json:"id,omitempty"`
	Email              string    `json:"email"`
	OnboardingComplete bool      `json:"onboarding_complete"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

func (u *User) Validate() error {
	if u.Email == "" {
		return errors.New("email cannot be empty")
	}

	match, _ := regexp.MatchString(`\b[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Z|a-z]{2,}\b`, u.Email)
	if !match {
		return errors.New("invalid email format")
	}

	return nil
}
