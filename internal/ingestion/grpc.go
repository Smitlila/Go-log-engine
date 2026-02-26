package ingestion

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/smitlila/logagg/internal/model"
	pb "github.com/smitlila/logagg/proto/pb"
)

// GRPCServer implements pb.LogIngestionServer.
type GRPCServer struct {
	pb.UnimplementedLogIngestionServer
	acceptor Acceptor
}

// NewGRPCServer creates a GRPCServer backed by the given acceptor.
func NewGRPCServer(acceptor Acceptor) *GRPCServer {
	return &GRPCServer{acceptor: acceptor}
}

// IngestLog handles a single unary log ingestion RPC.
func (s *GRPCServer) IngestLog(_ context.Context, req *pb.IngestLogRequest) (*pb.IngestLogResponse, error) {
	entry, err := s.toEntry(req)
	if err != nil {
		return &pb.IngestLogResponse{Ok: false, Error: err.Error()}, status.Error(codes.InvalidArgument, err.Error())
	}
	if err := s.acceptor.Accept(entry); err != nil {
		return &pb.IngestLogResponse{Ok: false, Error: err.Error()}, status.Error(codes.Internal, err.Error())
	}
	return &pb.IngestLogResponse{Id: entry.ID, Ok: true}, nil
}

// IngestStream handles a client-streaming ingestion RPC.
func (s *GRPCServer) IngestStream(stream pb.LogIngestion_IngestStreamServer) error {
	var accepted, rejected uint64
	for {
		req, err := stream.Recv()
		if err != nil {
			break // io.EOF or client disconnect
		}
		entry, err := s.toEntry(req)
		if err != nil {
			rejected++
			continue
		}
		if err := s.acceptor.Accept(entry); err != nil {
			rejected++
			continue
		}
		accepted++
	}
	return stream.SendAndClose(&pb.IngestStreamResponse{Accepted: accepted, Rejected: rejected})
}

func (s *GRPCServer) toEntry(req *pb.IngestLogRequest) (*model.LogEntry, error) {
	if req.Service == "" {
		return nil, fmt.Errorf("service is required")
	}
	if req.Message == "" {
		return nil, fmt.Errorf("message is required")
	}

	ts := time.Now().UTC()
	if req.Timestamp != nil {
		ts = req.Timestamp.AsTime()
	}

	sev, _ := model.ParseSeverity(req.Severity)

	fields := make(map[string]string, len(req.Fields))
	for k, v := range req.Fields {
		fields[k] = v
	}

	return &model.LogEntry{
		Timestamp: ts,
		Severity:  sev,
		Service:   req.Service,
		Message:   req.Message,
		Fields:    fields,
	}, nil
}
