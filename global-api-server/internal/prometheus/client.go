// Package prometheus defines the Global Prometheus query client contract.
package prometheus

import (
	"context"
	"fmt"
	"time"

	"github.com/Gentleelephant/global-support/global-api-server/internal/config"
)

// client is the production Prometheus query client.
type client struct {
	baseURL string
	timeout time.Duration
}

// NewClient returns a Client backed by Global Prometheus configured in cfg.
func NewClient(cfg *config.Config) (Client, error) {
	return &client{
		baseURL: cfg.PrometheusURL,
		timeout: cfg.QueryTimeout,
	}, nil
}

// InstantQuery performs an instant query. The real response parsing will be
// implemented once the Global Prometheus query contract is validated.
func (c *client) InstantQuery(ctx context.Context, expr string) ([]Sample, error) {
	return nil, fmt.Errorf("instant query not yet implemented: %q", expr)
}

// RangeQuery performs a range query. The real response parsing will be
// implemented once the Global Prometheus query contract is validated.
func (c *client) RangeQuery(ctx context.Context, expr string, start, end time.Time, step time.Duration) ([]Series, error) {
	return nil, fmt.Errorf("range query not yet implemented: %q", expr)
}
