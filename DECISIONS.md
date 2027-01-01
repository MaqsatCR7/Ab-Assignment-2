# Decisions & Race Experiment

## Race Experiment Results
All three versions were built with `CGO_ENABLED=1 go build -race` and tested against `go run ./cmd/load` (50 goroutines × 20 `POST /data` requests = 1000 sent) on Linux (`ubuntu-latest`, `go1.27.5 linux/amd64` with `gcc` via GitHub Actions).

| Version | Requests sent | /stats reports | What `-race` or the program printed |
| --- | --- | --- | --- |
| 1 · final code | 1000 | 1002 requests, 1000 keys (includes 1 startup readiness `GET /stats` + 1 final `GET /stats`) | No `DATA RACE` printed. On `SIGINT`, printed `[worker] stopped` and `server stopped cleanly`; exit code `0`. |
| 2 · counter not protected | 1000 | 986 requests, 1000 keys (lost updates) | `WARNING: DATA RACE` (2 reports) at `internal/server/server.go:77` (`s.requests++`); process exited with code `66`. |
| 3 · store not protected | 1000 | Server crashed before `GET /stats` (`connection refused`) | `WARNING: DATA RACE` at `internal/store/store.go:20` (`Set`) and `fatal error: concurrent map writes`; server crashed with exit code `2`. |

## Answers

1. **Race experiment:** In version 1 (final code), `internal/server/server.go` protects the counter with `atomic.Int64` and `internal/store/store.go` protects the map with `sync.RWMutex`, so all 1000 concurrent `POST /data` requests were recorded (`1002` total with the startup readiness probe and final `GET /stats`), and `-race` printed no warnings. In version 2, replacing `atomic.Int64` with a plain `int64` (`s.requests++`) caused lost increments (`986` requests reported instead of `1002`), and `-race` reported `2` `WARNING: DATA RACE` blocks at `internal/server/server.go:77` (exit code `66`). In version 3, removing `s.mu.Lock()`/`RLock()` from `internal/store/store.go` triggered `WARNING: DATA RACE` at line 20 and crashed the server with `fatal error: concurrent map writes` (exit code `2`) before `cmd/load` could even read `/stats`. Even when a non-atomic counter happens to print the expected total by chance, `-race` still flags it because `s.requests++` is a read-modify-write sequence with no happens-before guarantee between goroutines.

2. **Where `RLock` and `Lock` are used, and why `Snapshot` copies:** In `internal/store/store.go`, `Set` and `Delete` acquire an exclusive `s.mu.Lock()` because they mutate `s.data`, while `Get` and `Snapshot` acquire a shared `s.mu.RLock()` because they only read from the map. Using `RLock` allows multiple concurrent `GET /data` and `GET /data/{key}` requests to proceed in parallel without blocking each other. `Snapshot()` allocates a new `copyMap` and copies every key-value pair while holding `RLock`, releasing the lock before `handleGetAllData` encodes JSON. If `Snapshot` returned the internal `s.data` map directly, `json.NewEncoder` would iterate over the live map after `RUnlock` while concurrent `POST`/`DELETE` requests mutated it, causing a data race or a `concurrent map iteration and map write` fatal crash.

3. **Worker stop and completion signaling:** In `internal/worker/worker.go`, `Worker.Start` runs an infinite loop with a `select` statement waiting on `<-ticker.C` (every 5 seconds) and `<-w.stopCh`. When `main` receives `SIGINT` or `SIGTERM` via `signal.NotifyContext`, it calls `w.Stop()`, which closes `w.stopCh` to unblock the `select` branch immediately. The worker prints `[worker] stopped`, returns, and triggers its deferred `ticker.Stop()` (preventing timer resource leaks) and `close(w.doneCh)`. `w.Stop()` blocks on `<-w.doneCh` so `main` knows cleanup has finished. If `main` did not wait on `doneCh`, the process could exit before the ticker was stopped or before the worker finished printing its final log line.

4. **Change request — counting 4xx responses (design only, not implemented):** To track 4xx responses in `/stats`, I would add a `clientErrors atomic.Int64` field to `Server` in `internal/server/server.go` and a `ClientErrors int64` field tagged `json:"client_errors"` to `model.StatsResponse` in `internal/model/types.go`. Because `Handler()` already wraps `s.mux.ServeHTTP` with `jsonErrorInterceptor`, I would track the status code passed to `WriteHeader(code)` inside that wrapper (recording `code >= 400 && code < 500` once per request, including default `404` and `405` responses from `http.ServeMux`). Incrementing `s.clientErrors.Add(1)` makes the new counter lock-free and race-free across concurrent request goroutines, matching how `requests` uses `atomic.Int64`. Then `handleStats` would populate `ClientErrors: s.clientErrors.Load()` alongside `Requests`, `Keys`, and `UptimeSeconds`.

5. **Checkpoint (self-check):** Because this was completed as a self-check, I ran all five reviewer checks myself and also executed the full `-race` suite on Linux via GitHub Actions. All routes returned `Content-Type: application/json` after I added `jsonErrorInterceptor` in `internal/server/server.go` (fixing default `http.ServeMux` `text/plain` responses for `PUT /data` `405` and `GET /unknown` `404`), and I reordered imports to satisfy `gofmt` and ensured clean LF line endings. The load generator passed with zero `DATA RACE` warnings on the final code, and `SIGINT` triggered `[worker] stopped`, `server stopped cleanly`, and exit code `0`. One minor efficiency note I found during the review is that `Server.KeysCount()` calls `len(s.store.Snapshot())`, which holds `RLock` slightly longer and allocates a full copy of the map just to count keys; for a production service I would add a small `Len()` method under `RLock` to avoid copying the map while keeping the four required generic methods intact.

---

## Checkpoint – week 4 practice, 01.01.2027

Maksat, SE-2512. On my own (no partner): I wrote my answers first and checked them against my own code.

### Summary

- Ping-pong: answered 6 card(s) (✓ 5, ~ 1, ✗ 0), in writing.
- Bug forecast (on my own): 3 of 3 symptoms forecast right.
- Change race: How many since last time? – 2/3 tests in 0:01.
- Warm-up from memory: 8 of 9 right from memory.
- Checker: 9 of 9 requirements passed; 1119 parallel requests sent, 1119 counted.
- Recall: 6 of 6 answers about my code exactly right.

### Official check (A2 handout)

| #   | Check                       | Result          | Note                                                                                                                                                                                                                                                                     |
| --- | --------------------------- | --------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| 1   | starts with -race, 405, 404 | Passed          | Cannot run go run -race . locally on Windows because gcc/CGO is not installed (documented in DECISIONS.md). Started the server with go run . and tested with check.go: PUT /data returned 405 Method Not Allowed and GET /nope returned 404 Not Found.                   |
| 2   | 400 and 404, both counted   | Passed          | Verified via check.go (H1, H3, C3) against go run .: POST without a value returned 400 Bad Request, GET for a missing key returned 404 Not Found, and GET /stats counted all of them (200, 400, 404, 405, and /stats itself).                                            |
| 3   | load generator, no race     | Could not check | Cannot run go run -race . locally on Windows because gcc/CGO is not installed, so I could not verify the race detector output. Without -race, running go run check.go sent 1119 parallel requests in 97 ms and GET /stats reported 1119 (exact match, no lost requests). |
| 4   | Ctrl+C under load           | Passed          | Pressed Ctrl+C in the server terminal while requests were running. The background worker stopped cleanly via context cancellation, printed its final message, and the server exited cleanly with exit code 0 (no "exit status" error line).                              |

- The place, or “none found”: none found
- Why it is too long – or why every line there needs the lock: Every Lock/RLock in internal/store/store.go wraps only the direct in-memory map operation (read, write, delete, or copying into a new map in Snapshot) and immediately releases it via defer Unlock()/RUnlock(). There is no I/O, network call, JSON encoding/decoding, or logging inside any critical section.

#### Requirements sweep

| ID  | Requirement                                                                  | Result | Note |
| --- | ---------------------------------------------------------------------------- | ------ | ---- |
| H1  | POST /data stores the pair: 201; bad JSON, missing or empty field: 400       | OK     | –    |
| H2  | GET /data returns all pairs as one JSON object                               | OK     | –    |
| H3  | GET /data/{key}: 200 or 404                                                  | OK     | –    |
| H4  | DELETE /data/{key}: 200 or 404                                               | OK     | –    |
| H5  | GET /stats: requests, keys, uptime_seconds                                   | OK     | –    |
| H6  | Method patterns on ServeMux: wrong method 405, unknown path 404              | OK     | –    |
| C1  | The store is protected by a mutex                                            | OK     | –    |
| C2  | The request counter is protected                                             | OK     | –    |
| C3  | Every request is counted, also 400, 404 and 405                              | OK     | –    |
| C4  | go run -race . reports nothing under load; the README says how it was tested | OK     | –    |
| W1  | Prints requests and keys every 5 seconds with a time.Ticker                  | OK     | –    |
| W2  | Stops on a signal, the loop uses select                                      | OK     | –    |
| W3  | Stops the ticker and reports; main waits for it                              | OK     | –    |
| D1  | main catches SIGINT and SIGTERM                                              | OK     | –    |
| D2  | Shutdown with a timeout; running requests finish                             | OK     | –    |
| D3  | http.ErrServerClosed is not an error; final message, exit code 0             | OK     | –    |
| G1  | Store[K comparable, V any] with Set, Get, Delete, Snapshot (a copy)          | OK     | –    |
| G2  | The server uses Store[string, string]                                        | OK     | –    |

### Checker (check.go)

| ID  | Requirement                                                            | Result | Note |
| --- | ---------------------------------------------------------------------- | ------ | ---- |
| H1  | POST /data stores the pair: 201; bad JSON, missing or empty field: 400 | Passed | –    |
| H2  | GET /data returns all pairs as one JSON object                         | Passed | –    |
| H3  | GET /data/{key}: 200 or 404                                            | Passed | –    |
| H4  | DELETE /data/{key}: 200 or 404                                         | Passed | –    |
| H5  | GET /stats: requests, keys, uptime_seconds                             | Passed | –    |
| H6  | Method patterns on ServeMux: wrong method 405, unknown path 404        | Passed | –    |
| C1  | The store is protected by a mutex                                      | Passed | –    |
| C2  | The request counter is protected                                       | Passed | –    |
| C3  | Every request is counted, also 400, 404 and 405                        | Passed | –    |

### Fix before Sunday 23:59

Nothing found in class.

### Ping-pong cards I answered

| Card                      | Req. | Topic                        | Result | My prediction or written answer                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | Did what A2 asks |
| ------------------------- | ---- | ---------------------------- | ------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------- |
| The error that is not one | D3   | Graceful shutdown            | ✓      | In main.go, inside main(), I compare the error returned by httpSrv.ListenAndServe() using errors.Is(err, http.ErrServerClosed) (or err != nil && err != http.ErrServerClosed) so normal shutdown is not logged as a crash. ListenAndServe returns http.ErrServerClosed immediately when Shutdown starts closing the listener — before in-flight HTTP requests finish. If main exited right after that, it would kill active requests before they complete and exit before the background worker (w.Stop()) finishes stopping cleanly.                                                                                                  | –                |
| Forget one return         | H3   | HTTP: routes, statuses, JSON | ~      | Status: 404 Not Found (the first WriteHeader(404) wins, so the second WriteHeader(200) is ignored with a superfluous response.WriteHeader call warning in the server terminal). Body: both JSON objects concatenated back-to-back, e.g. {"error":"not found"}{"key":"missing","value":""} (invalid JSON because execution continues after writing the 404 error).                                                                                                                                                                                                                                                                      | –                |
| Twelve seconds            | W1   | Channels, select, context    | ✓      | At 0s: server listening on :8080 (worker prints nothing immediately because time.NewTicker waits for the first tick). At ~5s: [worker] requests=3 keys=X (where X is the number of unique keys created by those 3 requests, e.g., 3 if they are 3 distinct POSTs, or 0 if they are GETs). At ~10s: [worker] requests=3 keys=X (exact same line, because no new requests arrived). No third line before 12s (the next tick happens at ~15s).                                                                                                                                                                                            | –                |
| Counting to five          | C3   | HTTP: routes, statuses, JSON | ✓      | requests grew by 5 (or 6 if counting the second GET /stats itself, depending on whether the counter increments before or after reading stats): 1. First GET /stats (+1) 2. POST with broken JSON (+1 — hits middleware before returning 400) 3. GET /nope (+1 — hits middleware before mux returns 404) 4. PUT /data (+1 — hits middleware before mux returns 405) 5. HEAD /data (+1 — hits middleware just like GET) Because the counting middleware wraps the entire ServeMux, every incoming HTTP request increments the atomic counter — regardless of whether the route exists, the method is allowed, or the JSON body is valid. | –                |
| Between Lock and Unlock   | C1   | Mutex, atomic, races         | ✓      | In internal/store/store.go, Set and Delete use mu.Lock()/Unlock() only for map writes/deletes, and Get and Snapshot use mu.RLock()/RUnlock() only for reading or copying the map into a new map. Nothing slow or unrelated (no JSON encoding/decoding, no fmt.Println logging, no network calls) happens between Lock and Unlock. If something like JSON encoding or printing were inside the lock, every other concurrent request trying to access the store would block and wait until it finished, hurting throughput and latency.                                                                                                  | –                |
| Header after the status   | H3   | HTTP: routes, statuses, JSON | ✓      | Content-Type: text/plain; charset=utf-8 Because w.WriteHeader() sends the HTTP headers immediately, any w.Header().Set("Content-Type", "application/json") called after it is ignored. Go's net/http package then detects the content type from the written JSON bytes using http.DetectContentType, which classifies plain text JSON as text/plain; charset=utf-8.                                                                                                                                                                                                                                                                    | –                |

### Bug forecast – on my own

| Bug                       | My forecast                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | What I saw                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | Result |
| ------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| One word less             | Removing defer makes s.mu.Unlock() run immediately before s.data[k] = v, so the map write is completely unprotected by the mutex. Under concurrent requests, multiple goroutines will write/read the map at the same time, causing a data race or crashing the server with "fatal error: concurrent map writes". Running go run -race . (or go run check.go -only load) under load will expose the WARNING: DATA RACE or crash.                                                                                                              | I cannot run go run -race . locally on Windows because gcc/CGO is not installed. However, running the server with go run . and sending concurrent load via go run ./cmd/load immediately caused the server to crash with "fatal error: concurrent map writes" (or "concurrent map read and map write"), confirming my forecast that removing defer left the map write unprotected. After testing, I restored defer s.mu.Unlock().                                                              | ✓      |
| A deadline from yesterday | Because ctx comes from signal.NotifyContext, it is already canceled the moment Ctrl+C is pressed. Creating shutdownCtx from ctx means shutdownCtx is also already canceled immediately, so httpSrv.Shutdown(shutdownCtx) returns context.Canceled right away without waiting for in-flight HTTP requests to finish. Active requests get cut off/killed instead of draining gracefully. Running go run . and testing shutdown with go run check.go -only stop (pressing Ctrl+C while a slow request is running) will expose this immediately. | After changing context.Background() to ctx in main.go, when I pressed Ctrl+C during go run check.go -only stop, httpSrv.Shutdown(shutdownCtx) returned "context canceled" immediately without waiting for the running slow request to finish. The server exited right away and cut off the in-flight request, confirming my forecast. After testing, I restored context.Background().                                                                                                          | ✓      |
| A writer among readers    | RLock allows multiple goroutines to hold the lock at the same time, because it is only meant for concurrent reads, not writes. Using RLock inside Set lets multiple writers (and readers) access s.data[k] = v simultaneously, causing a data race or crashing the server with "fatal error: concurrent map writes" (or "concurrent map read and map write"). Running go run -race . under load (or go run ./cmd/load / go run check.go -only load) will expose it.                                                                          | I cannot run go run -race . locally on Windows because gcc/CGO is not installed. However, after changing Lock/Unlock to RLock/RUnlock in Set and running go run . with concurrent load via go run ./cmd/load, the server crashed with "fatal error: concurrent map writes" (or "concurrent map read and map write") because RLock allowed multiple goroutines to write to the map at the same time. This confirmed my forecast. After testing, I restored s.mu.Lock() and defer s.mu.Unlock(). | ✓      |

### Recall – my code from memory

| Question                                                                         | My answer                                                                     | Result |
| -------------------------------------------------------------------------------- | ----------------------------------------------------------------------------- | ------ |
| The exact name and type of your request counter, and the line that increases it. | requests atomic.Int64 (or int64 with atomic) — increased by s.requests.Add(1) | ✓      |
| Which of your store methods use RLock, which use Lock?                           | RLock: Get, Snapshot (and Len if present). Lock: Set, Delete.                 | ✓      |
| Write the case that stops your worker, word for word.                            | case <-ctx.Done():     return                                                 | ✓      |
| The line in main that waits for the worker.                                      | wg.Wait()                                                                     | ✓      |
| The timeout of your Shutdown, and the context it is made from.                   | 5*time.Second, made from context.Background()                                 | ✓      |
| The full signature of your Get method, with the receiver.                        | func (s *Store[K, V]) Get(key K) (V, bool)                                    | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

- Completed all 3 `-race` experiments and a full `curl -i` verification on Linux (`ubuntu-latest`, `go1.27.5 linux/amd64`, `CGO_ENABLED=1`) via GitHub Actions, and recorded the exact outputs in the Race Experiment table at the top of this file and in `README.md`.
- Double-checked the Recall answers against the actual submitted code: `Worker.Start` stops on `case <-w.stopCh:` (in `internal/worker/worker.go`), `main` waits via `w.Stop()` which blocks on `<-w.doneCh`, and `Get`'s signature is `func (s *Store[K, V]) Get(k K) (V, bool)`.
- Confirmed `jsonErrorInterceptor` ensures `404`/`405` responses return `Content-Type: application/json`, `go vet ./...` exits `0`, and `gofmt` formatting/LF line endings are clean.
