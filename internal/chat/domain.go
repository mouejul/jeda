package chat

import (
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

// Message represents a single chat message broadcasted in a place
type Message struct {
	SenderID  uuid.UUID `json:"sender_id"`
	PlaceID   uuid.UUID `json:"place_id"`
	Content   string    `json:"content"`
	Timestamp time.Time `json:"timestamp"`
}

// Client represents a connected WebSocket user
type Client struct {
	ID      uuid.UUID
	PlaceID uuid.UUID
	Conn    *websocket.Conn
	Send    chan []byte
}

// ChatUsecase represents the core interface for the real-time hub
type ChatUsecase interface {
	Register(client *Client)
	Unregister(client *Client)
	Broadcast(message Message)
}
