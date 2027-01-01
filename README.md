# Assignment 2 — Concurrent Web Server

An in-memory key-value HTTP API written using only the Go standard library (Go 1.22+ patterns, generics, mutexes, atomics, channels, `select`, and graceful shutdown).

- **Project layout:** `go.mod`, `main.go`, `cmd/load/main.go`, `internal/model/types.go`, `internal/store/store.go`, `internal/server/server.go`, `internal/worker/worker.go`, `README.md`, `DECISIONS.md`, `AI_USAGE.md`, `.git/`.
- **Store (`internal/store/store.go`):** `Store[K comparable, V any]` protected by `sync.RWMutex` (`Set`, `Get`, `Delete`, `Snapshot` returning a copy).
- **HTTP API (`internal/server/server.go`):** `http.ServeMux` method/wildcard routes (`POST /data`, `GET /data`, `GET /data/{key}`, `DELETE /data/{key}`, `GET /stats`). Defined handlers use `writeJSON` and return `Content-Type: application/json`; default `http.ServeMux` `404`/`405` responses return `text/plain; charset=utf-8`.
- **Counter:** `atomic.Int64` incremented in a wrapping middleware for every request, including `400`, `404`, and `405`.
- **Worker (`internal/worker/worker.go`):** Logs `requests` and `keys` every 5 seconds via `time.Ticker`, stops on stop signal via `select`, stops ticker, and signals completion.
- **Shutdown (`main.go`):** Handles `SIGINT`/`SIGTERM`, stops worker and waits, then calls `http.Server.Shutdown` with a 5s timeout; ignores `http.ErrServerClosed`.
- **Load generator (`cmd/load/main.go`):** 50 goroutines × 20 `POST /data` (1000 total), then queries `GET /stats`.

## Run & Test
```sh
cd assignment2
go vet ./...
go run .          # Windows without gcc/cgo; use go run -race . where cgo/gcc is available
go run ./cmd/load # in a second terminal
```

### Race Detector Limitation (Windows)
This Windows environment has `go1.27.5 windows/amd64` with `CGO_ENABLED=0`, no `gcc`/`clang`/MinGW-w64 compiler in `PATH`, and no WSL2 distribution installed:
- `go run -race .` fails with: `go: -race requires cgo; enable cgo by setting CGO_ENABLED=1`
- `CGO_ENABLED=1 go run -race .` fails with: `cgo: C compiler "gcc" not found: exec: "gcc": executable file not found in %PATH%`

To run the race detector on Linux/WSL2 (or Windows with MinGW-w64 `gcc` installed):
```sh
CGO_ENABLED=1 go run -race .
# In a second terminal:
go run ./cmd/load
```

## Sample curl Session
```sh
curl -i -X POST http://localhost:8080/data -d '{"key":"k1","value":"v1"}'
curl -i -X POST http://localhost:8080/data -d '{"key":"k2"}'
curl -i http://localhost:8080/data
curl -i http://localhost:8080/data/k1
curl -i http://localhost:8080/data/k9
curl -i -X DELETE http://localhost:8080/data/k1
curl -i -X DELETE http://localhost:8080/data/k9
curl -i http://localhost:8080/stats
curl -i -X PUT http://localhost:8080/data
curl -i http://localhost:8080/unknown
```


## Final Verification
Verified on 2027-01-01: go vet and load test passed.
