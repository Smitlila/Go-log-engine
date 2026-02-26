# logagg

A lightweight, self-hosted log aggregation server written in Go.

## Features

- **HTTP & gRPC ingestion** — ingest logs over REST or gRPC streaming
- **Write-ahead log (WAL)** — crash-safe persistence before indexing
- **Compressed segments** — immutable gzip segment files on disk
- **Inverted index** — full-text search over log messages and fields
- **Time / severity / service filters** — fast post-index filtering
- **Live tail** — WebSocket endpoint for real-time log streaming
- **Retention policy** — automatic deletion of old segments
- **Web dashboard** — search UI and live tail in the browser

## Quick start

```bash
# Build and run
make run

# Stream dummy logs in another terminal
make generate-logs

# Open the dashboard
open http://localhost:8080
```

## Docker Compose

```bash
make docker-up
```

This starts the server plus two dummy log generators.

## CLI

```bash
# Search logs
./bin/logcli -q "connection timeout" -service api-gateway -severity ERROR

# Filter by time range
./bin/logcli -q "payment" -from 2024-01-01T00:00:00Z -to 2024-01-02T00:00:00Z
```

## Configuration

Edit `configs/config.yaml` or set `CONFIG_PATH` environment variable.

| Key               | Default            | Description                        |
|-------------------|--------------------|------------------------------------|
| `http_addr`       | `:8080`            | HTTP server listen address         |
| `grpc_addr`       | `:9090`            | gRPC server listen address         |
| `data_dir`        | `./data/segments`  | Compressed segment storage         |
| `wal_dir`         | `./data/wal`       | Write-ahead log directory          |
| `retention_ttl`   | `168h`             | Segment retention period (7 days)  |
| `flush_threshold` | `1000`             | Entries buffered before flushing   |

## API

| Method | Path               | Description                 |
|--------|--------------------|-----------------------------|
| POST   | `/api/v1/ingest`   | Ingest a single log entry   |
| GET    | `/api/v1/query`    | Search logs                 |
| GET    | `/api/v1/tail`     | WebSocket live tail         |
| GET    | `/healthz`         | Health check                |

### Ingest payload

```json
{
  "timestamp": "2024-01-15T10:30:00Z",
  "severity": "ERROR",
  "service": "payment-service",
  "message": "database connection timeout",
  "fields": { "host": "node-1", "region": "us-east-1" }
}
```

## Project structure

```
logagg/
├── cmd/            # Entrypoints (server, CLI)
├── internal/
│   ├── ingestion/  # HTTP & gRPC handlers + parser
│   ├── storage/    # WAL, segments, store, retention
│   ├── index/      # Inverted index, tokenizer, serializer
│   ├── query/      # Query parser, executor, filters
│   ├── streaming/  # WebSocket hub & handlers
│   └── model/      # LogEntry struct & Severity enum
├── proto/          # Protobuf definitions
├── web/            # Dashboard (HTML/CSS/JS)
├── configs/        # Server configuration
└── scripts/        # Log generator & proto codegen
```

## Regenerating protobuf code

```bash
# Requires: protoc, protoc-gen-go, protoc-gen-go-grpc
make proto
```
