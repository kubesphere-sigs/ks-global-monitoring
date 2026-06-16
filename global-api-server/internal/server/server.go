// Package server provides the HTTP server and routing for global-api-server.
package server

import (
	"net/http"

	"github.com/Gentleelephant/global-support/global-api-server/internal/config"
	"github.com/Gentleelephant/global-support/global-api-server/internal/prometheus"
)

// Server is the global-api-server HTTP server.
type Server struct {
	cfg    *config.Config
	client prometheus.Client
}

// New creates a new Server from configuration and Prometheus client.
func New(cfg *config.Config, client prometheus.Client) (*Server, error) {
	return &Server{
		cfg:    cfg,
		client: client,
	}, nil
}

// Handler returns the HTTP handler with the current skeleton routes.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	return mux
}
