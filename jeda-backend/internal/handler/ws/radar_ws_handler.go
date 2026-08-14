package ws

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"jeda-backend/internal/service"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 512
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all for dev
	},
}

type WSClient struct {
	conn   *websocket.Conn
	userID string
	lat    float64
	lng    float64
	send   chan []byte
	hub    *RadarHub
}

type RadarHub struct {
	clients    map[*WSClient]bool
	register   chan *WSClient
	unregister chan *WSClient
	radarSvc   *service.RadarService
}

func NewRadarHub(radarSvc *service.RadarService) *RadarHub {
	return &RadarHub{
		clients:    make(map[*WSClient]bool),
		register:   make(chan *WSClient),
		unregister: make(chan *WSClient),
		radarSvc:   radarSvc,
	}
}

func (h *RadarHub) Run() {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case client := <-h.register:
			h.clients[client] = true
		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
			}
		case <-ticker.C:
			for client := range h.clients {
				if client.lat == 0 && client.lng == 0 {
					continue
				}
				
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				nearby, err := h.radarSvc.GetNearby(ctx, client.userID, client.lat, client.lng, 2.0, "following")
				cancel()

				if err == nil && nearby != nil {
					data, _ := json.Marshal(nearby)
					select {
					case client.send <- data:
					default:
						close(client.send)
						delete(h.clients, client)
					}
				}
			}
		}
	}
}

func (c *WSClient) ReadPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()
	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error { c.conn.SetReadDeadline(time.Now().Add(pongWait)); return nil })

	type LocationUpdate struct {
		Lat       float64 `json:"lat"`
		Lng       float64 `json:"lng"`
		IsVisible bool    `json:"is_visible"`
	}

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("error: %v", err)
			}
			break
		}

		var update LocationUpdate
		if err := json.Unmarshal(message, &update); err != nil {
			continue
		}

		c.lat = update.Lat
		c.lng = update.Lng

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		_ = c.hub.radarSvc.UpdateLocation(ctx, c.userID, c.lat, c.lng, update.IsVisible)
		cancel()
	}
}

func (c *WSClient) WritePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			n := len(c.send)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'})
				w.Write(<-c.send)
			}

			if err := w.Close(); err != nil {
				return
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func ServeWS(hub *RadarHub, radarSvc *service.RadarService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetString("user_id")
		if userID == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			log.Println("upgrade err:", err)
			return
		}

		client := &WSClient{
			conn:   conn,
			userID: userID,
			send:   make(chan []byte, 256),
			hub:    hub,
		}

		client.hub.register <- client

		go client.WritePump()
		go client.ReadPump()
	}
}
