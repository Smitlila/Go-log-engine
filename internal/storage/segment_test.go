package storage

import (
	"testing"
	"time"

	"github.com/smitlila/logagg/internal/model"
)

func TestWriteAndReadSegment(t *testing.T) {
	dir := t.TempDir()

	entries := []*model.LogEntry{
		{ID: "1", Timestamp: time.Now(), Service: "svc", Message: "alpha"},
		{ID: "2", Timestamp: time.Now().Add(time.Second), Service: "svc", Message: "beta"},
	}

	seg, err := WriteSegment(dir, entries)
	if err != nil {
		t.Fatalf("WriteSegment: %v", err)
	}

	got, err := ReadSegment(seg.Path)
	if err != nil {
		t.Fatalf("ReadSegment: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("ReadSegment returned %d entries, want 2", len(got))
	}
	if got[0].ID != "1" || got[1].ID != "2" {
		t.Errorf("unexpected IDs: %v", got)
	}
}

func TestWriteSegmentEmpty(t *testing.T) {
	_, err := WriteSegment(t.TempDir(), nil)
	if err == nil {
		t.Error("expected error for empty entries, got nil")
	}
}
