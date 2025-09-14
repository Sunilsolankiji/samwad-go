# Sandes

Sandes is a starter Go project for a chat application. This initial setup provides a minimal HTTP server with a health check endpoint and a clean project layout to build upon.

## Project Layout

- `cmd/sandes/` — main application entry point
- `internal/server/` — HTTP server and routes

## Requirements

- Go 1.21+

## Run

- Default port 8080:

  go run ./cmd/sandes

- Custom address/port:

  SANDES_ADDR=127.0.0.1:9090 go run ./cmd/sandes

On Windows PowerShell:

  $env:SANDES_ADDR = "127.0.0.1:9090"; go run ./cmd/sandes

Then open http://localhost:8080/ or http://localhost:9090/ if you changed the port.

Health endpoint: GET /health returns {"status":"ok"}

## Build

- Build binary:

  go build -o bin/sandes ./cmd/sandes

## Test

  go test ./...

## Next Steps

- Add WebSocket-based chat rooms
- Persist messages and user sessions
- Authentication and authorization
- Containerization and CI/CD
