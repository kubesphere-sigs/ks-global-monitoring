// Package config loads and validates Global API Server configuration.
package config

import (
	"errors"
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Config holds global-api-server runtime configuration.
type Config struct {

	// ListenAddress is the HTTP listen address.
	ListenAddress string `yaml:"listen_address"`

	// AuthMode selects the authentication strategy: "noop" or "header".
	// Env: GLOBAL_API_SERVER_AUTH_MODE.
	AuthMode string `yaml:"auth_mode"`

	// AuthHeaderUser is the HTTP header carrying the authenticated username.
	// Env: GLOBAL_API_SERVER_AUTH_HEADER_USER.
	AuthHeaderUser string `yaml:"auth_header_user"`

	// AuthHeaderRegions is the HTTP header carrying comma-separated visible regions.
	// Env: GLOBAL_API_SERVER_AUTH_HEADER_REGIONS.
	AuthHeaderRegions string `yaml:"auth_header_regions"`

	// AuthHeaderWorkspaces is the HTTP header carrying comma-separated visible workspaces.
	// Env: GLOBAL_API_SERVER_AUTH_HEADER_WORKSPACES.
	AuthHeaderWorkspaces string `yaml:"auth_header_workspaces"`

	// AuthHeaderNamespaces is the HTTP header carrying namespace visibility in the
	// form "ws1:ns1,ns2;ws2:".
	// Env: GLOBAL_API_SERVER_AUTH_HEADER_NAMESPACES.
	AuthHeaderNamespaces string `yaml:"auth_header_namespaces"`

	// AuthHeaderDelimiter splits multi-value headers.
	// Env: GLOBAL_API_SERVER_AUTH_HEADER_DELIMITER.
	AuthHeaderDelimiter string `yaml:"auth_header_delimiter"`

	// PrometheusURL is the base URL of the Global Prometheus query layer.
	PrometheusURL string `yaml:"prometheus_url"`

	// QueryTimeout bounds a single Prometheus query call.
	QueryTimeout time.Duration `yaml:"query_timeout"`

	// APIPrefix is the root path prefix for all API endpoints.
	APIPrefix string `yaml:"api_prefix"`

	// PrometheusCAFile is the optional path to a CA certificate used to verify
	// Global Prometheus when it serves TLS.
	PrometheusCAFile string `yaml:"prometheus_ca_file"`
}

// Validate returns an error for missing required fields or invalid durations.
func (c *Config) Validate() error {
	if c.PrometheusURL == "" {
		return errors.New("config: prometheus_url is required")
	}
	if c.QueryTimeout < 0 {
		return fmt.Errorf("config: query_timeout must be non-negative, got %s", c.QueryTimeout)
	}
	return nil
}

// applyDefaults sets recommended defaults for optional fields.
func (c *Config) applyDefaults() {
	if c.ListenAddress == "" {
		c.ListenAddress = ":8080"
	}
	if c.AuthMode == "" {
		c.AuthMode = "noop"
	}
	if c.AuthHeaderUser == "" {
		c.AuthHeaderUser = "X-Global-User"
	}
	if c.AuthHeaderRegions == "" {
		c.AuthHeaderRegions = "X-Global-Regions"
	}
	if c.AuthHeaderWorkspaces == "" {
		c.AuthHeaderWorkspaces = "X-Global-Workspaces"
	}
	if c.AuthHeaderNamespaces == "" {
		c.AuthHeaderNamespaces = "X-Global-Namespaces"
	}
	if c.AuthHeaderDelimiter == "" {
		c.AuthHeaderDelimiter = ","
	}
	if c.QueryTimeout == 0 {
		c.QueryTimeout = 30 * time.Second
	}
	if c.APIPrefix == "" {
		c.APIPrefix = "/kapis/global-monitoring/v1alpha1"
	}
	if c.PrometheusCAFile == "" {
		c.PrometheusCAFile = os.Getenv("GLOBAL_PROMETHEUS_CA_FILE")
	}
}

// applyEnv overlays environment variables on the file-loaded Config.
func applyEnv(c *Config) error {
	if v := os.Getenv("GLOBAL_API_SERVER_AUTH_MODE"); v != "" {
		c.AuthMode = v
	}
	if v := os.Getenv("GLOBAL_API_SERVER_AUTH_HEADER_USER"); v != "" {
		c.AuthHeaderUser = v
	}
	if v := os.Getenv("GLOBAL_API_SERVER_AUTH_HEADER_REGIONS"); v != "" {
		c.AuthHeaderRegions = v
	}
	if v := os.Getenv("GLOBAL_API_SERVER_AUTH_HEADER_WORKSPACES"); v != "" {
		c.AuthHeaderWorkspaces = v
	}
	if v := os.Getenv("GLOBAL_API_SERVER_AUTH_HEADER_NAMESPACES"); v != "" {
		c.AuthHeaderNamespaces = v
	}
	if v := os.Getenv("GLOBAL_API_SERVER_AUTH_HEADER_DELIMITER"); v != "" {
		c.AuthHeaderDelimiter = v
	}
	if v := os.Getenv("GLOBAL_API_SERVER_LISTEN_ADDRESS"); v != "" {
		c.ListenAddress = v
	}
	if v := os.Getenv("GLOBAL_PROMETHEUS_URL"); v != "" {
		c.PrometheusURL = v
	}
	if v := os.Getenv("GLOBAL_API_SERVER_QUERY_TIMEOUT"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return fmt.Errorf("config: env GLOBAL_API_SERVER_QUERY_TIMEOUT: invalid duration %q", v)
		}
		c.QueryTimeout = d
	}
	if v := os.Getenv("GLOBAL_API_SERVER_API_PREFIX"); v != "" {
		c.APIPrefix = v
	}
	if v := os.Getenv("GLOBAL_PROMETHEUS_CA_FILE"); v != "" {
		c.PrometheusCAFile = v
	}
	return nil
}

// Load reads the YAML config at path, applies env overrides, applies defaults,
// validates, and returns the resulting Config.
func Load(path string) (*Config, error) {
	var c Config

	if path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("config: read %s: %w", path, err)
		}
		if err := yaml.Unmarshal(raw, &c); err != nil {
			return nil, fmt.Errorf("config: parse %s: %w", path, err)
		}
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
