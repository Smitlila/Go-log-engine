package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"

	"github.com/smitlila/logagg/internal/index"
	"github.com/smitlila/logagg/internal/ingestion"
	"github.com/smitlila/logagg/internal/model"
	"github.com/smitlila/logagg/internal/query"
	"github.com/smitlila/logagg/internal/storage"
	"github.com/smitlila/logagg/internal/streaming"
	pb "github.com/smitlila/logagg/proto/pb"
	"gopkg.in/yaml.v3"
)

type Config struct {
	HTTPAddr     string `yaml:"http_addr"`
	GRPCAddr     string `yaml:"grpc_addr"`
	DataDir      string `yaml:"data_dir"`
	WALDir       string `yaml:"wal_dir"`
	RetentionTTL string `yaml:"retention_ttl"`
}

func loadConfig(path string) (*Config, error) {
	cfg := &Config{
		HTTPAddr:     ":8080",
		GRPCAddr:     ":9090",
		DataDir:      "./data/segments",
		WALDir:       "./data/wal",
		RetentionTTL: "168h",
	}
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, err
	}
	defer f.Close()
	if err := yaml.NewDecoder(f).Decode(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// acceptor wires store + index + hub together.
type acceptor struct {
	store *storage.Store
	idx   *index.InvertedIndex
	hub   *streaming.Hub
}

func (a *acceptor) Accept(entry *model.LogEntry) error {
	if err := a.store.Append(entry); err != nil {
		return err
	}
	a.idx.Add(entry)
	a.hub.Broadcast(entry)
	return nil
}

func main() {
	cfgPath := "configs/config.yaml"
	if v := os.Getenv("CONFIG_PATH"); v != "" {
		cfgPath = v
	}

	cfg, err := loadConfig(cfgPath)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// Storage
	wal, err := storage.OpenWAL(cfg.WALDir)
	if err != nil {
		log.Fatalf("open WAL: %v", err)
	}
	store, err := storage.NewStore(wal, cfg.DataDir)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	defer store.Close()

	// Index — replay WAL into memory on startup
	idx := index.NewInvertedIndex()
	for _, e := range store.Buffer() {
		idx.Add(e)
	}

	// Streaming hub
	hub := streaming.NewHub()

	// Retention
	ttl, err := time.ParseDuration(cfg.RetentionTTL)
	if err != nil {
		log.Fatalf("bad retention_ttl: %v", err)
	}
	go storage.NewRetentionPolicy(cfg.DataDir, ttl).Run(time.Hour)

	// Acceptor ties everything together
	acc := &acceptor{store: store, idx: idx, hub: hub}

	// ── gRPC server ────────────────────────────────────────────────────────
	grpcLn, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		log.Printf("warning: gRPC listen on %s failed (%v) — gRPC disabled", cfg.GRPCAddr, err)
	} else {
		grpcSrv := grpc.NewServer()
		pb.RegisterLogIngestionServer(grpcSrv, ingestion.NewGRPCServer(acc))
		go func() {
			log.Printf("gRPC listening on %s", cfg.GRPCAddr)
			if err := grpcSrv.Serve(grpcLn); err != nil {
				log.Printf("gRPC server error: %v", err)
			}
		}()
	}

	// ── HTTP routes ────────────────────────────────────────────────────────
	mux := http.NewServeMux()

	// Dashboard
	mux.Handle("/", http.FileServer(http.Dir("web")))

	// Ingest (spec: POST /api/logs)
	mux.Handle("/api/logs", ingestion.HTTPHandler(acc))
	mux.Handle("/api/v1/ingest", ingestion.HTTPHandler(acc)) // alias

	// Query (spec: GET /api/logs/search)
	exec := query.NewExecutor(idx)
	queryHandler := func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Query()
		limit := 100
		if ls := p.Get("limit"); ls != "" {
			fmt.Sscan(ls, &limit)
		}
		q, err := query.Parse(p.Get("q"), p.Get("service"), p.Get("severity"), p.Get("from"), p.Get("to"), limit)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		results := exec.Run(q)
		if results == nil {
			results = []*model.LogEntry{}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"entries": results, "count": len(results)})
	}
	mux.HandleFunc("/api/logs/search", queryHandler)
	mux.HandleFunc("/api/v1/query", queryHandler) // alias

	// Live tail WebSocket (spec: /ws/tail)
	mux.Handle("/ws/tail", streaming.Handler(hub))
	mux.Handle("/api/v1/tail", streaming.Handler(hub)) // alias

	// Health
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":      "ok",
			"indexed":     idx.Size(),
			"subscribers": hub.Count(),
		})
	})

	// ── HTTP server ────────────────────────────────────────────────────────
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	httpSrv := &http.Server{
		Addr:         cfg.HTTPAddr,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	go func() {
		log.Printf("logagg HTTP listening on http://localhost%s", cfg.HTTPAddr)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("HTTP server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down…")
	shutCtx, shutCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer shutCancel()
	if err := httpSrv.Shutdown(shutCtx); err != nil {
		log.Printf("HTTP shutdown error: %v", err)
	}
}
