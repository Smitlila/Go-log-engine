#!/usr/bin/env bash
# proto_gen.sh — regenerates Go code from proto/logagg.proto.
# Requires: protoc, protoc-gen-go, protoc-gen-go-grpc

set -euo pipefail

PROTO_DIR="proto"
OUT_DIR="proto/pb"

mkdir -p "${OUT_DIR}"

protoc \
  --proto_path="${PROTO_DIR}" \
  --go_out="${OUT_DIR}" \
  --go_opt=paths=source_relative \
  --go-grpc_out="${OUT_DIR}" \
  --go-grpc_opt=paths=source_relative \
  "${PROTO_DIR}/logagg.proto"

echo "Proto generation complete → ${OUT_DIR}"
