package ingestion

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/smitlila/logagg/internal/model"
)

// RawLog is the wire format for inbound log entries.
type RawLog struct {
	Timestamp string            `json:"timestamp"`
	Severity  string            `json:"severity"`
	Service   string            `json:"service"`
	Message   string            `json:"message"`
	Fields    map[string]string `json:"fields,omitempty"`
}

// Parse validates and converts a RawLog into a model.LogEntry.
func Parse(raw RawLog) (*model.LogEntry, error) {
	if strings.TrimSpace(raw.Service) == "" {
		return nil, fmt.Errorf("service is required")
	}
	if strings.TrimSpace(raw.Message) == "" {
		return nil, fmt.Errorf("message is required")
	}

	ts := time.Now().UTC()
	if raw.Timestamp != "" {
		var err error
		ts, err = time.Parse(time.RFC3339Nano, raw.Timestamp)
		if err != nil {
			return nil, fmt.Errorf("invalid timestamp %q: %w", raw.Timestamp, err)
		}
	}

	sev, _ := model.ParseSeverity(strings.ToUpper(raw.Severity))

	return &model.LogEntry{
		Timestamp: ts,
		Severity:  sev,
		Service:   raw.Service,
		Message:   raw.Message,
		Fields:    raw.Fields,
	}, nil
}

// ParseJSON decodes a JSON payload into a RawLog and then parses it.
func ParseJSON(data []byte) (*model.LogEntry, error) {
	var raw RawLog
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	return Parse(raw)
}
