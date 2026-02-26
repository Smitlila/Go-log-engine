package ingestion

import (
	"context"
	"fmt"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/smitlila/logagg/internal/model"
	pb "github.com/smitlila/logagg/proto/pb"
)

// mockAcceptor captures accepted entries for assertions.
type mockAcceptor struct {
	entries []*model.LogEntry
	err     error
}

func (m *mockAcceptor) Accept(e *model.LogEntry) error {
	if m.err != nil {
		return m.err
	}
	m.entries = append(m.entries, e)
	return nil
}

func TestGRPCServerIngestLog(t *testing.T) {
	tests := []struct {
		name      string
		req       *pb.IngestLogRequest
		accErr    error
		wantOK    bool
		wantErrRPC bool
	}{
		{
			name: "valid entry",
			req: &pb.IngestLogRequest{
				Timestamp: timestamppb.New(time.Now()),
				Severity:  "ERROR",
				Service:   "auth-service",
				Message:   "login failed",
				Fields:    map[string]string{"user": "alice"},
			},
			wantOK: true,
		},
		{
			name:       "missing service",
			req:        &pb.IngestLogRequest{Message: "hello"},
			wantOK:     false,
			wantErrRPC: true,
		},
		{
			name:       "missing message",
			req:        &pb.IngestLogRequest{Service: "svc"},
			wantOK:     false,
			wantErrRPC: true,
		},
		{
			name: "acceptor error propagates",
			req: &pb.IngestLogRequest{
				Service: "svc",
				Message: "msg",
			},
			accErr:     fmt.Errorf("disk full"),
			wantOK:     false,
			wantErrRPC: true,
		},
		{
			name: "nil timestamp defaults to now",
			req: &pb.IngestLogRequest{
				Service:  "svc",
				Message:  "msg",
				Severity: "INFO",
			},
			wantOK: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			acc := &mockAcceptor{err: tt.accErr}
			srv := NewGRPCServer(acc)
			resp, err := srv.IngestLog(context.Background(), tt.req)

			if tt.wantErrRPC && err == nil {
				t.Errorf("expected RPC error, got nil")
			}
			if !tt.wantErrRPC && err != nil {
				t.Errorf("unexpected RPC error: %v", err)
			}
			if resp != nil && resp.Ok != tt.wantOK {
				t.Errorf("resp.Ok = %v, want %v", resp.Ok, tt.wantOK)
			}
			if tt.wantOK && len(acc.entries) != 1 {
				t.Errorf("expected 1 accepted entry, got %d", len(acc.entries))
			}
		})
	}
}

func TestGRPCServerToEntrySeverity(t *testing.T) {
	tests := []struct {
		sevStr  string
		wantSev model.Severity
	}{
		{"DEBUG", model.SeverityDebug},
		{"INFO", model.SeverityInfo},
		{"WARN", model.SeverityWarn},
		{"ERROR", model.SeverityError},
		{"FATAL", model.SeverityFatal},
		{"", model.SeverityInfo}, // default
		{"UNKNOWN", model.SeverityInfo}, // default
	}

	for _, tt := range tests {
		t.Run(tt.sevStr, func(t *testing.T) {
			acc := &mockAcceptor{}
			srv := NewGRPCServer(acc)
			_, _ = srv.IngestLog(context.Background(), &pb.IngestLogRequest{
				Service:  "svc",
				Message:  "msg",
				Severity: tt.sevStr,
			})
			if len(acc.entries) == 0 {
				t.Fatal("no entry accepted")
			}
			if acc.entries[0].Severity != tt.wantSev {
				t.Errorf("severity = %v, want %v", acc.entries[0].Severity, tt.wantSev)
			}
		})
	}
}
