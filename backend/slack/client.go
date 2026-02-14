package slack

import "context"

type Message struct {
	Channel  string
	UserID   int64
	Email    string
	Feedback string
}

type Client interface {
	PublishFeedback(ctx context.Context, msg Message) error
}
