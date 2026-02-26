package model

import "testing"

func TestSeverityString(t *testing.T) {
	cases := []struct {
		sev  Severity
		want string
	}{
		{SeverityDebug, "DEBUG"},
		{SeverityInfo, "INFO"},
		{SeverityWarn, "WARN"},
		{SeverityError, "ERROR"},
		{SeverityFatal, "FATAL"},
		{Severity(99), "UNKNOWN"},
	}
	for _, c := range cases {
		if got := c.sev.String(); got != c.want {
			t.Errorf("Severity(%d).String() = %q, want %q", c.sev, got, c.want)
		}
	}
}

func TestParseSeverity(t *testing.T) {
	cases := []struct {
		input   string
		wantSev Severity
		wantOK  bool
	}{
		{"DEBUG", SeverityDebug, true},
		{"INFO", SeverityInfo, true},
		{"WARN", SeverityWarn, true},
		{"WARNING", SeverityWarn, true},
		{"ERROR", SeverityError, true},
		{"FATAL", SeverityFatal, true},
		{"TRACE", SeverityInfo, false},
		{"", SeverityInfo, false},
	}
	for _, c := range cases {
		got, ok := ParseSeverity(c.input)
		if ok != c.wantOK {
			t.Errorf("ParseSeverity(%q) ok=%v, want %v", c.input, ok, c.wantOK)
		}
		if ok && got != c.wantSev {
			t.Errorf("ParseSeverity(%q) = %v, want %v", c.input, got, c.wantSev)
		}
	}
}
