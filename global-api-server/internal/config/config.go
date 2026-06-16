// Package config provides configuration loading for global-api-server.
package config

// Config holds global-api-server configuration.
type Config struct {
	ListenAddress string
	PrometheusURL string
	APIPrefix     string
}

// Load reads configuration from path. The skeleton implementation ignores the
// path and returns default values; file loading will be implemented in Task D2.
func Load(path string) (*Config, error) {
	return &Config{
		ListenAddress: ":8080",
		PrometheusURL: "http://localhost:9090",
		APIPrefix:     "/api/v1",
	}, nil
}
