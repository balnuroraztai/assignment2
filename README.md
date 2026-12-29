# Assignment 2 — Concurrent Key-Value HTTP Server

## Project Overview

This project implements a concurrent in-memory key-value HTTP server in Go. It demonstrates generics, goroutines, synchronization, atomic operations, channels, context cancellation, and graceful shutdown.

## Project Structure

- `main.go` — server initialization and graceful shutdown.
- `internal/store/store.go` — thread-safe generic key-value storage.
- `internal/model/model.go` — JSON request and response models.
- `internal/server/server.go` — HTTP handlers, routing, and request counting.
- `internal/worker/worker.go` — background statistics worker.
- `cmd/load/main.go` — concurrent load generator.

## Running the Server

```bash
go run .
```

The server runs on `http://localhost:8080`.

## API Endpoints

| Method | Endpoint | Description |
|---|---|---|
| POST | /data | Create or update a key-value pair |
| GET | /data | Retrieve all stored data |
| GET | /data/{key} | Retrieve a specific value |
| DELETE | /data/{key} | Delete a key-value pair |
| GET | /stats | Retrieve server statistics |

## API Examples

Create a key-value pair:

```bash
curl -i -X POST localhost:8080/data \
-H "Content-Type: application/json" \
-d '{"key":"k1","value":"v1"}'
```

Retrieve all data:

```bash
curl -i localhost:8080/data
```

Retrieve a specific value:

```bash
curl -i localhost:8080/data/k1
```

Delete a key:

```bash
curl -i -X DELETE localhost:8080/data/k1
```

Retrieve statistics:

```bash
curl -i localhost:8080/stats
```

## Concurrency and Synchronization

The generic store uses `sync.RWMutex` to protect shared data. The request counter uses `atomic.Int64` to prevent lost updates and data races.

A background goroutine reports server statistics every five seconds.

## Load Testing

Start the server with the race detector:

```bash
go build -race -o app .
./app
```

In a separate terminal, run:

```bash
go run ./cmd/load
```

Observed results on a freshly started server:

- Requests sent: 1000
- Successful requests: 1000
- Server reports: 1001
- Stored keys: 1000

The additional request comes from the GET /stats endpoint.

## Race Condition Experiments

Two experiments were performed:

1. Replacing the atomic request counter with a regular integer caused a data race and incorrect request counting.
2. Removing mutex protection from the store caused concurrent map access errors.

After restoring synchronization, all 1000 load requests completed successfully, with no race warnings observed during the final run.

## Graceful Shutdown

Press Ctrl+C to stop the server. The application cancels the background worker, shuts down the HTTP server, and waits for the worker to finish.

The shutdown timeout is five seconds.

## Verification

```bash
go vet ./...
go test -race ./...
go build ./...
```

All packages compiled successfully. Manual API testing and concurrent load testing were performed. No automated test files are currently included.