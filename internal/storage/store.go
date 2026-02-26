package storage

import (
	"fmt"
	"sync"
	"time"

	"github.com/smitlila/logagg/internal/model"
)

const flushThreshold = 1000 // flush to segment after this many buffered entries

// Store coordinates the WAL, in-memory buffer, and segment files.
type Store struct {
	mu       sync.Mutex
	wal      *WAL
	dataDir  string
	buffer   []*model.LogEntry
	listeners []func(*model.LogEntry)
}

// NewStore creates a Store backed by the given WAL and segment directory.
func NewStore(wal *WAL, dataDir string) (*Store, error) {
	s := &Store{wal: wal, dataDir: dataDir}
	// Replay WAL into buffer on startup.
	if err := wal.Replay(func(e *model.LogEntry) error {
		s.buffer = append(s.buffer, e)
		return nil
	}); err != nil {
		return nil, fmt.Errorf("wal replay: %w", err)
	}
	return s, nil
}

// Append persists an entry to the WAL and adds it to the in-memory buffer.
func (s *Store) Append(entry *model.LogEntry) error {
	if entry.ID == "" {
		entry.ID = fmt.Sprintf("%d", time.Now().UnixNano())
	}
	if err := s.wal.Append(entry); err != nil {
		return fmt.Errorf("wal append: %w", err)
	}
	s.mu.Lock()
	s.buffer = append(s.buffer, entry)
	shouldFlush := len(s.buffer) >= flushThreshold
	listeners := s.listeners
	s.mu.Unlock()

	for _, fn := range listeners {
		fn(entry)
	}

	if shouldFlush {
		return s.Flush()
	}
	return nil
}

// Flush writes the current buffer to a compressed segment and truncates the WAL.
func (s *Store) Flush() error {
	s.mu.Lock()
	toFlush := make([]*model.LogEntry, len(s.buffer))
	copy(toFlush, s.buffer)
	s.mu.Unlock()

	if len(toFlush) == 0 {
		return nil
	}
	if _, err := WriteSegment(s.dataDir, toFlush); err != nil {
		return err
	}
	if err := s.wal.Truncate(); err != nil {
		return err
	}
	s.mu.Lock()
	s.buffer = s.buffer[:0]
	s.mu.Unlock()
	return nil
}

// Subscribe registers a callback invoked for every new entry appended.
func (s *Store) Subscribe(fn func(*model.LogEntry)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.listeners = append(s.listeners, fn)
}

// Buffer returns a snapshot of the in-memory buffer (unflushed entries).
func (s *Store) Buffer() []*model.LogEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	snap := make([]*model.LogEntry, len(s.buffer))
	copy(snap, s.buffer)
	return snap
}

// Close flushes remaining entries and closes the WAL.
func (s *Store) Close() error {
	if err := s.Flush(); err != nil {
		return err
	}
	return s.wal.Close()
}
