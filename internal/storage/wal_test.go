package storage

import (
	"os"
	"testing"
	"time"

	"github.com/smitlila/logagg/internal/model"
)

func TestWALAppendAndReplay(t *testing.T) {
	dir := t.TempDir()
	wal, err := OpenWAL(dir)
	if err != nil {
		t.Fatalf("OpenWAL: %v", err)
	}
	defer wal.Close()

	entries := []*model.LogEntry{
		{ID: "1", Timestamp: time.Now(), Service: "svc", Message: "first"},
		{ID: "2", Timestamp: time.Now(), Service: "svc", Message: "second"},
	}
	for _, e := range entries {
		if err := wal.Append(e); err != nil {
			t.Fatalf("Append: %v", err)
		}
	}

	var replayed []*model.LogEntry
	if err := wal.Replay(func(e *model.LogEntry) error {
		replayed = append(replayed, e)
		return nil
	}); err != nil {
		t.Fatalf("Replay: %v", err)
	}

	if len(replayed) != 2 {
		t.Fatalf("Replay returned %d entries, want 2", len(replayed))
	}
	if replayed[0].ID != "1" || replayed[1].ID != "2" {
		t.Errorf("unexpected IDs: %v", replayed)
	}
}

func TestWALTruncate(t *testing.T) {
	dir := t.TempDir()
	wal, err := OpenWAL(dir)
	if err != nil {
		t.Fatalf("OpenWAL: %v", err)
	}
	defer wal.Close()

	_ = wal.Append(&model.LogEntry{ID: "1", Service: "svc", Message: "msg"})
	if err := wal.Truncate(); err != nil {
		t.Fatalf("Truncate: %v", err)
	}

	var count int
	_ = wal.Replay(func(_ *model.LogEntry) error { count++; return nil })
	if count != 0 {
		t.Errorf("after truncate, replay returned %d entries, want 0", count)
	}
}

func TestWALReplayMissingFile(t *testing.T) {
	dir := t.TempDir()
	// Remove any file that might have been created
	os.Remove(dir + "/wal.log")

	wal := &WAL{dir: dir}
	var count int
	err := wal.Replay(func(_ *model.LogEntry) error { count++; return nil })
	if err != nil {
		t.Errorf("Replay on missing file should not error, got: %v", err)
	}
	if count != 0 {
		t.Errorf("expected 0 replayed entries, got %d", count)
	}
}
