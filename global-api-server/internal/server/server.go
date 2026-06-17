// Package server wires the HTTP router and handlers.
package server

import (
	"net/http"

	"github.com/Gentleelephant/global-support/global-api-server/internal/auth"
	"github.com/Gentleelephant/global-support/global-api-server/internal/config"
	"github.com/Gentleelephant/global-support/global-api-server/internal/handlers"
	"github.com/Gentleelephant/global-support/global-api-server/internal/prometheus"
)

// Server holds the router and dependencies.
type Server struct {
	cfg      *config.Config
	handlers *handlers.Handlers
	mux      *http.ServeMux
	client   prometheus.Client
	auth     auth.Authenticator
}

// New creates a Server with routes registered.
func New(cfg *config.Config, client prometheus.Client, authenticator auth.Authenticator) (*Server, error) {
	s := &Server{
		cfg:      cfg,
		handlers: handlers.New(cfg, client),
		client:   client,
		mux:      http.NewServeMux(),
		auth:     authenticator,
	}
	s.registerRoutes()
	return s, nil
}

// withAuth wraps a handler with authentication and injects the resolved user
// into the request context. Health probes are not wrapped.
func (s *Server) withAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, err := s.auth.Authenticate(r)
		if err != nil {
			http.Error(w, "unauthorized: "+err.Error(), http.StatusUnauthorized)
			return
		}
		next(w, r.WithContext(auth.WithUser(r.Context(), user)))
	}
}

// Handler returns the root HTTP handler.
func (s *Server) Handler() http.Handler {
	return s.mux
}
