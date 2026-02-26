#!/usr/bin/env bash
# generate_logs.sh — continuously sends dummy log entries to the logagg HTTP endpoint.

set -euo pipefail

SERVER="${LOGAGG_SERVER:-http://localhost:8080}"
ENDPOINT="${SERVER}/api/v1/ingest"
INTERVAL="${INTERVAL:-0.5}" # seconds between log entries

SERVICES=("auth-service" "payment-service" "api-gateway" "user-service" "notification-service")
SEVERITIES=("DEBUG" "INFO" "INFO" "INFO" "WARN" "ERROR" "FATAL")
MESSAGES=(
  "request completed successfully"
  "user authenticated"
  "cache miss — fetching from database"
  "payment processed"
  "retry attempt 1"
  "database connection timeout"
  "null pointer exception in handler"
  "config reloaded"
  "rate limit exceeded for client"
  "health check passed"
)

echo "Sending logs to ${ENDPOINT} every ${INTERVAL}s — Ctrl+C to stop"

while true; do
  SERVICE="${SERVICES[$RANDOM % ${#SERVICES[@]}]}"
  SEVERITY="${SEVERITIES[$RANDOM % ${#SEVERITIES[@]}]}"
  MESSAGE="${MESSAGES[$RANDOM % ${#MESSAGES[@]}]}"
  TS=$(date -u +"%Y-%m-%dT%H:%M:%SZ")

  PAYLOAD=$(printf '{"timestamp":"%s","severity":"%s","service":"%s","message":"%s","fields":{"host":"node-%d"}}' \
    "$TS" "$SEVERITY" "$SERVICE" "$MESSAGE" $(( RANDOM % 5 + 1 )))

  STATUS=$(curl -s -o /dev/null -w "%{http_code}" \
    -X POST "${ENDPOINT}" \
    -H "Content-Type: application/json" \
    -d "${PAYLOAD}") || STATUS="ERR"

  echo "[${TS}] ${STATUS} ${SEVERITY} ${SERVICE}: ${MESSAGE}"
  sleep "${INTERVAL}"
done
