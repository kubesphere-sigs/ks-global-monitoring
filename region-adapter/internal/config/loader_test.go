package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeTemp(t *testing.T, name, content string) string {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(p, []byte(content), 0o600))
	return p
}

func TestLoad_ValidConfig(t *testing.T) {
	p := writeTemp(t, "config.yaml", `
region: "region-a"
query_backend_type: "kubesphere-global-monitoring"
prometheus_base_url: "http://thanos:9090"
query_timeout: "30s"
collect_interval: "45s"
listen_address: ":8080"
metrics_path: "/metrics"
metric_groups: ["platform_overview", "control_plane"]
`)
	cfg, err := Load(p)
	require.NoError(t, err)
	assert.Equal(t, "region-a", cfg.Region)
	assert.Equal(t, "kubesphere-global-monitoring", cfg.QueryBackendType)
	assert.Equal(t, "http://thanos:9090", cfg.PrometheusBaseURL)
	assert.Equal(t, 30*time.Second, cfg.QueryTimeout)
	assert.Equal(t, 45*time.Second, cfg.CollectInterval)
	assert.Equal(t, []string{"platform_overview", "control_plane"}, cfg.MetricGroups)
}

func TestLoad_MissingRegionFailsFast(t *testing.T) {
	p := writeTemp(t, "config.yaml", `
prometheus_base_url: "http://thanos:9090"
`)
	_, err := Load(p)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "region")
}

func TestLoad_MissingPrometheusBaseURLFailsFast(t *testing.T) {
	p := writeTemp(t, "config.yaml", `
region: "region-a"
`)
	_, err := Load(p)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "prometheus_base_url")
}

func TestLoad_InvalidDurationFailsFast(t *testing.T) {
	p := writeTemp(t, "config.yaml", `
region: "region-a"
prometheus_base_url: "http://thanos:9090"
collect_interval: "not-a-duration"
`)
	_, err := Load(p)
	require.Error(t, err)
}

func TestLoad_EnvOverrideRegionAndInterval(t *testing.T) {
	t.Setenv("REGION_ADAPTER_REGION", "region-from-env")
	t.Setenv("REGION_ADAPTER_COLLECT_INTERVAL", "60s")
	p := writeTemp(t, "config.yaml", `
region: "region-a"
prometheus_base_url: "http://thanos:9090"
`)
	cfg, err := Load(p)
	require.NoError(t, err)
	assert.Equal(t, "region-from-env", cfg.Region)
	assert.Equal(t, 60*time.Second, cfg.CollectInterval)
}

func TestLoad_EnvInvalidDurationFailsFast(t *testing.T) {
	t.Setenv("REGION_ADAPTER_COLLECT_INTERVAL", "not-a-duration")
	p := writeTemp(t, "config.yaml", `
region: "region-a"
prometheus_base_url: "http://thanos:9090"
`)
	_, err := Load(p)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "COLLECT_INTERVAL")
}

func TestLoad_NonExistentFileFailsFast(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "missing.yaml"))
	require.Error(t, err)
}

func TestLoad_DefaultsApplied(t *testing.T) {
	p := writeTemp(t, "config.yaml", `
region: "region-a"
prometheus_base_url: "http://thanos:9090"
`)
	cfg, err := Load(p)
	require.NoError(t, err)
	assert.Equal(t, 30*time.Second, cfg.CollectInterval)
	assert.Equal(t, 90*time.Second, cfg.FreshnessThreshold)
	assert.Equal(t, 30*time.Second, cfg.QueryTimeout)
	assert.Equal(t, ":8080", cfg.ListenAddress)
	assert.Equal(t, "/metrics", cfg.MetricsPath)
}

func TestLoad_FreshnessThresholdEnvOverride(t *testing.T) {
	t.Setenv("REGION_ADAPTER_FRESHNESS_THRESHOLD", "120s")
	p := writeTemp(t, "config.yaml", `
region: "region-a"
prometheus_base_url: "http://thanos:9090"
`)
	cfg, err := Load(p)
	require.NoError(t, err)
	assert.Equal(t, 120*time.Second, cfg.FreshnessThreshold)
}
