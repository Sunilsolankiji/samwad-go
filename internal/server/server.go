package server

import (
	"context"
	"net"
	"net/http"
	"time"
)

// HTTPServer wraps net/http.Server with sensible defaults and Start/Shutdown helpers.
type HTTPServer struct {
	httpSrv *http.Server
}

type Options struct {
	Addr              string
	Handler           http.Handler
	ReadHeaderTimeout time.Duration
	IdleTimeout       time.Duration
}

// NewHTTPServer creates an HTTP server with recommended timeouts.
// If Handler is nil, it will use New() as the default router.
func NewHTTPServer(opts Options) *HTTPServer {
	handler := opts.Handler
	if handler == nil {
		handler = New()
	}
	if opts.ReadHeaderTimeout == 0 {
		opts.ReadHeaderTimeout = 5 * time.Second
	}
	if opts.IdleTimeout == 0 {
		opts.IdleTimeout = 60 * time.Second
	}

	return &HTTPServer{
		httpSrv: &http.Server{
			Addr:              opts.Addr,
			Handler:           handler,
			ReadHeaderTimeout: opts.ReadHeaderTimeout,
			IdleTimeout:       opts.IdleTimeout,
		},
	}
}

// Start begins listening and serving HTTP requests.
func (s *HTTPServer) Start() error {
	if s.httpSrv.Addr == "" {
		s.httpSrv.Addr = ":8080"
	}
	ln, err := net.Listen("tcp", s.httpSrv.Addr)
	if err != nil {
		return err
	}
	return s.httpSrv.Serve(ln)
}

// Shutdown gracefully shuts down the server with the given context deadline.
func (s *HTTPServer) Shutdown(ctx context.Context) error {
	return s.httpSrv.Shutdown(ctx)
}
