package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/monirz/goreact/backend"
	"github.com/monirz/goreact/backend/middleware"
	"github.com/monirz/goreact/backend/response"
	"github.com/monirz/goreact/backend/slack"
	"github.com/monirz/goreact/backend/sqlite"
	"go.uber.org/zap"
)

type FeedbackInput struct {
	Content string `json:"content" validate:"required"`
}

func (s *Server) SubmitFeedback(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	email := middleware.GetUserEmail(r.Context())

	if userID == 0 {
		response.Error(w, http.StatusUnauthorized, "unauthorized", nil)
		return
	}

	var input FeedbackInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid json input", err)
		return
	}

	if input.Content == "" {
		response.Error(w, http.StatusBadRequest, "feedback content is required", nil)
		return
	}

	feedback := &backend.Feedback{
		UserID:  userID,
		Content: input.Content,
	}

	idempotencyKey := r.Header.Get("X-Idempotency-Key")
	if idempotencyKey != "" {
		feedback.IdempotencyKey = idempotencyKey
	}

	feedbackID, err := s.FeedbackService.CreateFeedback(feedback)
	if err != nil {
		if err == sqlite.ErrDuplicateIdempotencyKey {
			response.JSON(w, http.StatusOK, "feedback already submitted", nil)
			return
		}
		s.logger.Error("failed to create feedback", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, "failed to save feedback", err)
		return
	}

	// Publish to Slack (mocked)
	go func() {
		slackMsg := slack.Message{
			Channel:  "feedback",
			UserID:   userID,
			Email:    email,
			Feedback: input.Content,
		}

		if err := s.SlackClient.PublishFeedback(context.Background(), slackMsg); err != nil {
			s.logger.Error("failed to publish to slack", zap.Error(err))
			// Don't fail the request if Slack fails
		}
	}()

	// Mark onboarding as complete after feedback submission
	if err := s.UserService.UpdateOnboardingComplete(userID); err != nil {
		s.logger.Error("failed to update onboarding status", zap.Error(err))
	}

	response.JSON(w, http.StatusCreated, "feedback submitted successfully", map[string]interface{}{
		"id": feedbackID,
	})
}
