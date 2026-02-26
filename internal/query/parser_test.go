package query

import (
	"testing"
	"time"

	"github.com/smitlila/logagg/internal/model"
)

func TestQueryParse(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		service  string
		severity string
		from     string
		to       string
		limit    int
		wantText string
		wantSev  *model.Severity
		wantErr  bool
	}{
		{
			name:     "plain text query",
			text:     " timeout ",
			wantText: "timeout",
		},
		{
			name:     "service filter",
			service:  "auth",
			wantText: "",
		},
		{
			name:     "severity INFO",
			severity: "INFO",
			wantSev:  sevPtr(model.SeverityInfo),
		},
		{
			name:     "severity lowercase",
			severity: "error",
			wantSev:  sevPtr(model.SeverityError),
		},
		{
			name:    "bad from time",
			from:    "not-a-time",
			wantErr: true,
		},
		{
			name:    "bad to time",
			to:      "also-bad",
			wantErr: true,
		},
		{
			name:     "valid from/to",
			from:     "2025-01-01T00:00:00Z",
			to:       "2025-12-31T23:59:59Z",
			wantText: "",
		},
		{
			name:     "default limit applied",
			limit:    0,
			wantText: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q, err := Parse(tt.text, tt.service, tt.severity, tt.from, tt.to, tt.limit)
			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if q.Text != tt.wantText {
				t.Errorf("Text = %q, want %q", q.Text, tt.wantText)
			}
			if tt.wantSev != nil && (q.Severity == nil || *q.Severity != *tt.wantSev) {
				t.Errorf("Severity = %v, want %v", q.Severity, tt.wantSev)
			}
			if q.Limit <= 0 {
				t.Errorf("Limit = %d, should be > 0", q.Limit)
			}
			if tt.from != "" {
				if q.From.IsZero() {
					t.Error("From should be set")
				}
			}
			if tt.to != "" {
				if q.To.IsZero() {
					t.Error("To should be set")
				}
				// Verify From < To
				if tt.from != "" && q.From.After(q.To) {
					t.Error("From is after To")
				}
			}
			_ = time.Now() // ensure time import is used
		})
	}
}
