# AI Usage

- **Tool:** Gemini / Antigravity
- **Used for:** Requirements review, Go concurrency walkthrough, PowerShell/`PATH` and Windows cgo (`-race`) troubleshooting, code/doc consistency audit, and documentation drafts.
- **Verified with:** `go vet ./...`, building and running the server on `:8080`, `go run ./cmd/load` (`1000` sent, `1001 requests, 1000 keys`), and endpoint `Content-Type` checks (`GET /data`, `PUT /data`, `GET /unknown`).
- **Not verified on this machine:** `go run -race .` (and the 3 race experiments) because no C compiler (`gcc`/`clang`/MinGW-w64) or WSL2 distribution is installed on Windows.
