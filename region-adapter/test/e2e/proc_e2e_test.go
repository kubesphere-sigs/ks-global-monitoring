package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// procE2E runs a process-level end-to-end validation without Docker.
// It exercises:
//   - Region Adapter querying a mock Region Prometheus
//   - Region Adapter exposing global_* summary metrics on /metrics
//   - Global API Server querying a mock Global Prometheus
//   - Global API Server returning workspace cluster usage
func TestProcE2E_WorkspaceClusterUsage(t *testing.T) {
	if testing.Short() {
		t.Skip("process-level e2e is slow; run with -run TestProcE2E")
	}

	binDir := t.TempDir()
	require.NoError(t, buildBinary(binDir, "region-adapter", "../../cmd/region-adapter"))
	require.NoError(t, buildBinary(binDir, "mock-prometheus", "./mock-prometheus"))
	require.NoError(t, buildBinary(binDir, "global-apiserver", "../../global-apiserver/cmd/global-apiserver"))

	promPort := freePort(t)
	raPort := freePort(t)
	apiPort := freePort(t)

	// 1. Start mock Region Prometheus.
	mockProm := runCommand(t, binDir, "mock-prometheus", nil, "PORT="+promPort)
	waitForURL(t, "http://localhost"+promPort+"/-/ready")

	// 2. Start Region Adapter.
	raCfgPath := writeRegionAdapterConfig(t, binDir, promPort, raPort)
	ra := runCommand(t, binDir, "region-adapter", []string{"-config", raCfgPath})
	waitForURL(t, "http://localhost"+raPort+"/healthz")

	// 3. Scrape adapter /metrics and verify workspace metrics are present.
	metrics := scrapeMetrics(t, "http://localhost"+raPort+"/metrics")
	require.Contains(t, metrics, "global_workspace_cpu_used_cores")
	require.Contains(t, metrics, `workspace="system-workspace"`)
	t.Logf("adapter exposes %d bytes of metrics", len(metrics))

	// 4. Start mock Global Prometheus that returns the workspace metrics.
	globalProm := startMockGlobalPrometheus(t)

	// 5. Start Global API Server.
	apiCfgPath := writeGlobalAPIServerConfig(t, binDir, globalProm.URL, apiPort)
	api := runCommand(t, binDir, "global-apiserver", []string{"-config", apiCfgPath})
	waitForURL(t, "http://localhost"+apiPort+"/kapis/global-monitoring/v1alpha1/healthz")

	// 6. Call the new workspace cluster usage API.
	url := "http://localhost" + apiPort + "/kapis/global-monitoring/v1alpha1/workspaces/system-workspace/clusters"
	resp, err := http.Get(url)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	t.Logf("api response: %s", string(body))

	var result struct {
		Status    string `json:"status"`
		Workspace string `json:"workspace"`
		Items     []struct {
			Region  string  `json:"region"`
			Cluster string  `json:"cluster"`
			CPUUsed float64 `json:"cpuUsedCores"`
		} `json:"items"`
	}
	require.NoError(t, json.Unmarshal(body, &result))
	assert.Equal(t, "healthy", result.Status)
	assert.Equal(t, "system-workspace", result.Workspace)
	require.Len(t, result.Items, 1)
	assert.Equal(t, "region-a", result.Items[0].Region)
	assert.Equal(t, "cluster-a", result.Items[0].Cluster)
	assert.Greater(t, result.Items[0].CPUUsed, 0.0)

	// Cleanup.
	ra.Process.Kill()
	mockProm.Process.Kill()
	api.Process.Kill()
	_ = ra.Wait()
	_ = mockProm.Wait()
	_ = api.Wait()
}

func buildBinary(dir, name, pkg string) error {
	var args []string
	if strings.HasPrefix(pkg, "../../global-apiserver") {
		// global-apiserver is a separate Go module; build from its own directory.
		args = []string{"-C", "../../../global-apiserver", "build", "-o", filepath.Join(dir, name), "./cmd/global-apiserver"}
	} else {
		args = []string{"build", "-o", filepath.Join(dir, name), pkg}
	}
	cmd := exec.Command("go", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func runCommand(t *testing.T, dir, name string, args []string, env ...string) *exec.Cmd {
	t.Helper()
	cmd := exec.Command(filepath.Join(dir, name), args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if len(env) > 0 {
		cmd.Env = append(os.Environ(), env...)
	}
	require.NoError(t, cmd.Start())
	return cmd
}

func freePort(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer ln.Close()
	return ln.Addr().String()
}

func waitForURL(t *testing.T, url string) {
	t.Helper()
	for i := 0; i < 60; i++ {
		resp, err := http.Get(url)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return
			}
		}
		time.Sleep(time.Second)
	}
	t.Fatalf("timeout waiting for %s", url)
}

func scrapeMetrics(t *testing.T, url string) string {
	t.Helper()
	for i := 0; i < 30; i++ {
		resp, err := http.Get(url)
		if err == nil {
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if strings.Contains(string(body), "global_workspace_cpu_used_cores") {
				return string(body)
			}
		}
		time.Sleep(time.Second)
	}
	t.Fatalf("timeout waiting for workspace metrics at %s", url)
	return ""
}

func writeRegionAdapterConfig(t *testing.T, dir, promPort, listenPort string) string {
	t.Helper()
	path := filepath.Join(dir, "region-adapter.yaml")
	content := fmt.Sprintf(`region: "region-a"
query_backend_type: "mock-prometheus"
prometheus_base_url: "http://localhost%s"
query_timeout: "10s"
collect_interval: "2s"
freshness_threshold: "30s"
listen_address: "%s"
metrics_path: "/metrics"
metric_groups:
  - platform_overview
  - zone_resources
  - cluster_resources
  - node_summary
  - control_plane
  - workspace_usage
  - namespace_usage
`, promPort, listenPort)
	require.NoError(t, os.WriteFile(path, []byte(content), 0644))
	return path
}

func writeGlobalAPIServerConfig(t *testing.T, dir, promURL, listenPort string) string {
	t.Helper()
	path := filepath.Join(dir, "global-apiserver.yaml")
	content := fmt.Sprintf(`listen_address: "%s"
prometheus_url: %q
query_timeout: "30s"
api_prefix: "/kapis/global-monitoring/v1alpha1"
auth_mode: "noop"
`, listenPort, promURL)
	require.NoError(t, os.WriteFile(path, []byte(content), 0644))
	return path
}

func startMockGlobalPrometheus(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/query" {
			query := r.URL.Query().Get("query")
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(mockPromResponse(query))
			return
		}
		if r.URL.Path == "/-/ready" {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func mockPromResponse(query string) map[string]any {
	base := map[string]any{
		"status": "success",
		"data": map[string]any{
			"resultType": "vector",
			"result":     []map[string]any{},
		},
	}

	if strings.Contains(query, "global_workspace_cpu_used_cores") ||
		strings.Contains(query, "global_workspace_memory_used_bytes") ||
		strings.Contains(query, "global_workspace_storage_used_bytes") ||
		strings.Contains(query, "global_workspace_pod_total") ||
		strings.Contains(query, "global_workspace_running_pod_total") ||
		strings.Contains(query, "global_workspace_workload_total") ||
		strings.Contains(query, "global_workspace_namespace_total") {
		base["data"].(map[string]any)["result"] = []map[string]any{
			{
				"metric": map[string]string{"region": "region-a", "zone": "z1", "cluster": "cluster-a"},
				"value":  []any{time.Now().Unix(), "1.5"},
			},
		}
	}

	return base
}
