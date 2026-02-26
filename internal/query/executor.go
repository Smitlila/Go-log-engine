package query

import (
	"sort"

	"github.com/smitlila/logagg/internal/index"
	"github.com/smitlila/logagg/internal/model"
)

// Executor runs queries against the index and applies post-filters.
type Executor struct {
	idx *index.InvertedIndex
}

// NewExecutor creates an Executor backed by the given index.
func NewExecutor(idx *index.InvertedIndex) *Executor {
	return &Executor{idx: idx}
}

// Run executes a parsed Query and returns matching log entries.
func (ex *Executor) Run(q *Query) []*model.LogEntry {
	var candidates []*model.LogEntry

	if q.Text != "" {
		candidates = ex.idx.Search(q.Text)
	} else {
		candidates = ex.idx.All()
	}

	var results []*model.LogEntry
	for _, e := range candidates {
		if Filter(q, e) {
			results = append(results, e)
		}
	}

	// Sort newest-first.
	sort.Slice(results, func(i, j int) bool {
		return results[i].Timestamp.After(results[j].Timestamp)
	})

	if q.Limit > 0 && len(results) > q.Limit {
		results = results[:q.Limit]
	}
	return results
}
