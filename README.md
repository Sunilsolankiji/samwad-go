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

- Run all unit tests:

  go test ./...

- Using Makefile:

  make test

Notes:
- On Windows, the Makefile test target avoids the race detector to keep CGO optional. CI runs with -race.
- If you want to run with the race detector locally, ensure CGO is enabled and a C toolchain is installed, then run:

  go test ./... -race

### Test the HTTP endpoints manually

Start the server:

  go run ./cmd/sandes

Then in another terminal:

- Health check (should return {"status":"ok"}):

  curl http://localhost:8080/health

- Root page:

  curl http://localhost:8080/

PowerShell equivalents:

  iwr http://localhost:8080/health
  iwr http://localhost:8080/

## Next Steps

- Add WebSocket-based chat rooms
- Persist messages and user sessions
- Authentication and authorization
- Containerization and CI/CD


## Windows usage without GNU Make

If you see the error "make is not recognized" on Windows, you don't need to install Make. This repo includes a simple make.cmd wrapper so you can still type the same commands from the project root:

  make run
  make test
  make build

Targets supported: all, tidy, fmt, lint, test, build, run.

Notes:
- The fmt and lint targets will be skipped if gofumpt and golangci-lint are not installed locally. You can install them with:

    go install mvdan.cc/gofumpt@latest
    go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

- The test target runs without the race detector for better Windows compatibility. CI runs with -race.
