APP := sandes

.PHONY: all tidy fmt lint test build run

all: tidy fmt lint test build

tidy:
	go mod tidy

fmt:
	gofumpt -w .
	go fmt ./...

lint:
	golangci-lint run

test:
	go test ./... -count=1

build:
	go build -ldflags "-s -w" -o bin/$(APP) ./cmd/$(APP)

run:
	go run ./cmd/$(APP)
