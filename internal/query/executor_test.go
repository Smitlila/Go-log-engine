package query

import (
	"testing"
	"time"

	"github.com/smitlila/logagg/internal/index"
	"github.com/smitlila/logagg/internal/model"
)

func makeTestEntry(id, svc, msg string, sev model.Severity, t time.Time) *model.LogEntry {
	return &model.LogEntry{ID: id, Service: svc, Message: msg, Severity: sev, Timestamp: t}
}

func setupExecutor(entries ...*model.LogEntry) *Executor {
	idx := index.NewInvertedIndex()
	for _, e := range entries {
		idx.Add(e)
	}
	return NewExecutor(idx)
}

func TestExecutorRun(t *testing.T) {
	now := time.Now()
	exec := setupExecutor(
		makeTestEntry("1", "auth", "user login failed", model.SeverityError, now.Add(-3*time.Minute)),
		makeTestEntry("2", "payment", "transaction processed", model.SeverityInfo, now.Add(-2*time.Minute)),
		makeTestEntry("3", "auth", "user logout success", model.SeverityInfo, now.Add(-1*time.Minute)),
		makeTestEntry("4", "payment", "payment failed retry", model.SeverityWarn, now),
	)

	tests := []struct {
		name      string
		q         *Query
		wantCount int
		wantIDs   []string // if non-nil, order matters (newest-first)
	}{
		{
			name:      "no filters returns all",
			q:         &Query{Limit: 100},
			wantCount: 4,
		},
		{
			name:      "text: login",
			q:         &Query{Text: "login", Limit: 100},
			wantCount: 1,
			wantIDs:   []string{"1"},
		},
		{
			name:      "text: user (matches 2 entries)",
			q:         &Query{Text: "user", Limit: 100},
			wantCount: 2,
		},
		{
			name:      "service filter",
			q:         &Query{Service: "payment", Limit: 100},
			wantCount: 2,
		},
		{
			name:      "severity filter",
			q:         &Query{Severity: sevPtr(model.SeverityError), Limit: 100},
			wantCount: 1,
			wantIDs:   []string{"1"},
		},
		{
			name:      "limit respected",
			q:         &Query{Limit: 2},
			wantCount: 2,
		},
		{
			name:      "time range: last 90 seconds",
			q:         &Query{From: now.Add(-90 * time.Second), Limit: 100},
			wantCount: 2, // entries 3 and 4
		},
		{
			name:      "text + service combined",
			q:         &Query{Text: "failed", Service: "payment", Limit: 100},
			wantCount: 1,
			wantIDs:   []string{"4"},
		},
		{
			name:      "no match",
			q:         &Query{Text: "xyznonexistent", Limit: 100},
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results := exec.Run(tt.q)
			if len(results) != tt.wantCount {
				t.Errorf("got %d results, want %d", len(results), tt.wantCount)
			}
			if tt.wantIDs != nil {
				for i, id := range tt.wantIDs {
					if i >= len(results) {
						t.Errorf("result[%d] missing, want ID %q", i, id)
						continue
					}
					if results[i].ID != id {
						t.Errorf("result[%d].ID = %q, want %q", i, results[i].ID, id)
					}
				}
			}
			// Verify newest-first ordering.
			for i := 1; i < len(results); i++ {
				if results[i].Timestamp.After(results[i-1].Timestamp) {
					t.Errorf("results not sorted newest-first at index %d", i)
				}
			}
		})
	}
}
