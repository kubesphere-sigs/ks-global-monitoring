// Package handlers contains page-oriented Global monitoring API handlers.
package handlers

import (
	"github.com/Gentleelephant/global-support/global-api-server/internal/config"
	"github.com/Gentleelephant/global-support/global-api-server/internal/prometheus"
)

// Handlers groups all API handlers and depends on the query client interface.
type Handlers struct {
	client prometheus.Client
	cfg    *config.Config
}

// New returns a Handlers instance wired to client.
func New(cfg *config.Config, client prometheus.Client) *Handlers {
	return &Handlers{client: client, cfg: cfg}
}
