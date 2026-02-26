package storage

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/smitlila/logagg/internal/model"
)

// WAL is an append-only write-ahead log that persists entries to disk before
// they are indexed. Provides crash recovery on restart.
type WAL struct {
	mu   sync.Mutex
	dir  string
	file *os.File
	enc  *json.Encoder
}

// OpenWAL opens (or creates) the WAL in the given directory.
func OpenWAL(dir string) (*WAL, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create wal dir: %w", err)
	}
	path := filepath.Join(dir, "wal.log")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, fmt.Errorf("open wal: %w", err)
	}
	return &WAL{dir: dir, file: f, enc: json.NewEncoder(f)}, nil
}

// Append writes a log entry to the WAL.
func (w *WAL) Append(entry *model.LogEntry) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.enc.Encode(entry)
}

// Replay reads all entries from the WAL and calls fn for each one.
func (w *WAL) Replay(fn func(*model.LogEntry) error) error {
	path := filepath.Join(w.dir, "wal.log")
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		var entry model.LogEntry
		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
			continue // skip corrupt lines
		}
		if err := fn(&entry); err != nil {
			return err
		}
	}
	return scanner.Err()
}

// Truncate clears the WAL after a successful flush to segment storage.
func (w *WAL) Truncate() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if err := w.file.Truncate(0); err != nil {
		return err
	}
	_, err := w.file.Seek(0, 0)
	return err
}

// Close closes the underlying file.
func (w *WAL) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.file.Close()
}
