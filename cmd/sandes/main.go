package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"sandes/internal/config"
	appLog "sandes/internal/log"
	"sandes/internal/server"
	"syscall"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize structured logger and set as default
	logger := appLog.New(cfg.LogLevel)
	slog.SetDefault(logger)

	// Build HTTP server
	httpSrv := server.NewHTTPServer(server.Options{
		Addr: cfg.HTTPAddr,
	})

	// Graceful shutdown setup
	idleConnsClosed := make(chan struct{})
	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, os.Interrupt, syscall.SIGTERM)
		<-c
		slog.Info("shutting down server...")

		ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		if err := httpSrv.Shutdown(ctx); err != nil {
			slog.Error("server shutdown error", "error", err)
		}
		close(idleConnsClosed)
	}()

	slog.Info("server starting", "addr", cfg.HTTPAddr)
	if err := httpSrv.Start(); err != nil {
		// http.ErrServerClosed would be returned after Shutdown; treat other errors as fatal
		slog.Error("server start error", "error", err)
	}
	<-idleConnsClosed
	slog.Info("server stopped")
}
