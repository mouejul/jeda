package websocket

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"jeda-backend/internal/chat"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// In production, this should validate the origin against allowed domains
	CheckOrigin: func(r *http.Request) bool {
		return true 
	},
}

type ChatHandler struct {
	hub chat.ChatUsecase
}

func NewChatHandler(r *gin.Engine, hub chat.ChatUsecase) {
	handler := &ChatHandler{hub: hub}
	
	v1 := r.Group("/api/v1")
	{
		// Expected format: /api/v1/radar/connect?place_id=xxx&user_id=yyy
		v1.GET("/radar/connect", handler.Connect)
	}
}

func (h *ChatHandler) Connect(c *gin.Context) {
	placeIDStr := c.Query("place_id")
	userIDStr := c.Query("user_id")

	placeID, err := uuid.Parse(placeIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid or missing place_id"})
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid or missing user_id"})
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("Failed to upgrade connection: %v\n", err)
		return
	}

	client := &chat.Client{
		ID:      userID,
		PlaceID: placeID,
		Conn:    conn,
		Send:    make(chan []byte, 256),
	}

	h.hub.Register(client)

	// Spin up goroutines to handle I/O for this specific client
	go h.writePump(client)
	go h.readPump(client)
}

// readPump listens for incoming messages from the client's WebSocket connection
func (h *ChatHandler) readPump(client *chat.Client) {
	defer func() {
		h.hub.Unregister(client)
		client.Conn.Close()
	}()

	// Optional: configure read limits and deadlines
	client.Conn.SetReadLimit(512) // Limit message size to prevent abuse
	client.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	client.Conn.SetPongHandler(func(string) error { 
		client.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil 
	})

	for {
		_, message, err := client.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("error: %v", err)
			}
			break
		}

		// Assume the client sends a JSON object with just a "content" string
		var payload struct {
			Content string `json:"content"`
		}
		
		if err := json.Unmarshal(message, &payload); err != nil {
			log.Printf("invalid message format: %v", err)
			continue
		}

		msg := chat.Message{
			SenderID:  client.ID,
			PlaceID:   client.PlaceID,
			Content:   payload.Content,
			Timestamp: time.Now(),
		}

		// Send to the central hub to broadcast to this specific place's room
		h.hub.Broadcast(msg)
	}
}

// writePump flushes queued messages from the hub down to the client's WebSocket connection
func (h *ChatHandler) writePump(client *chat.Client) {
	ticker := time.NewTicker(54 * time.Second) // Ping interval slightly shorter than the read deadline
	defer func() {
		ticker.Stop()
		client.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-client.Send:
			client.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				// The hub closed the channel (e.g. client unregistered)
				client.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := client.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			// Drain the channel and write any batched messages to the same frame
			n := len(client.Send)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'})
				w.Write(<-client.Send)
			}

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			// Send a ping message to keep the connection alive
			client.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := client.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
