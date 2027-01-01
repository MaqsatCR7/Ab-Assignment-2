# AI Usage

- **Tool:** Gemini / Antigravity
- **Used for:** Requirements audit against the Assignment 2 PDF, fixing `jsonErrorInterceptor` so default `http.ServeMux` `404`/`405` responses return JSON, fixing `gofmt` import order and line endings, running the 3 `-race` experiments and `curl` verification suite on Linux via GitHub Actions, and refining `README.md` and `DECISIONS.md` to match the verified outputs.
- **Verified with:**
  - `go vet ./...` (exit `0`)
  - `gofmt -l .` (clean after LF normalization)
  - Full `curl -i` session against the `-race` server (all responses `Content-Type: application/json`, including `400`, `404`, and `405`)
  - Graceful shutdown check on `SIGINT` (`[worker] stopped`, `server stopped cleanly`, exit code `0`)
  - All 3 `-race` experiments (`CGO_ENABLED=1 go build -race`) with `go run ./cmd/load` (50 goroutines × 20 `POST /data`) on Linux (`ubuntu-latest`, `go1.27.5 linux/amd64`)
