package streaming

import (
	"sync"

	"github.com/smitlila/logagg/internal/model"
)

// Hub manages all active WebSocket subscribers and broadcasts new log entries.
type Hub struct {
	mu          sync.RWMutex
	subscribers map[*Subscriber]struct{}
}

// NewHub creates an empty Hub.
func NewHub() *Hub {
	return &Hub{subscribers: make(map[*Subscriber]struct{})}
}

// register adds a subscriber to the hub.
func (h *Hub) register(s *Subscriber) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.subscribers[s] = struct{}{}
}

// unregister removes a subscriber from the hub.
func (h *Hub) unregister(s *Subscriber) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.subscribers, s)
}

// Broadcast delivers an entry to all active subscribers.
func (h *Hub) Broadcast(entry *model.LogEntry) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for s := range h.subscribers {
		select {
		case s.send <- entry:
		default:
			// drop if slow consumer
		}
	}
}

// Count returns the number of active subscribers.
func (h *Hub) Count() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.subscribers)
}
