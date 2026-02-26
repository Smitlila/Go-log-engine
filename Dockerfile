FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /logagg ./cmd/server

# ── Runtime image ────────────────────────────────────────────────────────────
FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /logagg

COPY --from=builder /logagg          ./logagg
COPY configs/config.yaml             ./configs/config.yaml
COPY web/                            ./web/

EXPOSE 8080 9090

ENTRYPOINT ["./logagg"]
