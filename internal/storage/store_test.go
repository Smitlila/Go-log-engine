package storage

import (
	"testing"
	"time"

	"github.com/smitlila/logagg/internal/model"
)

func makeStoreEntry(id, msg string) *model.LogEntry {
	return &model.LogEntry{ID: id, Timestamp: time.Now(), Service: "svc", Message: msg}
}

func TestStoreAppendAndBuffer(t *testing.T) {
	dir := t.TempDir()
	wal, err := OpenWAL(dir)
	if err != nil {
		t.Fatalf("OpenWAL: %v", err)
	}

	store, err := NewStore(wal, dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	defer store.Close()

	entries := []*model.LogEntry{
		makeStoreEntry("1", "alpha"),
		makeStoreEntry("2", "beta"),
		makeStoreEntry("3", "gamma"),
	}
	for _, e := range entries {
		if err := store.Append(e); err != nil {
			t.Fatalf("Append(%s): %v", e.ID, err)
		}
	}

	buf := store.Buffer()
	if len(buf) != 3 {
		t.Errorf("Buffer() len = %d, want 3", len(buf))
	}
}

func TestStoreIDAssignment(t *testing.T) {
	dir := t.TempDir()
	wal, _ := OpenWAL(dir)
	store, _ := NewStore(wal, dir)
	defer store.Close()

	e := &model.LogEntry{Service: "svc", Message: "no-id"}
	_ = store.Append(e)
	if e.ID == "" {
		t.Error("Append should assign an ID when entry.ID is empty")
	}
}

func TestStoreSubscribe(t *testing.T) {
	dir := t.TempDir()
	wal, _ := OpenWAL(dir)
	store, _ := NewStore(wal, dir)
	defer store.Close()

	var received []*model.LogEntry
	store.Subscribe(func(e *model.LogEntry) {
		received = append(received, e)
	})

	_ = store.Append(makeStoreEntry("1", "first"))
	_ = store.Append(makeStoreEntry("2", "second"))

	if len(received) != 2 {
		t.Errorf("subscriber received %d entries, want 2", len(received))
	}
}

func TestStoreFlush(t *testing.T) {
	dir := t.TempDir()
	wal, _ := OpenWAL(dir)
	store, _ := NewStore(wal, dir)
	defer store.Close()

	for i := 0; i < 5; i++ {
		_ = store.Append(makeStoreEntry(string(rune('a'+i)), "msg"))
	}

	if err := store.Flush(); err != nil {
		t.Fatalf("Flush: %v", err)
	}

	// After flush, buffer should be empty.
	if len(store.Buffer()) != 0 {
		t.Errorf("buffer not empty after flush, len = %d", len(store.Buffer()))
	}

	// Segment file should exist.
	segs, err := ListSegments(dir)
	if err != nil {
		t.Fatalf("ListSegments: %v", err)
	}
	if len(segs) == 0 {
		t.Error("no segment files after flush")
	}
}

func TestStoreWALReplay(t *testing.T) {
	dir := t.TempDir()

	// Write some entries and close.
	func() {
		wal, _ := OpenWAL(dir)
		store, _ := NewStore(wal, dir)
		_ = store.Append(makeStoreEntry("x", "before crash"))
		_ = store.Append(makeStoreEntry("y", "also before crash"))
		wal.Close() // intentionally close without flushing
	}()

	// Re-open — should replay from WAL.
	wal2, _ := OpenWAL(dir)
	store2, err := NewStore(wal2, dir)
	if err != nil {
		t.Fatalf("NewStore after replay: %v", err)
	}
	defer store2.Close()

	buf := store2.Buffer()
	if len(buf) != 2 {
		t.Errorf("after WAL replay: buffer len = %d, want 2", len(buf))
	}
}
