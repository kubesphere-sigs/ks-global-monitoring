package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/prometheus"
	"github.com/Gentleelephant/global-support/global-apiserver/internal/response"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListNamespaces_FiltersByWorkspace(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			"global_namespace_info": {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "workspace": "ws1", "namespace": "ns1"}, Value: 1},
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "workspace": "ws1", "namespace": "ns2"}, Value: 1},
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c2", "workspace": "ws1", "namespace": "ns1"}, Value: 1},
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "workspace": "ws2", "namespace": "ns3"}, Value: 1},
			},
			`global_namespace_info{workspace="ws1"}`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "workspace": "ws1", "namespace": "ns1"}, Value: 1},
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "workspace": "ws1", "namespace": "ns2"}, Value: 1},
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c2", "workspace": "ws1", "namespace": "ns1"}, Value: 1},
			},
			"sum by (fleet, cluster, workspace, namespace) (global_namespace_cpu_used_cores)":        {},
			"sum by (fleet, cluster, workspace, namespace) (global_namespace_cpu_requests_cores)":    {},
			"sum by (fleet, cluster, workspace, namespace) (global_namespace_cpu_limits_cores)":      {},
			"sum by (fleet, cluster, workspace, namespace) (global_namespace_memory_used_bytes)":     {},
			"sum by (fleet, cluster, workspace, namespace) (global_namespace_memory_requests_bytes)": {},
			"sum by (fleet, cluster, workspace, namespace) (global_namespace_memory_limits_bytes)":   {},
			"sum by (fleet, cluster, workspace, namespace) (global_namespace_pvc_requested_bytes)":   {},
			"sum by (fleet, cluster, workspace, namespace) (global_namespace_pvc_used_bytes)":        {},
			"sum by (fleet, cluster, workspace, namespace) (global_namespace_pod_total)":             {},
			"sum by (fleet, cluster, workspace, namespace) (global_namespace_running_pod_total)":     {},
			"sum by (fleet, cluster, workspace, namespace) (global_namespace_workload_total)":        {},
			"sum by (fleet, cluster, workspace, namespace, phase) (global_pod_phase)":                {},
		},
	}
	h := New(testConfig(), mock)

	req := httptest.NewRequest(http.MethodGet, "/namespaces", nil)
	rec := httptest.NewRecorder()
	h.ListNamespaces(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp ListNamespacesResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, 4, resp.Total)

	req2 := httptest.NewRequest(http.MethodGet, "/namespaces?workspaces=ws1", nil)
	rec2 := httptest.NewRecorder()
	h.ListNamespaces(rec2, req2)
	require.Equal(t, http.StatusOK, rec2.Code)

	var resp2 ListNamespacesResponse
	require.NoError(t, json.Unmarshal(rec2.Body.Bytes(), &resp2))
	assert.Equal(t, 3, resp2.Total)
	for _, item := range resp2.Items {
		assert.Equal(t, "ws1", item.Workspace)
	}
}

func TestListNamespaces_SeparatesSameNamespaceAcrossClustersAndReturnsPVCFields(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			"global_namespace_info": {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "workspace": "ws1", "namespace": "default"}, Value: 1},
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c2", "workspace": "ws1", "namespace": "default"}, Value: 1},
			},
			`global_namespace_info{namespace="default",workspace="ws1"}`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "workspace": "ws1", "namespace": "default"}, Value: 1},
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c2", "workspace": "ws1", "namespace": "default"}, Value: 1},
			},
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_cpu_used_cores)`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "workspace": "ws1", "namespace": "default"}, Value: 1},
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c2", "workspace": "ws1", "namespace": "default"}, Value: 2},
			},
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_cpu_requests_cores)`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "workspace": "ws1", "namespace": "default"}, Value: 3},
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c2", "workspace": "ws1", "namespace": "default"}, Value: 4},
			},
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_cpu_limits_cores)`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "workspace": "ws1", "namespace": "default"}, Value: 5},
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c2", "workspace": "ws1", "namespace": "default"}, Value: 6},
			},
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_memory_used_bytes)`:     {},
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_memory_requests_bytes)`: {},
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_memory_limits_bytes)`:   {},
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_pvc_requested_bytes)`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "workspace": "ws1", "namespace": "default"}, Value: 20},
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c2", "workspace": "ws1", "namespace": "default"}, Value: 22},
			},
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_pvc_used_bytes)`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "workspace": "ws1", "namespace": "default"}, Value: 9},
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c2", "workspace": "ws1", "namespace": "default"}, Value: 10},
			},
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_pod_total)`:         {},
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_running_pod_total)`: {},
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_workload_total)`:    {},
			`sum by (fleet, cluster, workspace, namespace, phase) (global_pod_phase)`:            {},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/namespaces", nil)
	rec := httptest.NewRecorder()

	h.ListNamespaces(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp ListNamespacesResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Items, 2)
	assert.Equal(t, "c1", resp.Items[0].Cluster)
	assert.Equal(t, 3.0, resp.Items[0].CPURequestsCores)
	assert.Equal(t, 20.0, resp.Items[0].PVCRequestedBytes)
	assert.Equal(t, 9.0, resp.Items[0].StorageUsedBytes)
	assert.Equal(t, "c2", resp.Items[1].Cluster)
	assert.Equal(t, 22.0, resp.Items[1].PVCRequestedBytes)
	assert.Equal(t, 10.0, resp.Items[1].PVCUsedBytes)
	assert.Equal(t, 10.0, resp.Items[1].StorageUsedBytes)
}

func TestListNamespaces_SortsAndPagesWithMetricsNames(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			"global_namespace_info": {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "workspace": "ws1", "namespace": "ns-low"}, Value: 1},
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "workspace": "ws1", "namespace": "ns-high"}, Value: 1},
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "workspace": "ws1", "namespace": "ns-mid"}, Value: 1},
			},
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_cpu_used_cores)`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "workspace": "ws1", "namespace": "ns-low"}, Value: 1},
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "workspace": "ws1", "namespace": "ns-high"}, Value: 9},
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "workspace": "ws1", "namespace": "ns-mid"}, Value: 5},
			},
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_cpu_requests_cores)`:    {},
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_cpu_limits_cores)`:      {},
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_memory_used_bytes)`:     {},
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_memory_requests_bytes)`: {},
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_memory_limits_bytes)`:   {},
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_pvc_requested_bytes)`:   {},
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_pvc_used_bytes)`:        {},
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_pod_total)`:             {},
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_running_pod_total)`:     {},
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_workload_total)`:        {},
			`sum by (fleet, cluster, workspace, namespace, phase) (global_pod_phase)`:                {},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/namespaces?sort_metric=namespace_cpu_used_cores&sort_type=desc&page=2&limit=1", nil)
	rec := httptest.NewRecorder()

	h.ListNamespaces(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp ListNamespacesResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, 3, resp.Total)
	assert.Equal(t, 2, resp.Page)
	assert.Equal(t, 3, resp.TotalPages)
	require.Len(t, resp.Items, 1)
	assert.Equal(t, "ns-mid", resp.Items[0].Namespace)
	assert.Equal(t, 5.0, resp.Items[0].CPUUsedCores)
}

func TestListNamespaces_SortsByComputedUsagePercent(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			"global_namespace_info": {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "workspace": "ws1", "namespace": "ns-a"}, Value: 1},
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "workspace": "ws1", "namespace": "ns-b"}, Value: 1},
			},
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_cpu_used_cores)`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "workspace": "ws1", "namespace": "ns-a"}, Value: 4},
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "workspace": "ws1", "namespace": "ns-b"}, Value: 3},
			},
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_cpu_requests_cores)`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "workspace": "ws1", "namespace": "ns-a"}, Value: 8},
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "workspace": "ws1", "namespace": "ns-b"}, Value: 3},
			},
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_cpu_limits_cores)`:      {},
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_memory_used_bytes)`:     {},
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_memory_requests_bytes)`: {},
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_memory_limits_bytes)`:   {},
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_pvc_requested_bytes)`:   {},
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_pvc_used_bytes)`:        {},
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_pod_total)`:             {},
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_running_pod_total)`:     {},
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_workload_total)`:        {},
			`sum by (fleet, cluster, workspace, namespace, phase) (global_pod_phase)`:                {},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/namespaces?sort_metric=namespace_cpu_requests_usage_percent&limit=2", nil)
	rec := httptest.NewRecorder()

	h.ListNamespaces(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp ListNamespacesResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Items, 2)
	assert.Equal(t, "ns-b", resp.Items[0].Namespace)
	assert.Equal(t, "ns-a", resp.Items[1].Namespace)
}

func TestListPods_ReturnsPodList(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			`global_namespace_info{namespace="ns1",workspace="ws1"}`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "workspace": "ws1", "namespace": "ns1"}, Value: 1},
			},
			`global_pod_info{namespace="ns1"}`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "namespace": "ns1", "pod": "pod-1", "node": "node-1"}, Value: 1},
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "namespace": "ns1", "pod": "pod-2", "node": "node-1"}, Value: 1},
			},
			`global_pod_phase{namespace="ns1"}`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "namespace": "ns1", "pod": "pod-1", "phase": "Running"}, Value: 1},
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "namespace": "ns1", "pod": "pod-2"}, Value: 1},
			},
			`global_pod_restart_count{namespace="ns1"}`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "namespace": "ns1", "pod": "pod-1"}, Value: 2},
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "namespace": "ns1", "pod": "pod-2"}, Value: 0},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/pods?workspaces=ws1&namespaces=ns1", nil)
	rec := httptest.NewRecorder()

	h.ListPods(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp ListPodsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, 2, resp.Total)
	assert.Equal(t, "pod-1", resp.Items[0].Pod)
	assert.Equal(t, "Running", resp.Items[0].Phase)
	assert.Equal(t, 2.0, resp.Items[0].RestartCount)
	assert.Equal(t, "ws1", resp.Items[0].Workspace)
}

func TestListPods_ReportsCoreQueryError(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			`global_namespace_info{namespace="ns1",workspace="ws1"}`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "workspace": "ws1", "namespace": "ns1"}, Value: 1},
			},
		},
		InstantErrors: map[string]error{
			`global_pod_info{namespace="ns1"}`: fmt.Errorf("query failed"),
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/pods?workspaces=ws1&namespaces=ns1", nil)
	rec := httptest.NewRecorder()

	h.ListPods(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp ListPodsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, response.StatusAdapterFailure, resp.Status)
	assert.Contains(t, resp.Message, "query failed")
	assert.Empty(t, resp.Items)
}

func TestListWorkloads_PropagatesSubQueryError(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			`global_namespace_info{namespace="ns1",workspace="ws1"}`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "workspace": "ws1", "namespace": "ns1"}, Value: 1},
			},
		},
		InstantErrors: map[string]error{
			`global_deployment_info{namespace="ns1"}`: fmt.Errorf("deployment query failed"),
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/workloads?workspaces=ws1&namespaces=ns1", nil)
	rec := httptest.NewRecorder()

	h.ListWorkloads(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp ListWorkloadsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, response.StatusAdapterFailure, resp.Status)
	assert.Contains(t, resp.Message, "deployment query failed")
	assert.Empty(t, resp.Items)
}

func TestListWorkloads_ReturnsAllWorkloads(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			`global_namespace_info{namespace="ns1",workspace="ws1"}`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "workspace": "ws1", "namespace": "ns1"}, Value: 1},
			},
			`global_deployment_info{namespace="ns1"}`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "namespace": "ns1", "deployment": "dep-1"}, Value: 1},
			},
			`global_deployment_replicas_desired{namespace="ns1"}`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "namespace": "ns1", "deployment": "dep-1"}, Value: 1},
			},
			`global_deployment_replicas_available{namespace="ns1"}`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "namespace": "ns1", "deployment": "dep-1"}, Value: 1},
			},
			`global_deployment_replicas_ready{namespace="ns1"}`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "namespace": "ns1", "deployment": "dep-1"}, Value: 1},
			},
			`global_statefulset_info{namespace="ns1"}`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "namespace": "ns1", "statefulset": "ss-1"}, Value: 1},
			},
			`global_statefulset_replicas_desired{namespace="ns1"}`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "namespace": "ns1", "statefulset": "ss-1"}, Value: 1},
			},
			`global_statefulset_replicas_ready{namespace="ns1"}`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "namespace": "ns1", "statefulset": "ss-1"}, Value: 1},
			},
			`global_daemonset_info{namespace="ns1"}`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "namespace": "ns1", "daemonset": "ds-1"}, Value: 1},
			},
			`global_daemonset_replicas_desired{namespace="ns1"}`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "namespace": "ns1", "daemonset": "ds-1"}, Value: 1},
			},
			`global_daemonset_replicas_ready{namespace="ns1"}`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "namespace": "ns1", "daemonset": "ds-1"}, Value: 1},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/workloads?workspaces=ws1&namespaces=ns1", nil)
	rec := httptest.NewRecorder()

	h.ListWorkloads(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp ListWorkloadsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, 3, resp.Total)
	assert.Equal(t, "DaemonSet", resp.Items[0].Kind)
	assert.Equal(t, "Deployment", resp.Items[1].Kind)
	assert.Equal(t, "StatefulSet", resp.Items[2].Kind)
}
