package query

import (
	"github.com/smitlila/logagg/internal/model"
)

// Filter returns true if the entry matches the query constraints.
func Filter(q *Query, e *model.LogEntry) bool {
	if q.Service != "" && e.Service != q.Service {
		return false
	}
	if q.Severity != nil && e.Severity != *q.Severity {
		return false
	}
	if !q.From.IsZero() && e.Timestamp.Before(q.From) {
		return false
	}
	if !q.To.IsZero() && e.Timestamp.After(q.To) {
		return false
	}
	return true
}
