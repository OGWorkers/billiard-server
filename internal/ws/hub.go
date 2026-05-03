package ws

import (
	"sync"
	"time"
)

// Hub держит активные подключения и роутит события до клиентов, подписанных на комнату.
// Комната — произвольный строковый ключ (напр. "tournament:42").
type Hub struct {
	mu          sync.RWMutex
	roomClients map[string]map[*Client]struct{}
}

func NewHub() *Hub {
	return &Hub{
		roomClients: make(map[string]map[*Client]struct{}),
	}
}

func (h *Hub) join(c *Client, room string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	clients, ok := h.roomClients[room]
	if !ok {
		clients = make(map[*Client]struct{})
		h.roomClients[room] = clients
	}
	clients[c] = struct{}{}
}

func (h *Hub) leave(c *Client, room string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	clients, ok := h.roomClients[room]
	if !ok {
		return
	}
	delete(clients, c)
	if len(clients) == 0 {
		delete(h.roomClients, room)
	}
}

// dropClient — снимает клиента со всех комнат при дисконнекте.
func (h *Hub) dropClient(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for room, clients := range h.roomClients {
		if _, ok := clients[c]; !ok {
			continue
		}
		delete(clients, c)
		if len(clients) == 0 {
			delete(h.roomClients, room)
		}
	}
}

// Publish — отправить событие всем клиентам, состоящим в комнате.
// Безопасно вызывать из любых горутин и сервисов; если в комнате никого — событие отбрасывается.
func (h *Hub) Publish(room, event string, payload any) {
	h.mu.RLock()
	clients, ok := h.roomClients[room]
	if !ok || len(clients) == 0 {
		h.mu.RUnlock()
		return
	}

	targets := make([]*Client, 0, len(clients))
	for c := range clients {
		targets = append(targets, c)
	}
	h.mu.RUnlock()

	msg := Event{
		Event:     event,
		Payload:   payload,
		CreatedAt: time.Now().UTC(),
	}

	for _, c := range targets {
		c.enqueue(msg)
	}
}
