package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// envPrefix is the common prefix for all Region Adapter environment overrides.
const envPrefix = "REGION_ADAPTER_"

// Load reads the YAML config at path, applies env overrides, applies defaults,
// validates, and returns the resulting Config. It fails fast on file read
// errors, parse errors, env parsing errors, and missing required fields.
func Load(path string) (*Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("config: read %s: %w", path, err)
	}

	var c Config
	if err := yaml.Unmarshal(raw, &c); err != nil {
		return nil, fmt.Errorf("config: parse %s: %w", path, err)
	}

	if err := applyEnv(&c); err != nil {
		return nil, err
	}

	c.applyDefaults()

	if err := c.Validate(); err != nil {
		return nil, err
	}
	return &c, nil
}

// applyEnv overlays environment variables on the file-loaded Config. Any env
// value that fails to parse produces an immediate fail-fast error that names
// the offending variable.
func applyEnv(c *Config) error {
	if v, ok := os.LookupEnv(envPrefix + "REGION"); ok {
		c.Region = v
	}
	if v, ok := os.LookupEnv(envPrefix + "QUERY_BACKEND_TYPE"); ok {
		c.QueryBackendType = v
	}
	if v, ok := os.LookupEnv(envPrefix + "PROMETHEUS_BASE_URL"); ok {
		c.PrometheusBaseURL = v
	}
	if v, ok := os.LookupEnv(envPrefix + "QUERY_TIMEOUT"); ok {
		d, err := time.ParseDuration(v)
		if err != nil {
			return fmt.Errorf("config: env %s%s: invalid duration %q", envPrefix, "QUERY_TIMEOUT", v)
		}
		c.QueryTimeout = d
	}
	if v, ok := os.LookupEnv(envPrefix + "COLLECT_INTERVAL"); ok {
		d, err := time.ParseDuration(v)
		if err != nil {
			return fmt.Errorf("config: env %s%s: invalid duration %q", envPrefix, "COLLECT_INTERVAL", v)
		}
		c.CollectInterval = d
	}
	if v, ok := os.LookupEnv(envPrefix + "FRESHNESS_THRESHOLD"); ok {
		d, err := time.ParseDuration(v)
		if err != nil {
			return fmt.Errorf("config: env %s%s: invalid duration %q", envPrefix, "FRESHNESS_THRESHOLD", v)
		}
		c.FreshnessThreshold = d
	}
	if v, ok := os.LookupEnv(envPrefix + "LISTEN_ADDRESS"); ok {
		c.ListenAddress = v
	}
	if v, ok := os.LookupEnv(envPrefix + "METRICS_PATH"); ok {
		c.MetricsPath = v
	}
	if v, ok := os.LookupEnv(envPrefix + "METRIC_GROUPS"); ok {
		if v == "" {
			c.MetricGroups = nil
		} else {
			c.MetricGroups = splitCSV(v)
		}
	}
	return nil
}

// splitCSV splits a comma-separated env value into trimmed, non-empty parts.
func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}
