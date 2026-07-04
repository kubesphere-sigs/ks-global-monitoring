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
	fleet string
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
		if strings.Contains(query, "sum by (fleet, cluster)") {
			base["data"].(map[string]any)["result"] = []map[string]any{
				{
					"metric": map[string]string{"fleet": p.fleet, "cluster": "host"},
					"value":  []any{time.Now().Unix(), "4.0"},
				},
			}
			return base
		}
		base["data"].(map[string]any)["result"] = []map[string]any{
			{
				"metric": map[string]string{"fleet": p.fleet, "workspace": "ws1"},
				"value":  []any{time.Now().Unix(), "4.0"},
			},
		}
		return base
	}
	if strings.Contains(query, "global_workspace_memory_used_bytes") {
		if strings.Contains(query, "sum by (fleet, cluster)") {
			base["data"].(map[string]any)["result"] = []map[string]any{
				{
					"metric": map[string]string{"fleet": p.fleet, "cluster": "host"},
					"value":  []any{time.Now().Unix(), "3000"},
				},
			}
			return base
		}
		base["data"].(map[string]any)["result"] = []map[string]any{
			{
				"metric": map[string]string{"fleet": p.fleet, "workspace": "ws1"},
				"value":  []any{time.Now().Unix(), "3000"},
			},
		}
		return base
	}
	if strings.Contains(query, "global_workspace_pod_total") {
		if strings.Contains(query, "sum by (fleet, cluster)") {
			base["data"].(map[string]any)["result"] = []map[string]any{
				{
					"metric": map[string]string{"fleet": p.fleet, "cluster": "host"},
					"value":  []any{time.Now().Unix(), "30"},
				},
			}
			return base
		}
		base["data"].(map[string]any)["result"] = []map[string]any{
			{
				"metric": map[string]string{"fleet": p.fleet, "workspace": "ws1"},
				"value":  []any{time.Now().Unix(), "30"},
			},
		}
		return base
	}
	if strings.Contains(query, "global_workspace_running_pod_total") ||
		strings.Contains(query, "global_workspace_workload_total") ||
		strings.Contains(query, "global_workspace_namespace_total") {
		base["data"].(map[string]any)["result"] = []map[string]any{
			{
				"metric": map[string]string{"fleet": p.fleet, "workspace": "ws1"},
				"value":  []any{time.Now().Unix(), "3"},
			},
		}
		return base
	}
	if strings.Contains(query, "sum by (fleet, cluster, workspace) (global_workspace_pvc_total") {
		base["data"].(map[string]any)["result"] = []map[string]any{
			{
				"metric": map[string]string{"fleet": p.fleet, "cluster": "host", "workspace": "ws1"},
				"value":  []any{time.Now().Unix(), "6"},
			},
		}
		return base
	}
	if strings.Contains(query, "global_workspace_pvc_total") {
		base["data"].(map[string]any)["result"] = []map[string]any{
			{
				"metric": map[string]string{"fleet": p.fleet, "workspace": "ws1"},
				"value":  []any{time.Now().Unix(), "6"},
			},
		}
		return base
	}
	if strings.Contains(query, "sum by (fleet, cluster, workspace) (global_workspace_pvc_requested_bytes") {
		base["data"].(map[string]any)["result"] = []map[string]any{
			{
				"metric": map[string]string{"fleet": p.fleet, "cluster": "host", "workspace": "ws1"},
				"value":  []any{time.Now().Unix(), "2400"},
			},
		}
		return base
	}
	if strings.Contains(query, "sum by (fleet, cluster, workspace) (global_workspace_pvc_used_bytes") {
		base["data"].(map[string]any)["result"] = []map[string]any{
			{
				"metric": map[string]string{"fleet": p.fleet, "cluster": "host", "workspace": "ws1"},
				"value":  []any{time.Now().Unix(), "1200"},
			},
		}
		return base
	}
	if strings.Contains(query, "global_workspace_pvc_used_bytes") && strings.Contains(query, "sum by (fleet, cluster)") {
		base["data"].(map[string]any)["result"] = []map[string]any{
			{
				"metric": map[string]string{"fleet": p.fleet, "cluster": "host"},
				"value":  []any{time.Now().Unix(), "1200"},
			},
		}
		return base
	}
	if strings.Contains(query, "count by (fleet, workspace) (count by (fleet, cluster, workspace) (global_namespace_info") {
		base["data"].(map[string]any)["result"] = []map[string]any{
			{
				"metric": map[string]string{"fleet": p.fleet, "workspace": "ws1"},
				"value":  []any{time.Now().Unix(), "1"},
			},
		}
		return base
	}
	if strings.Contains(query, "count by (fleet, cluster, workspace) (global_namespace_info") {
		base["data"].(map[string]any)["result"] = []map[string]any{
			{
				"metric": map[string]string{"fleet": p.fleet, "cluster": "host", "workspace": "ws1"},
				"value":  []any{time.Now().Unix(), "10"},
			},
		}
		return base
	}
	if strings.Contains(query, "count by (fleet, cluster) (global_namespace_info") {
		base["data"].(map[string]any)["result"] = []map[string]any{
			{
				"metric": map[string]string{"fleet": p.fleet, "cluster": "host"},
				"value":  []any{time.Now().Unix(), "10"},
			},
		}
		return base
	}
	if strings.Contains(query, "global_ingress_info") && strings.Contains(query, "global_namespace_info") {
		metric := map[string]string{"fleet": p.fleet, "workspace": "ws1"}
		if strings.Contains(query, "sum by (fleet, cluster, workspace)") {
			metric["cluster"] = "host"
		}
		base["data"].(map[string]any)["result"] = []map[string]any{
			{
				"metric": metric,
				"value":  []any{time.Now().Unix(), "2"},
			},
		}
		return base
	}
	if strings.Contains(query, "global_pod_phase") {
		base["data"].(map[string]any)["result"] = []map[string]any{
			{
				"metric": map[string]string{"fleet": p.fleet, "workspace": "ws1", "phase": "Running"},
				"value":  []any{time.Now().Unix(), "23"},
			},
			{
				"metric": map[string]string{"fleet": p.fleet, "workspace": "ws1", "phase": "Pending"},
				"value":  []any{time.Now().Unix(), "1"},
			},
			{
				"metric": map[string]string{"fleet": p.fleet, "workspace": "ws1", "phase": "Failed"},
				"value":  []any{time.Now().Unix(), "2"},
			},
		}
		return base
	}
	if strings.Contains(query, "global_pod_qos_class") {
		if strings.Contains(query, "sum by (fleet, cluster, qos_class)") {
			base["data"].(map[string]any)["result"] = []map[string]any{
				{
					"metric": map[string]string{"fleet": p.fleet, "cluster": "host", "qos_class": "Burstable"},
					"value":  []any{time.Now().Unix(), "20"},
				},
			}
			return base
		}
		base["data"].(map[string]any)["result"] = []map[string]any{
			{
				"metric": map[string]string{"qos_class": "Burstable"},
				"value":  []any{time.Now().Unix(), "20"},
			},
			{
				"metric": map[string]string{"qos_class": "BestEffort"},
				"value":  []any{time.Now().Unix(), "10"},
			},
		}
		return base
	}

	// Default empty response for other metrics (e.g. storage).
	return base
}

func startTestServer(t *testing.T) (*httptest.Server, string) {
	t.Helper()
	mock := httptest.NewServer(&promMock{fleet: "fleet-a"})

	cfg := &config.Config{
		APIPrefix:     "/kapis/global-monitoring.kubesphere.io/v1alpha1",
		PrometheusURL: mock.URL,
		QueryTimeout:  10 * time.Second,
	}
	client, err := prometheus.NewClient(cfg)
	require.NoError(t, err)

	srv, err := server.New(cfg, client)
	require.NoError(t, err)

	api := httptest.NewServer(srv.Handler())
	t.Cleanup(func() {
		api.Close()
		mock.Close()
	})
	return api, mock.URL
}

func TestListWorkspaces_Integration(t *testing.T) {
	api, _ := startTestServer(t)

	resp, err := http.Get(fmt.Sprintf("%s/kapis/global-monitoring.kubesphere.io/v1alpha1/workspaces?workspaces=ws1", api.URL))
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var result handlers.ListWorkspacesResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&result))
	require.Len(t, result.Items, 1)

	workspaces := make(map[string]float64)
	workspacePhases := make(map[string]map[string]float64)
	for _, item := range result.Items {
		workspaces[item.Fleet] = item.CPUUsedCores
		workspacePhases[item.Fleet] = item.PodPhases
	}
	assert.Equal(t, 4.0, workspaces["fleet-a"])
	assert.Equal(t, 23.0, workspacePhases["fleet-a"]["Running"])
}

func TestListWorkspaces_Integration_FiltersByFleet(t *testing.T) {
	api, _ := startTestServer(t)

	url := fmt.Sprintf("%s/kapis/global-monitoring.kubesphere.io/v1alpha1/workspaces?workspaces=ws1&fleets=fleet-a", api.URL)
	resp, err := http.Get(url)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var result handlers.ListWorkspacesResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&result))
	require.Len(t, result.Items, 1)
	for _, item := range result.Items {
		assert.Equal(t, "fleet-a", item.Fleet)
	}
}

func TestWorkspaceOverview_Integration(t *testing.T) {
	api, _ := startTestServer(t)

	resp, err := http.Get(fmt.Sprintf("%s/kapis/global-monitoring.kubesphere.io/v1alpha1/workspace-overview?workspace=ws1", api.URL))
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var result handlers.WorkspaceOverviewResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&result))
	assert.Equal(t, "ws1", result.Workspace)
	assert.Equal(t, 1, result.Topology.FleetTotal)
	assert.Equal(t, 1, result.Topology.ClusterTotal)
	assert.Equal(t, 10.0, result.Topology.NamespaceTotal)
	assert.Equal(t, 6.0, result.ResourceStats.PVCTotal)
	assert.Equal(t, 30.0, result.ResourceStats.PodTotal)
	assert.Equal(t, 23.0, result.PodStatus.Phases["Running"])
	assert.Equal(t, 20.0, result.PodQOS["Burstable"])
	require.Len(t, result.Clusters, 1)
	assert.Equal(t, "host", result.Clusters[0].Cluster)
	assert.Equal(t, 20.0, result.Clusters[0].PodQOS["Burstable"])
}

func TestWorkspaceMetrics_Integration_WorkspaceAggregation(t *testing.T) {
	api, _ := startTestServer(t)

	resp, err := http.Get(fmt.Sprintf("%s/kapis/global-monitoring.kubesphere.io/v1alpha1/workspace_metrics?workspaces=ws1&metrics_filter=workspace_cluster_total|workspace_cluster_namespace_total|workspace_pvc_total|workspace_route_total", api.URL))
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var result handlers.MetricsResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&result))
	require.Len(t, result.Results, 4)
	results := metricResultsByName(result.Results)
	assert.Equal(t, "1", results["workspace_cluster_total"].Data.Result[0].Value[1])
	assert.Equal(t, "host", results["workspace_cluster_namespace_total"].Data.Result[0].Metric["cluster"])
	assert.Equal(t, "6", results["workspace_pvc_total"].Data.Result[0].Value[1])
	assert.Equal(t, "2", results["workspace_route_total"].Data.Result[0].Value[1])
}

func TestWorkspaceMetrics_Integration_WorkspaceClusterAggregation(t *testing.T) {
	api, _ := startTestServer(t)

	resp, err := http.Get(fmt.Sprintf("%s/kapis/global-monitoring.kubesphere.io/v1alpha1/workspace_metrics?workspaces=ws1&metrics_filter=workspace_cluster_pvc_total|workspace_cluster_route_total", api.URL))
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var result handlers.MetricsResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&result))
	require.Len(t, result.Results, 2)
	assert.Equal(t, "workspace_cluster_pvc_total", result.Results[0].MetricName)
	assert.Equal(t, "host", result.Results[0].Data.Result[0].Metric["cluster"])
	assert.Equal(t, "6", result.Results[0].Data.Result[0].Value[1])
	assert.Equal(t, "workspace_cluster_route_total", result.Results[1].MetricName)
	assert.Equal(t, "host", result.Results[1].Data.Result[0].Metric["cluster"])
	assert.Equal(t, "2", result.Results[1].Data.Result[0].Value[1])
}

func metricResultsByName(results []handlers.MetricResult) map[string]handlers.MetricResult {
	out := make(map[string]handlers.MetricResult, len(results))
	for _, result := range results {
		out[result.MetricName] = result
	}
	return out
}
