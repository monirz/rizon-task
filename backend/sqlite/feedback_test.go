package sqlite_test

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/monirz/goreact/backend"
	"github.com/monirz/goreact/backend/sqlite"
)

// setupTestDB creates a new in-memory SQLite database for testing.
func setupTestDB(t *testing.T) *sql.DB {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}

	// Initialize schema
	if err := sqlite.InitSchema(db); err != nil {
		t.Fatalf("failed to initialize schema: %v", err)
	}
	return db
}

func TestFeedbackService_CreateFeedback_DuplicateIdempotencyKey(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	s := sqlite.NewFeedbackService(db)

	// First feedback submission
	feedback1 := &backend.Feedback{
		UserID:         1,
		Content:        "Test feedback 1",
		IdempotencyKey: "test-key-123",
		CreatedAt:      time.Now(),
	}
	_, err := s.CreateFeedback(feedback1)
	if err != nil {
		t.Fatalf("expected no error for first submission, got %v", err)
	}

	// Second feedback submission with the same idempotency key
	feedback2 := &backend.Feedback{
		UserID:         1,
		Content:        "Test feedback 2 (duplicate)",
		IdempotencyKey: "test-key-123",
		CreatedAt:      time.Now(),
	}
	_, err = s.CreateFeedback(feedback2)
	if err == nil {
		t.Fatal("expected ErrDuplicateIdempotencyKey for second submission, got no error")
	}
	if !errors.Is(err, sqlite.ErrDuplicateIdempotencyKey) {
		t.Fatalf("expected ErrDuplicateIdempotencyKey, got %v", err)
	}
}
