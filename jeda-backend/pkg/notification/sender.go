package notification

import (
	"context"
	"log"
)

type NotificationSender interface {
	Send(ctx context.Context, userID, title, body string, data map[string]string) error
}

type FCMSender struct {
	// ... fcm configuration ...
}

func NewFCMSender() *FCMSender {
	return &FCMSender{}
}

func (s *FCMSender) Send(ctx context.Context, userID, title, body string, data map[string]string) error {
	log.Printf("FCM: %s → %s\n", title, userID)
	return nil
}

type MockSender struct{}

func NewMockSender() *MockSender {
	return &MockSender{}
}

func (s *MockSender) Send(ctx context.Context, userID, title, body string, data map[string]string) error {
	log.Printf("MOCK Notification: %s → %s\n", title, userID)
	return nil
}
