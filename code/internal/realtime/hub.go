package realtime

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type Event struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

type Hub struct {
	mu              sync.RWMutex
	conns           map[uint64]map[*Client]struct{}
	nodeID          string
	online          OnlineStore
	refreshInterval time.Duration
}

type Client struct {
	UserID uint64
	Conn   *websocket.Conn
	Send   chan []byte
	hub    *Hub
}

type OnlineStore interface {
	MarkOnline(ctx context.Context, userID uint64, nodeID string) error
	Refresh(ctx context.Context, userID uint64) error
	MarkOffline(ctx context.Context, userID uint64, nodeID string) error
}

func NewHub(nodeID string, online OnlineStore, refreshInterval time.Duration) *Hub {
	if nodeID == "" {
		nodeID = "ws-node-1"
	}
	if refreshInterval <= 0 {
		refreshInterval = 30 * time.Second
	}
	return &Hub{
		conns:           make(map[uint64]map[*Client]struct{}),
		nodeID:          nodeID,
		online:          online,
		refreshInterval: refreshInterval,
	}
}

func (h *Hub) Register(client *Client) {
	h.mu.Lock()
	if h.conns[client.UserID] == nil {
		h.conns[client.UserID] = make(map[*Client]struct{})
	}
	h.conns[client.UserID][client] = struct{}{}
	h.mu.Unlock()
	h.markOnline(client.UserID)
}

func (h *Hub) Unregister(client *Client) {
	h.mu.Lock()
	clients := h.conns[client.UserID]
	if clients == nil {
		h.mu.Unlock()
		return
	}
	if _, ok := clients[client]; ok {
		delete(clients, client)
		close(client.Send)
	}
	if len(clients) == 0 {
		delete(h.conns, client.UserID)
		h.mu.Unlock()
		h.markOffline(client.UserID)
		return
	}
	h.mu.Unlock()
}

func (h *Hub) Notify(userID uint64, eventType string, data interface{}) {
	payload, err := json.Marshal(Event{Type: eventType, Data: data})
	if err != nil {
		return
	}

	h.mu.RLock()
	clients := h.conns[userID]
	targets := make([]*Client, 0, len(clients))
	for client := range clients {
		targets = append(targets, client)
	}
	h.mu.RUnlock()

	for _, client := range targets {
		select {
		case client.Send <- payload:
		default:
			h.Unregister(client)
			_ = client.Conn.Close()
		}
	}
}

func (h *Hub) RefreshOnline(userID uint64) {
	if h.online == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = h.online.Refresh(ctx, userID)
}

func (h *Hub) markOnline(userID uint64) {
	if h.online == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = h.online.MarkOnline(ctx, userID, h.nodeID)
}

func (h *Hub) markOffline(userID uint64) {
	if h.online == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = h.online.MarkOffline(ctx, userID, h.nodeID)
}

func NewClient(hub *Hub, userID uint64, conn *websocket.Conn) *Client {
	return &Client{
		UserID: userID,
		Conn:   conn,
		Send:   make(chan []byte, 16),
		hub:    hub,
	}
}

func (c *Client) ReadPump() {
	defer func() {
		c.hub.Unregister(c)
		_ = c.Conn.Close()
	}()
	for {
		if _, _, err := c.Conn.ReadMessage(); err != nil {
			return
		}
		c.hub.RefreshOnline(c.UserID)
	}
}

func (c *Client) WritePump() {
	defer func() {
		_ = c.Conn.Close()
	}()
	ticker := time.NewTicker(c.hub.refreshInterval)
	defer ticker.Stop()
	for {
		select {
		case payload, ok := <-c.Send:
			if !ok {
				return
			}
			if err := c.Conn.WriteMessage(websocket.TextMessage, payload); err != nil {
				return
			}
		case <-ticker.C:
			c.hub.RefreshOnline(c.UserID)
		}
	}
}
