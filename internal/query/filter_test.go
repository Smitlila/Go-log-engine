package query

import (
	"testing"
	"time"

	"github.com/smitlila/logagg/internal/model"
)

func entry(svc string, sev model.Severity, ts time.Time) *model.LogEntry {
	return &model.LogEntry{Service: svc, Severity: sev, Timestamp: ts}
}

func sevPtr(s model.Severity) *model.Severity { return &s }

func TestFilterService(t *testing.T) {
	e := entry("auth", model.SeverityInfo, time.Now())

	if !Filter(&Query{Service: "auth"}, e) {
		t.Error("expected match for same service")
	}
	if Filter(&Query{Service: "payment"}, e) {
		t.Error("expected no match for different service")
	}
}

func TestFilterSeverity(t *testing.T) {
	e := entry("svc", model.SeverityError, time.Now())

	if !Filter(&Query{Severity: sevPtr(model.SeverityError)}, e) {
		t.Error("expected match for same severity")
	}
	if Filter(&Query{Severity: sevPtr(model.SeverityInfo)}, e) {
		t.Error("expected no match for different severity")
	}
}

func TestFilterTimeRange(t *testing.T) {
	now := time.Now()
	e := entry("svc", model.SeverityInfo, now)

	if !Filter(&Query{From: now.Add(-time.Minute), To: now.Add(time.Minute)}, e) {
		t.Error("expected match within time range")
	}
	if Filter(&Query{From: now.Add(time.Second)}, e) {
		t.Error("expected no match: entry is before From")
	}
	if Filter(&Query{To: now.Add(-time.Second)}, e) {
		t.Error("expected no match: entry is after To")
	}
}

func TestFilterNoConstraints(t *testing.T) {
	e := entry("any", model.SeverityDebug, time.Now())
	if !Filter(&Query{}, e) {
		t.Error("empty query should match everything")
	}
}
