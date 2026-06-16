// Package prometheus provides a Prometheus query client for global-api-server.
package prometheus

import (
	"github.com/Gentleelephant/global-support/global-api-server/internal/config"
	"github.com/prometheus/client_golang/api"
)

// Client is the Prometheus query client interface. It is intentionally empty
// while the package is a stub; methods will be added in Task D3.
type Client interface{}

type stubClient struct {
	api api.Client
}

// NewClient creates a new stub Prometheus client from configuration.
func NewClient(cfg *config.Config) (Client, error) {
	c, err := api.NewClient(api.Config{Address: cfg.PrometheusURL})
	if err != nil {
		return nil, err
	}
	return stubClient{api: c}, nil
}
