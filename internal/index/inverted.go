package index

import (
	"sync"

	"github.com/smitlila/logagg/internal/model"
)

// PostingList holds the IDs of log entries that contain a given token.
type PostingList []string

// InvertedIndex maps tokens to the IDs of log entries that contain them.
type InvertedIndex struct {
	mu       sync.RWMutex
	postings map[string]PostingList
	entries  map[string]*model.LogEntry
}

// NewInvertedIndex creates an empty InvertedIndex.
func NewInvertedIndex() *InvertedIndex {
	return &InvertedIndex{
		postings: make(map[string]PostingList),
		entries:  make(map[string]*model.LogEntry),
	}
}

// Add indexes a log entry.
func (idx *InvertedIndex) Add(entry *model.LogEntry) {
	tokens := Tokenize(entry.Message)
	for _, f := range entry.Fields {
		tokens = append(tokens, Tokenize(f)...)
	}

	idx.mu.Lock()
	defer idx.mu.Unlock()

	idx.entries[entry.ID] = entry
	seen := make(map[string]bool)
	for _, tok := range tokens {
		if seen[tok] {
			continue
		}
		seen[tok] = true
		idx.postings[tok] = append(idx.postings[tok], entry.ID)
	}
}

// Search returns log entries whose messages contain all of the given tokens.
func (idx *InvertedIndex) Search(query string) []*model.LogEntry {
	tokens := Tokenize(query)
	if len(tokens) == 0 {
		return nil
	}

	idx.mu.RLock()
	defer idx.mu.RUnlock()

	// Start with the posting list of the first token.
	candidates := make(map[string]bool)
	for _, id := range idx.postings[tokens[0]] {
		candidates[id] = true
	}

	// Intersect with remaining token posting lists.
	for _, tok := range tokens[1:] {
		next := make(map[string]bool)
		for _, id := range idx.postings[tok] {
			if candidates[id] {
				next[id] = true
			}
		}
		candidates = next
	}

	var results []*model.LogEntry
	for id := range candidates {
		if e, ok := idx.entries[id]; ok {
			results = append(results, e)
		}
	}
	return results
}

// All returns every indexed entry.
func (idx *InvertedIndex) All() []*model.LogEntry {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	out := make([]*model.LogEntry, 0, len(idx.entries))
	for _, e := range idx.entries {
		out = append(out, e)
	}
	return out
}

// Size returns the number of indexed entries.
func (idx *InvertedIndex) Size() int {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	return len(idx.entries)
}
