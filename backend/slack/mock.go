package slack

import (
	"context"
	"log"
	"sync"
)

var _ Client = (*MockClient)(nil)

type MockClient struct {
	mu       sync.Mutex
	Messages []Message
}

func NewMockClient() *MockClient {
	return &MockClient{
		Messages: make([]Message, 0),
	}
}

func (m *MockClient) PublishFeedback(ctx context.Context, msg Message) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.Messages = append(m.Messages, msg)

	log.Printf("[SLACK MOCK] Feedback from user %d (%s): %s", msg.UserID, msg.Email, msg.Feedback)

	return nil
}

func (m *MockClient) GetMessages() []Message {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.Messages
}
