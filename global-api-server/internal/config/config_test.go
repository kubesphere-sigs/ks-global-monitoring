package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeTempConfig(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "config.yaml")
	require.NoError(t, os.WriteFile(p, []byte(content), 0644))
	return p
}

func TestLoad_ValidFile(t *testing.T) {
	p := writeTempConfig(t, `
listen_address: ":9090"
prometheus_url: "http://prom:9090"
query_timeout: "5s"
api_prefix: "/custom/prefix"
prometheus_ca_file: "/etc/certs/ca.crt"
`)
	cfg, err := Load(p)
	require.NoError(t, err)
	assert.Equal(t, ":9090", cfg.ListenAddress)
	assert.Equal(t, "http://prom:9090", cfg.PrometheusURL)
	assert.Equal(t, 5*time.Second, cfg.QueryTimeout)
	assert.Equal(t, "/custom/prefix", cfg.APIPrefix)
	assert.Equal(t, "/etc/certs/ca.crt", cfg.PrometheusCAFile)
}

func TestLoad_RequiresPrometheusURL(t *testing.T) {
	_, err := Load("")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "prometheus_url is required")
}

func TestLoad_EnvOverrides(t *testing.T) {
	t.Setenv("GLOBAL_API_SERVER_LISTEN_ADDRESS", ":9091")
	t.Setenv("GLOBAL_PROMETHEUS_URL", "http://env-prom:9090")
	t.Setenv("GLOBAL_API_SERVER_QUERY_TIMEOUT", "45s")
	t.Setenv("GLOBAL_API_SERVER_API_PREFIX", "/env/prefix")
	t.Setenv("GLOBAL_PROMETHEUS_CA_FILE", "/env/ca.crt")

	cfg, err := Load("")
	require.NoError(t, err)
	assert.Equal(t, ":9091", cfg.ListenAddress)
	assert.Equal(t, "http://env-prom:9090", cfg.PrometheusURL)
	assert.Equal(t, 45*time.Second, cfg.QueryTimeout)
	assert.Equal(t, "/env/prefix", cfg.APIPrefix)
	assert.Equal(t, "/env/ca.crt", cfg.PrometheusCAFile)
}

func TestLoad_EnvOverridesFile(t *testing.T) {
	p := writeTempConfig(t, `
prometheus_url: "http://file-prom:9090"
query_timeout: "10s"
`)
	t.Setenv("GLOBAL_PROMETHEUS_URL", "http://env-prom:9090")
	t.Setenv("GLOBAL_API_SERVER_QUERY_TIMEOUT", "20s")

	cfg, err := Load(p)
	require.NoError(t, err)
	assert.Equal(t, "http://env-prom:9090", cfg.PrometheusURL)
	assert.Equal(t, 20*time.Second, cfg.QueryTimeout)
}
