package streaming

import (
	"github.com/gorilla/websocket"
	"github.com/smitlila/logagg/internal/model"
	"github.com/smitlila/logagg/internal/query"
)

// Subscriber wraps a WebSocket connection and an optional filter.
type Subscriber struct {
	conn   *websocket.Conn
	filter *query.Query
	send   chan *model.LogEntry
	done   chan struct{}
}

// newSubscriber creates a Subscriber for the given connection and filter.
func newSubscriber(conn *websocket.Conn, filter *query.Query) *Subscriber {
	return &Subscriber{
		conn:   conn,
		filter: filter,
		send:   make(chan *model.LogEntry, 256),
		done:   make(chan struct{}),
	}
}

// run pumps entries from send channel to the WebSocket.
func (s *Subscriber) run() {
	defer close(s.done)
	for entry := range s.send {
		if s.filter != nil && !query.Filter(s.filter, entry) {
			continue
		}
		if err := s.conn.WriteJSON(entry); err != nil {
			return
		}
	}
}

// close drains and shuts down the subscriber.
func (s *Subscriber) close() {
	close(s.send)
	<-s.done
	s.conn.Close()
}
