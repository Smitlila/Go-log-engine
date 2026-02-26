package streaming

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
	"github.com/smitlila/logagg/internal/query"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 4096,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

// Handler returns an http.Handler that upgrades connections to WebSocket and
// registers them with the hub for live log streaming.
func Handler(hub *Hub) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("ws upgrade: %v", err)
			return
		}

		// Parse optional filters from query params.
		params := r.URL.Query()
		filter, _ := query.Parse(
			params.Get("q"),
			params.Get("service"),
			params.Get("severity"),
			params.Get("from"),
			params.Get("to"),
			0,
		)

		sub := newSubscriber(conn, filter)
		hub.register(sub)
		go sub.run()

		// Read loop — we only care about close messages.
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				break
			}
		}

		hub.unregister(sub)
		sub.close()
	})
}
