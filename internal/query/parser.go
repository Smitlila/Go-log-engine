package query

import (
	"strings"
	"time"

	"github.com/smitlila/logagg/internal/model"
)

// Query holds the parsed fields of a search request.
type Query struct {
	Text     string
	Service  string
	Severity *model.Severity
	From     time.Time
	To       time.Time
	Limit    int
}

// Parse builds a Query from raw string parameters.
func Parse(text, service, severity, from, to string, limit int) (*Query, error) {
	q := &Query{
		Text:    strings.TrimSpace(text),
		Service: strings.TrimSpace(service),
		Limit:   limit,
	}
	if q.Limit <= 0 {
		q.Limit = 100
	}

	if severity != "" {
		sev, ok := model.ParseSeverity(strings.ToUpper(severity))
		if ok {
			q.Severity = &sev
		}
	}

	var err error
	if from != "" {
		if q.From, err = time.Parse(time.RFC3339, from); err != nil {
			return nil, err
		}
	}
	if to != "" {
		if q.To, err = time.Parse(time.RFC3339, to); err != nil {
			return nil, err
		}
	}
	return q, nil
}
