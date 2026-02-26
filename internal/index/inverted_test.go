package index

import (
	"testing"
	"time"

	"github.com/smitlila/logagg/internal/model"
)

func makeEntry(id, msg string) *model.LogEntry {
	return &model.LogEntry{
		ID:        id,
		Timestamp: time.Now(),
		Severity:  model.SeverityInfo,
		Service:   "test-svc",
		Message:   msg,
	}
}

func TestInvertedIndexAddAndSearch(t *testing.T) {
	idx := NewInvertedIndex()

	idx.Add(makeEntry("1", "database connection timeout"))
	idx.Add(makeEntry("2", "user authentication failed"))
	idx.Add(makeEntry("3", "database query executed successfully"))

	if sz := idx.Size(); sz != 3 {
		t.Fatalf("Size() = %d, want 3", sz)
	}

	// Single token
	res := idx.Search("database")
	if len(res) != 2 {
		t.Errorf("Search(database): got %d results, want 2", len(res))
	}

	// Multi-token intersection
	res = idx.Search("database timeout")
	if len(res) != 1 || res[0].ID != "1" {
		t.Errorf("Search(database timeout): got %v, want [id=1]", res)
	}

	// No match
	res = idx.Search("payment")
	if len(res) != 0 {
		t.Errorf("Search(payment): got %d results, want 0", len(res))
	}
}

func TestInvertedIndexDeduplicatesTokens(t *testing.T) {
	idx := NewInvertedIndex()
	idx.Add(makeEntry("1", "error error error"))
	// posting list for "error" should contain "1" exactly once
	res := idx.Search("error")
	if len(res) != 1 {
		t.Errorf("expected 1 result, got %d", len(res))
	}
}
