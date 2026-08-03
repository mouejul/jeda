package usecase

import (
	"encoding/json"

	"jeda-backend/internal/chat"

	"github.com/google/uuid"
)

// Hub maintains the set of active clients and broadcasts messages to the rooms (grouped by place_id)
type Hub struct {
	// Registered clients mapped by PlaceID and then Client pointer
	rooms map[uuid.UUID]map[*chat.Client]bool

	// Inbound messages from the clients
	broadcast chan chat.Message

	// Register requests from the clients
	register chan *chat.Client

	// Unregister requests from clients
	unregister chan *chat.Client
}

func NewHub() *Hub {
	return &Hub{
		rooms:      make(map[uuid.UUID]map[*chat.Client]bool),
		broadcast:  make(chan chat.Message),
		register:   make(chan *chat.Client),
		unregister: make(chan *chat.Client),
	}
}

// Ensure Hub implements chat.ChatUsecase at compile time
var _ chat.ChatUsecase = (*Hub)(nil)

func (h *Hub) Register(client *chat.Client) {
	h.register <- client
}

func (h *Hub) Unregister(client *chat.Client) {
	h.unregister <- client
}

func (h *Hub) Broadcast(message chat.Message) {
	h.broadcast <- message
}

// Run should be called as a goroutine when the application starts
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			if _, ok := h.rooms[client.PlaceID]; !ok {
				h.rooms[client.PlaceID] = make(map[*chat.Client]bool)
			}
			h.rooms[client.PlaceID][client] = true

		case client := <-h.unregister:
			if clients, ok := h.rooms[client.PlaceID]; ok {
				if _, ok := clients[client]; ok {
					delete(clients, client)
					close(client.Send)
					// Cleanup empty rooms
					if len(clients) == 0 {
						delete(h.rooms, client.PlaceID)
					}
				}
			}

		case message := <-h.broadcast:
			if clients, ok := h.rooms[message.PlaceID]; ok {
				msgBytes, err := json.Marshal(message)
				if err != nil {
					continue
				}

				for client := range clients {
					// We broadcast to everyone in the room, including the sender
					select {
					case client.Send <- msgBytes:
					default:
						// If the send buffer is full, assume the client is dead or stuck, unregister them
						close(client.Send)
						delete(clients, client)
						if len(clients) == 0 {
							delete(h.rooms, message.PlaceID)
						}
					}
				}
			}
		}
	}
}
