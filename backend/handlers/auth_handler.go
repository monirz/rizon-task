package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/monirz/goreact/backend"
	"github.com/monirz/goreact/backend/response"
	"go.uber.org/zap"
)

type RequestLinkInput struct {
	Email string `json:"email" validate:"required,email"`
}

type VerifyLinkInput struct {
	Token string `json:"token" validate:"required"`
}

func (s *Server) RequestLoginLink(w http.ResponseWriter, r *http.Request) {
	var input RequestLinkInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid json input", err)
		return
	}

	if input.Email == "" {
		response.Error(w, http.StatusBadRequest, "email is required", nil)
		return
	}

	// Rate limiting: max 5 requests per hour per email
	count, err := s.AuthService.GetRequestCount(input.Email, time.Hour)
	if err != nil {
		s.logger.Error("failed to check rate limit", zap.Error(err))
	}
	if count >= 5 {
		response.Error(w, http.StatusTooManyRequests, "Too many login attempts. Please try again in an hour.", nil)
		return
	}

	// Find or create user
	user, err := s.UserService.FindUserByEmail(input.Email)
	if err == sql.ErrNoRows {
		newUser := &backend.User{Email: input.Email}
		userID, createErr := s.UserService.CreateUser(newUser)
		if createErr != nil {
			s.logger.Error("failed to create user", zap.Error(createErr))
			response.Error(w, http.StatusInternalServerError, "failed to create user", createErr)
			return
		}
		user = &backend.User{ID: userID, Email: input.Email}
	} else if err != nil {
		s.logger.Error("failed to find user", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, "failed to find user", err)
		return
	}

	// Create auth token
	authToken, err := s.AuthService.CreateAuthToken(user.ID, user.Email)
	if err != nil {
		s.logger.Error("failed to create auth token", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, "failed to create auth token", err)
		return
	}

	// Increment rate limit counter
	s.AuthService.IncrementRequestCount(input.Email)

	// Generate deep link for the app (not API URL)
	// For Expo Go: exp://192.168.x.x:8081/--/auth?token=xxx
	// For production: rizon://auth?token=xxx
	appDeepLink := "rizon://auth?token=" + authToken.Token
	expoDeepLink := "exp://" + s.Config.ExpoHost + "/--/auth?token=" + authToken.Token
	// HTTP link that works in messaging apps - redirects to deep link
	httpLink := "http://" + s.Config.ExpoHost[:strings.Index(s.Config.ExpoHost, ":")] + ":8080/auth/open?token=" + authToken.Token

	log.Printf("[EMAIL MOCK] Magic link for %s:", input.Email)
	log.Printf("  Click this on phone: %s", httpLink)
	log.Printf("  Direct deep link:    %s", appDeepLink)
	log.Printf("  Expo Go dev:         %s", expoDeepLink)

	response.JSON(w, http.StatusOK, "login link sent to email", map[string]interface{}{
		"message": "check your email for the login link",
		// Include links in response for testing (remove in production)
		"debug_token":     authToken.Token,
		"debug_link":      httpLink,
	})
}

func (s *Server) VerifyLoginLink(w http.ResponseWriter, r *http.Request) {
	// Support both query param and body
	token := r.URL.Query().Get("token")
	if token == "" {
		var input VerifyLinkInput
		if err := json.NewDecoder(r.Body).Decode(&input); err == nil {
			token = input.Token
		}
	}

	if token == "" {
		response.Error(w, http.StatusBadRequest, "token is required", nil)
		return
	}

	authToken, err := s.AuthService.ValidateToken(token)
	if err == sql.ErrNoRows {
		response.Error(w, http.StatusUnauthorized, "This link is invalid. Please request a new login link.", nil)
		return
	}
	if err != nil {
		s.logger.Error("failed to validate token", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, "Something went wrong. Please try again.", err)
		return
	}

	if authToken.Used {
		response.Error(w, http.StatusUnauthorized, "This link has already been used. Please request a new login link.", nil)
		return
	}

	if authToken.IsExpired() {
		response.Error(w, http.StatusUnauthorized, "This link has expired. Please request a new login link.", nil)
		return
	}

	// Mark token as used
	if err := s.AuthService.MarkTokenUsed(token); err != nil {
		s.logger.Error("failed to mark token as used", zap.Error(err))
	}

	// Get user
	user, err := s.UserService.FindUserByID(authToken.UserID)
	if err != nil {
		s.logger.Error("failed to find user", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, "failed to find user", err)
		return
	}

	// Generate JWT
	jwtToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"exp":     time.Now().Add(30 * 24 * time.Hour).Unix(), // 30 days
	})

	tokenString, err := jwtToken.SignedString([]byte(s.Config.JWTSecret))
	if err != nil {
		s.logger.Error("failed to sign jwt", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, "failed to generate session", err)
		return
	}

	response.JSON(w, http.StatusOK, "login successful", map[string]interface{}{
		"token": tokenString,
		"user": map[string]interface{}{
			"id":                  user.ID,
			"email":               user.Email,
			"onboarding_complete": user.OnboardingComplete,
		},
	})
}

func (s *Server) GetCurrentUser(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(int64)

	user, err := s.UserService.FindUserByID(userID)
	if err != nil {
		s.logger.Error("failed to find user", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, "failed to find user", err)
		return
	}

	response.JSON(w, http.StatusOK, "user found", map[string]interface{}{
		"id":                  user.ID,
		"email":               user.Email,
		"onboarding_complete": user.OnboardingComplete,
	})
}
