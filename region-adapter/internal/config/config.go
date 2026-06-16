// Package config loads and validates Region Adapter configuration.
//
// Field set follows region-adapter-spec.md §7.1 and the minimum contract fields
// in implementation-contracts.md §3.3. Required fields are validated on load and
// the loader fails fast rather than silently defaulting them.
package config

import (
	"errors"
	"fmt"
	"time"
)

// Config is the Region Adapter runtime configuration.
type Config struct {
	// Region is the Region identity used as the `region` label value.
	// Source: region-adapter-spec.md §7.1. Env: REGION_ADAPTER_REGION.
	Region string `yaml:"region"`

	// QueryBackendType identifies the Region unified monitoring query backend.
	// Validated later (implementation-contracts.md §3). Env: REGION_ADAPTER_QUERY_BACKEND_TYPE.
	QueryBackendType string `yaml:"query_backend_type"`

	// PrometheusBaseURL is the base URL of the Region unified monitoring query
	// layer (Prometheus/Thanos-compatible). Env: REGION_ADAPTER_PROMETHEUS_BASE_URL.
	PrometheusBaseURL string `yaml:"prometheus_base_url"`

	// QueryTimeout bounds a single query call. Env: REGION_ADAPTER_QUERY_TIMEOUT.
	QueryTimeout time.Duration `yaml:"query_timeout"`

	// CollectInterval is the collection cycle interval. Recommended 30s-60s
	// (spec §7.6). Env: REGION_ADAPTER_COLLECT_INTERVAL.
	CollectInterval time.Duration `yaml:"collect_interval"`

	// FreshnessThreshold bounds how old the last successful collection may be
	// before /readyz reports not-ready. Defaults to 3 * CollectInterval.
	// Env: REGION_ADAPTER_FRESHNESS_THRESHOLD.
	FreshnessThreshold time.Duration `yaml:"freshness_threshold"`

	// ListenAddress is the HTTP listen address for /metrics, /healthz, /readyz.
	// Env: REGION_ADAPTER_LISTEN_ADDRESS.
	ListenAddress string `yaml:"listen_address"`

	// MetricsPath is the path on which summary metrics are exposed.
	// Env: REGION_ADAPTER_METRICS_PATH.
	MetricsPath string `yaml:"metrics_path"`

	// MetricGroups is the ordered list of metric groups collected per cycle
	// (spec §7.3). Env: REGION_ADAPTER_METRIC_GROUPS (comma-separated).
	MetricGroups []string `yaml:"metric_groups"`
}

// Validate returns an error for the first missing required field, and checks
// that durations are positive where required. Required fields are never
// defaulted — they fail fast here.
func (c *Config) Validate() error {
	if c.Region == "" {
		return errors.New("config: region is required")
	}
	if c.PrometheusBaseURL == "" {
		return errors.New("config: prometheus_base_url is required")
	}
	if c.CollectInterval <= 0 {
		return fmt.Errorf("config: collect_interval must be positive, got %s", c.CollectInterval)
	}
	if c.QueryTimeout < 0 {
		return fmt.Errorf("config: query_timeout must be non-negative, got %s", c.QueryTimeout)
	}
	if c.FreshnessThreshold < 0 {
		return fmt.Errorf("config: freshness_threshold must be non-negative, got %s", c.FreshnessThreshold)
	}
	return nil
}

// applyDefaults sets recommended defaults for optional fields per spec §7.6/§7.5.
// Required fields are NOT defaulted here — they fail fast in Validate.
func (c *Config) applyDefaults() {
	if c.CollectInterval == 0 {
		c.CollectInterval = 30 * time.Second
	}
	if c.QueryTimeout == 0 {
		c.QueryTimeout = 30 * time.Second
	}
	if c.FreshnessThreshold == 0 {
		c.FreshnessThreshold = 3 * c.CollectInterval
	}
	if c.ListenAddress == "" {
		c.ListenAddress = ":8080"
	}
	if c.MetricsPath == "" {
		c.MetricsPath = "/metrics"
	}
}
