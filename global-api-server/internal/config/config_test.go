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
region: "eu-west-1"
listen_address: ":9090"
prometheus_url: "http://prom:9090"
query_timeout: "5s"
api_prefix: "/custom/prefix"
`)
	cfg, err := Load(p)
	require.NoError(t, err)
	assert.Equal(t, "eu-west-1", cfg.Region)
	assert.Equal(t, ":9090", cfg.ListenAddress)
	assert.Equal(t, "http://prom:9090", cfg.PrometheusURL)
	assert.Equal(t, 5*time.Second, cfg.QueryTimeout)
	assert.Equal(t, "/custom/prefix", cfg.APIPrefix)
}

func TestLoad_RequiresPrometheusURL(t *testing.T) {
	_, err := Load("")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "prometheus_url is required")
}
