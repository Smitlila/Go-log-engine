.PHONY: build run test lint proto generate-logs clean

BINARY   := logagg
CMD_DIR  := ./cmd/server
CLI_DIR  := ./cmd/logcli

## build: compile server and CLI binaries
build:
	go build -o bin/$(BINARY)  $(CMD_DIR)
	go build -o bin/logcli     $(CLI_DIR)

## run: build and start the server (uses configs/config.yaml)
run: build
	./bin/$(BINARY)

## test: run all unit tests
test:
	go test ./... -v -race -timeout 60s

## lint: run golangci-lint
lint:
	golangci-lint run ./...

## proto: regenerate protobuf Go code
proto:
	bash scripts/proto_gen.sh

## generate-logs: stream dummy logs at the local server
generate-logs:
	LOGAGG_SERVER=http://localhost:8080 bash scripts/generate_logs.sh

## docker-up: start all services via Docker Compose
docker-up:
	docker compose up --build

## docker-down: stop and remove containers
docker-down:
	docker compose down

## clean: remove compiled binaries and data
clean:
	rm -rf bin/ data/
