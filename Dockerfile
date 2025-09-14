# syntax=docker/dockerfile:1.7
# Build stage
FROM golang:1.21 as build
WORKDIR /src
# Cache dependencies first
COPY go.mod go.sum* ./
RUN go mod download || true
# Copy the rest of the source
COPY . .
# Build static binary
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/sandes ./cmd/sandes

# Runtime stage
FROM gcr.io/distroless/static:nonroot
WORKDIR /app
COPY --from=build /out/sandes /app/sandes
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/app/sandes"]
