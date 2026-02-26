package ingestion

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/smitlila/logagg/internal/model"
)

// Acceptor receives parsed log entries from ingestion handlers.
type Acceptor interface {
	Accept(entry *model.LogEntry) error
}

// HTTPHandler returns an http.Handler that accepts JSON log entries via POST.
func HTTPHandler(acceptor Acceptor) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20)) // 1 MB limit
		if err != nil {
			http.Error(w, "failed to read body", http.StatusBadRequest)
			return
		}

		entry, err := ParseJSON(body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if err := acceptor.Accept(entry); err != nil {
			http.Error(w, "failed to store log", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		json.NewEncoder(w).Encode(map[string]string{"status": "accepted"})
	})
}
