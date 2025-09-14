// Package server provides the HTTP router/handlers and a thin wrapper around
// net/http.Server with sensible defaults and lifecycle helpers.
//
// File layout:
//   - httpServer.go: HTTP routes, handlers, and middleware (e.g., logging).
//   - server.go:    HTTPServer type that embeds configuration defaults and
//     exposes Start and Shutdown methods.
//
// Both files are intentionally separate to keep concerns clear:
// the router/handlers are decoupled from the server process startup/shutdown.
package server
