// Package integration contains end-to-end tests for the Global API Server
// backed by a real HTTP Prometheus mock.
package integration

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/auth"
	"github.com/Gentleelephant/global-support/global-apiserver/internal/config"
	"github.com/Gentleelephant/global-support/global-apiserver/internal/handlers"
	"github.com/Gentleelephant/global-support/global-apiserver/internal/prometheus"
	"github.com/Gentleelephant/global-support/global-apiserver/internal/server"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// promMock is a tiny Prometheus-compatible instant-query server that returns
// canned workspace metrics for integration tests.
type promMock struct {
	region string
}

func (p *promMock) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/api/v1/query" {
		query := r.URL.Query().Get("query")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(p.responseFor(query))
		return
	}
	if r.URL.Path == "/-/ready" {
		w.WriteHeader(http.StatusOK)
		return
	}
	w.WriteHeader(http.StatusNotFound)
}

func (p *promMock) responseFor(query string) map[string]any {
	base := map[string]any{
		"status": "success",
		"data": map[string]any{
			"resultType": "vector",
			"result":     []map[string]any{},
		},
	}

	if strings.Contains(query, "global_workspace_cpu_used_cores") {
		base["data"].(map[string]any)["result"] = []map[string]any{
			{
				"metric": map[string]string{"region": p.region, "zone": "z1", "cluster": "c1"},
				"value":  []any{time.Now().Unix(), "1.5"},
			},
			{
				"metric": map[string]string{"region": p.region, "zone": "z1", "cluster": "c2"},
				"value":  []any{time.Now().Unix(), "2.5"},
			},
		}
		return base
	}
	if strings.Contains(query, "global_workspace_memory_used_bytes") {
		base["data"].(map[string]any)["result"] = []map[string]any{
			{
				"metric": map[string]string{"region": p.region, "zone": "z1", "cluster": "c1"},
				"value":  []any{time.Now().Unix(), "1000"},
			},
			{
				"metric": map[string]string{"region": p.region, "zone": "z1", "cluster": "c2"},
				"value":  []any{time.Now().Unix(), "2000"},
			},
		}
		return base
	}
	if strings.Contains(query, "global_workspace_pod_total") {
		base["data"].(map[string]any)["result"] = []map[string]any{
			{
				"metric": map[string]string{"region": p.region, "zone": "z1", "cluster": "c1"},
				"value":  []any{time.Now().Unix(), "10"},
			},
			{
				"metric": map[string]string{"region": p.region, "zone": "z1", "cluster": "c2"},
				"value":  []any{time.Now().Unix(), "20"},
			},
		}
		return base
	}
	if strings.Contains(query, "global_workspace_running_pod_total") ||
		strings.Contains(query, "global_workspace_workload_total") ||
		strings.Contains(query, "global_workspace_namespace_total") {
		base["data"].(map[string]any)["result"] = []map[string]any{
			{
				"metric": map[string]string{"region": p.region, "zone": "z1", "cluster": "c1"},
				"value":  []any{time.Now().Unix(), "1"},
			},
			{
				"metric": map[string]string{"region": p.region, "zone": "z1", "cluster": "c2"},
				"value":  []any{time.Now().Unix(), "2"},
			},
		}
		return base
	}
	if strings.Contains(query, "global_pod_phase") {
		base["data"].(map[string]any)["result"] = []map[string]any{
			{
				"metric": map[string]string{"region": p.region, "zone": "z1", "cluster": "c1", "phase": "Running"},
				"value":  []any{time.Now().Unix(), "8"},
			},
			{
				"metric": map[string]string{"region": p.region, "zone": "z1", "cluster": "c1", "phase": "Pending"},
				"value":  []any{time.Now().Unix(), "1"},
			},
			{
				"metric": map[string]string{"region": p.region, "zone": "z1", "cluster": "c2", "phase": "Running"},
				"value":  []any{time.Now().Unix(), "15"},
			},
			{
				"metric": map[string]string{"region": p.region, "zone": "z1", "cluster": "c2", "phase": "Failed"},
				"value":  []any{time.Now().Unix(), "2"},
			},
		}
		return base
	}

	// Default empty response for other metrics (e.g. storage).
	return base
}

func startTestServer(t *testing.T) (*httptest.Server, string) {
	t.Helper()
	mock := httptest.NewServer(&promMock{region: "region-a"})

	cfg := &config.Config{
		APIPrefix:     "/kapis/global-monitoring/v1alpha1",
		PrometheusURL: mock.URL,
		QueryTimeout:  10 * time.Second,
	}
	client, err := prometheus.NewClient(cfg)
	require.NoError(t, err)

	srv, err := server.New(cfg, client, auth.NewNoop())
	require.NoError(t, err)

	api := httptest.NewServer(srv.Handler())
	t.Cleanup(func() {
		api.Close()
		mock.Close()
	})
	return api, mock.URL
}

func TestWorkspaceClusterUsage_Integration(t *testing.T) {
	api, _ := startTestServer(t)

	resp, err := http.Get(fmt.Sprintf("%s/kapis/global-monitoring/v1alpha1/workspaces/ws1/clusters", api.URL))
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var result handlers.WorkspaceClusterUsageResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&result))
	require.Len(t, result.Items, 2)
	assert.Equal(t, "ws1", result.Workspace)

	clusters := make(map[string]float64)
	clusterPhases := make(map[string]map[string]float64)
	for _, item := range result.Items {
		clusters[item.Cluster] = item.CPUUsedCores
		clusterPhases[item.Cluster] = item.PodPhases
	}
	assert.Equal(t, 1.5, clusters["c1"])
	assert.Equal(t, 2.5, clusters["c2"])
	assert.Equal(t, 8.0, clusterPhases["c1"]["Running"])
	assert.Equal(t, 1.0, clusterPhases["c1"]["Pending"])
	assert.Equal(t, 15.0, clusterPhases["c2"]["Running"])
	assert.Equal(t, 2.0, clusterPhases["c2"]["Failed"])
}

func TestWorkspaceClusterUsage_Integration_FiltersByRegion(t *testing.T) {
	api, _ := startTestServer(t)

	url := fmt.Sprintf("%s/kapis/global-monitoring/v1alpha1/workspaces/ws1/clusters?region=region-a", api.URL)
	resp, err := http.Get(url)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var result handlers.WorkspaceClusterUsageResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&result))
	require.Len(t, result.Items, 2)
	for _, item := range result.Items {
		assert.Equal(t, "region-a", item.Region)
	}
}
