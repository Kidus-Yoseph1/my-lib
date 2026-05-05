# my-lib

A very small Go personal library API.

## Structure

- `cmd/`
  - application entry points
- `internal/handlers`
  - HTTP request handlers and controller logic
- `internal/services`
  - business logic and service layer
- `internal/tests`
  - simple handler test

## Quick start

1. Build:
   ```bash
   go build ./cmd/...
   ```
2. Run the API server from the main command package:
   ```bash
   go run ./cmd/api
   ```
3. Run tests:
   ```bash
   go test ./internal/tests/...
   ```

