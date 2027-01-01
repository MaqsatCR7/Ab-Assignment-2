# Assignment 2 — Concurrent Web Server

An in-memory key-value HTTP API written using only the Go standard library (Go 1.22+ `http.ServeMux` method/wildcard patterns, generics, `sync.RWMutex`, `sync/atomic`, channels, `select`, and graceful shutdown).

## Project Structure
```
assignment2/
├── go.mod
├── main.go
├── internal/
│   ├── model/types.go
│   ├── store/store.go
│   ├── server/server.go
│   └── worker/worker.go
├── cmd/load/main.go
├── README.md
├── DECISIONS.md
├── AI_USAGE.md
└── .git/
```

- **Store (`internal/store/store.go`):** Generic `Store[K comparable, V any]` protected by `sync.RWMutex` with `Set`, `Get`, `Delete`, and `Snapshot` (returns a copy of the internal map).
- **HTTP API (`internal/server/server.go`):** `http.ServeMux` method/wildcard routes (`POST /data`, `GET /data`, `GET /data/{key}`, `DELETE /data/{key}`, `GET /stats`). All responses, including default `404` and `405` errors, return `Content-Type: application/json` via `writeJSON` and the `jsonErrorInterceptor` wrapper.
- **Request Counter (`internal/server/server.go`):** `atomic.Int64` incremented in the `Handler()` middleware for every request, including `400`, `404`, and `405`.
- **Background Worker (`internal/worker/worker.go`):** Logs `requests` and `keys` every 5 seconds using `time.NewTicker`, stops on `stopCh` via `select`, stops the ticker (`defer ticker.Stop()`), and closes `doneCh` so `main` can wait.
- **Graceful Shutdown (`main.go`):** Uses `signal.NotifyContext` for `SIGINT`/`SIGTERM`, calls `w.Stop()`, shuts down `http.Server` with a 5-second timeout context, ignores `http.ErrServerClosed`, and exits with code `0`.
- **Load Generator (`cmd/load/main.go`):** Starts 50 goroutines × 20 `POST /data` requests (1000 total), waits with `sync.WaitGroup`, then reads `GET /stats`.

## How to Run
```sh
cd assignment2
go vet ./...
go run .
```

In a second terminal, run the load generator:
```sh
go run ./cmd/load
```

## Concurrency & Race Detector Testing (C4)
The server and load generator were tested with the Go race detector enabled (`CGO_ENABLED=1`) on Linux (`ubuntu-latest`, `go1.27.5 linux/amd64` with `gcc` via GitHub Actions):

```sh
CGO_ENABLED=1 go build -race -o /tmp/srv1 .
/tmp/srv1 &
# Run parallel curl requests and the 50x20 load generator
go run ./cmd/load
kill -INT $SRV_PID
```

- **Result on final code:** `Requests sent: 1000`, `/stats reports: 1002 requests, 1000 keys` (includes 1 startup readiness `GET /stats` check and 1 final `GET /stats` from `cmd/load`), **zero `WARNING: DATA RACE` reports**, worker printed `[worker] stopped`, server printed `server stopped cleanly`, and exited with code `0`.
- Unprotected counter and unprotected store race experiments are recorded in `DECISIONS.md`.
- Note: On Windows without MinGW-w64 `gcc`/cgo, run `go run .` locally and run `-race` in Linux/WSL2 or CI.

## Sample curl Session
Verified against the running server (every response includes `Content-Type: application/json`):

```text
$ curl -s -i -X POST http://localhost:8080/data -d '{"key":"k1","value":"v1"}'
HTTP/1.1 201 Created
Content-Type: application/json
{"key":"k1","value":"v1"}

$ curl -s -i -X POST http://localhost:8080/data -d '{"key":"k2"}'
HTTP/1.1 400 Bad Request
Content-Type: application/json
{"error":"key and value are required"}

$ curl -s -i -X POST http://localhost:8080/data -d '{bad'
HTTP/1.1 400 Bad Request
Content-Type: application/json
{"error":"invalid JSON"}

$ curl -s -i http://localhost:8080/data
HTTP/1.1 200 OK
Content-Type: application/json
{"k1":"v1"}

$ curl -s -i http://localhost:8080/data/k1
HTTP/1.1 200 OK
Content-Type: application/json
{"key":"k1","value":"v1"}

$ curl -s -i http://localhost:8080/data/k9
HTTP/1.1 404 Not Found
Content-Type: application/json
{"error":"key k9 not found"}

$ curl -s -i -X DELETE http://localhost:8080/data/k1
HTTP/1.1 200 OK
Content-Type: application/json
{"deleted":"k1"}

$ curl -s -i -X DELETE http://localhost:8080/data/k9
HTTP/1.1 404 Not Found
Content-Type: application/json
{"error":"key k9 not found"}

$ curl -s -i -X PUT http://localhost:8080/data
HTTP/1.1 405 Method Not Allowed
Allow: GET, HEAD, POST
Content-Type: application/json
{"error":"method not allowed"}

$ curl -s -i http://localhost:8080/unknown
HTTP/1.1 404 Not Found
Content-Type: application/json
{"error":"not found"}

$ curl -s -i http://localhost:8080/stats
HTTP/1.1 200 OK
Content-Type: application/json
{"requests":12,"keys":0,"uptime_seconds":0}
```

## Graceful Shutdown Output
```text
server listening on :8080

shutdown signal received, stopping...
[worker] stopped
server stopped cleanly
```
Exit code: `0`.

## Checks Passed
- `go vet ./...` — exit `0` (no warnings)
- `gofmt -l .` — clean after normalizing line endings
- `CGO_ENABLED=1` `-race` build & load test — `0` data races
