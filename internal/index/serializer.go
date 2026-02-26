package index

import (
	"compress/gzip"
	"encoding/gob"
	"fmt"
	"os"

	"github.com/smitlila/logagg/internal/model"
)

type indexSnapshot struct {
	Postings map[string]PostingList
	Entries  map[string]*model.LogEntry
}

// Save persists an InvertedIndex to a gzip-compressed gob file.
func Save(idx *InvertedIndex, path string) error {
	idx.mu.RLock()
	snap := indexSnapshot{
		Postings: idx.postings,
		Entries:  idx.entries,
	}
	idx.mu.RUnlock()

	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create index file: %w", err)
	}
	defer f.Close()

	gz := gzip.NewWriter(f)
	if err := gob.NewEncoder(gz).Encode(snap); err != nil {
		return fmt.Errorf("encode index: %w", err)
	}
	return gz.Close()
}

// Load restores an InvertedIndex from a file written by Save.
func Load(path string) (*InvertedIndex, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open index file: %w", err)
	}
	defer f.Close()

	gz, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	defer gz.Close()

	var snap indexSnapshot
	if err := gob.NewDecoder(gz).Decode(&snap); err != nil {
		return nil, fmt.Errorf("decode index: %w", err)
	}

	return &InvertedIndex{
		postings: snap.Postings,
		entries:  snap.Entries,
	}, nil
}
