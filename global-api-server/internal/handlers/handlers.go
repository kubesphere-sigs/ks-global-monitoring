// Package handlers contains page-oriented Global monitoring API handlers.
package handlers

import (
	"github.com/Gentleelephant/global-support/global-api-server/internal/prometheus"
)

// Handlers groups all API handlers and depends on the query client interface.
type Handlers struct {
	client prometheus.Client
}

// New returns a Handlers instance wired to client.
func New(client prometheus.Client) *Handlers {
	return &Handlers{client: client}
}
