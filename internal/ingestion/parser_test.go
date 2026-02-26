package ingestion

import (
	"testing"
	"time"

	"github.com/smitlila/logagg/internal/model"
)

func TestParseValid(t *testing.T) {
	raw := RawLog{
		Timestamp: "2024-03-15T10:00:00Z",
		Severity:  "ERROR",
		Service:   "api-gateway",
		Message:   "upstream timeout",
		Fields:    map[string]string{"host": "node-1"},
	}
	entry, err := Parse(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if entry.Service != "api-gateway" {
		t.Errorf("Service = %q, want api-gateway", entry.Service)
	}
	if entry.Severity != model.SeverityError {
		t.Errorf("Severity = %v, want ERROR", entry.Severity)
	}
	if entry.Fields["host"] != "node-1" {
		t.Errorf("Fields[host] = %q, want node-1", entry.Fields["host"])
	}
}

func TestParseMissingService(t *testing.T) {
	_, err := Parse(RawLog{Message: "hello"})
	if err == nil {
		t.Error("expected error for missing service, got nil")
	}
}

func TestParseMissingMessage(t *testing.T) {
	_, err := Parse(RawLog{Service: "svc"})
	if err == nil {
		t.Error("expected error for missing message, got nil")
	}
}

func TestParseDefaultsTimestampToNow(t *testing.T) {
	before := time.Now()
	entry, err := Parse(RawLog{Service: "svc", Message: "msg"})
	after := time.Now()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if entry.Timestamp.Before(before) || entry.Timestamp.After(after) {
		t.Errorf("timestamp %v not in expected range [%v, %v]", entry.Timestamp, before, after)
	}
}

func TestParseBadTimestamp(t *testing.T) {
	_, err := Parse(RawLog{Service: "svc", Message: "msg", Timestamp: "not-a-time"})
	if err == nil {
		t.Error("expected error for invalid timestamp, got nil")
	}
}

func TestParseJSON(t *testing.T) {
	payload := `{"service":"auth","message":"login ok","severity":"INFO"}`
	entry, err := ParseJSON([]byte(payload))
	if err != nil {
		t.Fatalf("ParseJSON error: %v", err)
	}
	if entry.Service != "auth" {
		t.Errorf("Service = %q, want auth", entry.Service)
	}
}

func TestParseJSONInvalid(t *testing.T) {
	_, err := ParseJSON([]byte("not json"))
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}
