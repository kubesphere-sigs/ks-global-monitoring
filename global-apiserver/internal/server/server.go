// Package server wires the HTTP router and handlers.
package server

import (
	"net/http"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/config"
	"github.com/Gentleelephant/global-support/global-apiserver/internal/handlers"
	"github.com/Gentleelephant/global-support/global-apiserver/internal/prometheus"
)

// Server holds the router and dependencies.
type Server struct {
	cfg      *config.Config
	handlers *handlers.Handlers
	mux      *http.ServeMux
	client   prometheus.Client
}

// New creates a Server with routes registered.
func New(cfg *config.Config, client prometheus.Client) (*Server, error) {
	s := &Server{
		cfg:      cfg,
		handlers: handlers.New(cfg, client),
		client:   client,
		mux:      http.NewServeMux(),
	}
	s.registerRoutes()
	return s, nil
}

// Handler returns the root HTTP handler.
func (s *Server) Handler() http.Handler {
	return s.mux
}
