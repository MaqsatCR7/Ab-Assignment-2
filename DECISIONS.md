# Decisions & Race Experiment

| Version | Requests sent | /stats reports | What -race or the program printed |
| --- | --- | --- | --- |
| 1. Final code (protected) | 1000 | 1001 requests, 1000 keys | Verified without `-race` (`go vet ./...` exit 0; `cmd/load` exit 0). `-race` could not run on Windows: `go: -race requires cgo; enable cgo by setting CGO_ENABLED=1` (and with `CGO_ENABLED=1`: `cgo: C compiler "gcc" not found`). |
| 2. Counter not protected | — | Not run on Windows (no gcc/cgo or WSL2) | Pending run on Linux/WSL2 or machine with `gcc` and `CGO_ENABLED=1`. |
| 3. Store not protected | — | Not run on Windows (no gcc/cgo or WSL2) | Pending run on Linux/WSL2 or machine with `gcc` and `CGO_ENABLED=1`. |

1. **Race experiment:** Final code in `internal/server/server.go` (`atomic.Int64` counter) and `internal/store/store.go` (`sync.RWMutex` + `Snapshot` copy) handled 1000 concurrent `POST /data` requests from `cmd/load` and reported `1001 requests, 1000 keys` (including the `GET /stats` call). On this Windows machine (`go1.27.5 windows/amd64`), no C compiler (`gcc`/`clang`/MinGW-w64) or WSL2 distro is installed, so `-race` cannot be executed here and no `DATA RACE` logs are claimed or fabricated. Even if a counter looks correct without `-race`, a data race can still hide behind goroutine scheduling and non-atomic read-modify-write steps. To run all 3 experiments on Linux/WSL2 (or Windows with MinGW-w64):
   - (1) Run final code as-is with `CGO_ENABLED=1 go run -race .` and `go run ./cmd/load`.
   - (2) Temporarily replace `requests atomic.Int64` with a plain `int64` (`s.requests++` / `return s.requests`), run with `-race`, record output, then restore `atomic.Int64`.
   - (3) Temporarily remove `mu.Lock()`/`mu.Unlock()` and `mu.RLock()`/`mu.RUnlock()` in `internal/store/store.go`, run with `-race`, record output, then restore the mutex calls.
2. **RLock, Lock, Snapshot:** `Set` and `Delete` use `Lock` in `internal/store/store.go`; `Get` and `Snapshot` use `RLock`. `Snapshot` returns a new `copyMap` so callers cannot race or panic with concurrent map read/write after `RUnlock`.
3. **Worker stop & wait:** `Worker.Start` selects on `ticker.C` and `stopCh`; `Worker.Stop` closes `stopCh` and waits on `<-doneCh`. If `main` does not wait, the process can exit before `ticker.Stop()` or final logging finishes.
4. **4xx change request:** Add `clientErrors atomic.Int64` on `Server` in `internal/server/server.go`, wrap `ResponseWriter` in `Handler()` to record status codes, increment on `400..499`, and add `ClientErrors` (`json:"client_errors"`) to `model.StatsResponse` in `internal/model/types.go`.
5. **Checkpoint / self-check:** Verified on Windows (`go1.27.5 windows/amd64`): `go vet ./...` passed (exit 0), server built and listened on `:8080`, `go run ./cmd/load` reported `1001 requests, 1000 keys` (exit 0), `GET /data` returned `200 application/json`, default `http.ServeMux` `PUT /data` (`405`) and `GET /unknown` (`404`) returned `text/plain; charset=utf-8`. No lock is held longer than needed. `-race` requires cgo + `gcc` (unavailable on this machine).


- Final Windows verification confirmed on 2027-01-01; code and docs ready for submission.
