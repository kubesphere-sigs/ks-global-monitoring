package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/auth"
	"github.com/Gentleelephant/global-support/global-apiserver/internal/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListNamespaces_FiltersByWorkspace(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			"global_namespace_info{region=\"region-a\"}": {
				{Metric: map[string]string{"region": "region-a", "zone": "z1", "cluster": "c1", "workspace": "ws1", "namespace": "ns1"}, Value: 1},
				{Metric: map[string]string{"region": "region-a", "zone": "z1", "cluster": "c1", "workspace": "ws1", "namespace": "ns2"}, Value: 1},
				{Metric: map[string]string{"region": "region-a", "zone": "z1", "cluster": "c1", "workspace": "ws2", "namespace": "ns3"}, Value: 1},
			},
		},
	}
	h := New(testConfig(), mock)
	user := &auth.User{Name: "alice", VisibleRegions: []string{"region-a"}}

	// Without workspace filter — returns all 3
	req := requestWithUser(http.MethodGet, "/regions/region-a/namespaces", user)
	req.SetPathValue("region", "region-a")
	rec := httptest.NewRecorder()
	h.ListNamespaces(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp ListNamespacesResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, 3, resp.Total)

	// With workspace=ws1 filter
	req2 := requestWithUser(http.MethodGet, "/regions/region-a/namespaces?workspace=ws1", user)
	req2.SetPathValue("region", "region-a")
	rec2 := httptest.NewRecorder()
	h.ListNamespaces(rec2, req2)
	require.Equal(t, http.StatusOK, rec2.Code)

	var resp2 ListNamespacesResponse
	require.NoError(t, json.Unmarshal(rec2.Body.Bytes(), &resp2))
	assert.Equal(t, 2, resp2.Total)
	for _, item := range resp2.Items {
		assert.Equal(t, "ws1", item.Workspace)
	}
}

func TestListNamespaces_DeniesInvisibleRegion(t *testing.T) {
	mock := &prometheus.MockClient{}
	h := New(testConfig(), mock)
	user := &auth.User{Name: "alice", VisibleRegions: []string{"region-a"}}
	req := requestWithUser(http.MethodGet, "/regions/region-b/namespaces", user)
	req.SetPathValue("region", "region-b")
	rec := httptest.NewRecorder()

	h.ListNamespaces(rec, req)
	require.Equal(t, http.StatusForbidden, rec.Code)
}

func TestListPods_ReturnsPodList(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			"global_pod_info{namespace=\"ns1\",region=\"region-a\"}": {
				{Metric: map[string]string{"region": "region-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "pod": "pod-1", "node": "node-1"}, Value: 1},
				{Metric: map[string]string{"region": "region-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "pod": "pod-2", "node": "node-1"}, Value: 1},
			},
			"global_pod_phase{namespace=\"ns1\",region=\"region-a\"}": {
				{Metric: map[string]string{"region": "region-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "pod": "pod-1", "phase": "Running"}, Value: 1},
				{Metric: map[string]string{"region": "region-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "pod": "pod-2"}, Value: 1},
			},
			"global_pod_restart_count{namespace=\"ns1\",region=\"region-a\"}": {
				{Metric: map[string]string{"region": "region-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "pod": "pod-1"}, Value: 2},
				{Metric: map[string]string{"region": "region-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "pod": "pod-2"}, Value: 0},
			},
		},
	}
	h := New(testConfig(), mock)
	user := &auth.User{Name: "alice", VisibleRegions: []string{"region-a"}}
	req := requestWithUser(http.MethodGet, "/regions/region-a/namespaces/ns1/pods", user)
	req.SetPathValue("region", "region-a")
	req.SetPathValue("namespace", "ns1")
	rec := httptest.NewRecorder()

	h.ListPods(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp ListPodsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, 2, resp.Total)
	assert.Equal(t, "pod-1", resp.Items[0].Pod)
	assert.Equal(t, "Running", resp.Items[0].Phase)
	assert.Equal(t, 2.0, resp.Items[0].RestartCount)
}

func TestListDeployments_ReturnsDeploymentList(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			"global_deployment_info{namespace=\"ns1\",region=\"region-a\"}": {
				{Metric: map[string]string{"region": "region-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "deployment": "dep-1"}, Value: 1},
				{Metric: map[string]string{"region": "region-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "deployment": "dep-2"}, Value: 1},
			},
			"global_deployment_replicas_desired{namespace=\"ns1\",region=\"region-a\"}": {
				{Metric: map[string]string{"region": "region-a", "cluster": "c1", "namespace": "ns1", "deployment": "dep-1"}, Value: 3},
				{Metric: map[string]string{"region": "region-a", "cluster": "c1", "namespace": "ns1", "deployment": "dep-2"}, Value: 2},
			},
			"global_deployment_replicas_available{namespace=\"ns1\",region=\"region-a\"}": {
				{Metric: map[string]string{"region": "region-a", "cluster": "c1", "namespace": "ns1", "deployment": "dep-1"}, Value: 3},
				{Metric: map[string]string{"region": "region-a", "cluster": "c1", "namespace": "ns1", "deployment": "dep-2"}, Value: 1},
			},
			"global_deployment_replicas_ready{namespace=\"ns1\",region=\"region-a\"}": {
				{Metric: map[string]string{"region": "region-a", "cluster": "c1", "namespace": "ns1", "deployment": "dep-1"}, Value: 3},
				{Metric: map[string]string{"region": "region-a", "cluster": "c1", "namespace": "ns1", "deployment": "dep-2"}, Value: 1},
			},
		},
	}
	h := New(testConfig(), mock)
	user := &auth.User{Name: "alice", VisibleRegions: []string{"region-a"}}
	req := requestWithUser(http.MethodGet, "/regions/region-a/namespaces/ns1/deployments", user)
	req.SetPathValue("region", "region-a")
	req.SetPathValue("namespace", "ns1")
	rec := httptest.NewRecorder()

	h.ListDeployments(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp ListDeploymentsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, 2, resp.Total)
	assert.Equal(t, "dep-1", resp.Items[0].Deployment)
	assert.Equal(t, 3.0, resp.Items[0].ReplicasDesired)
}

func TestListStatefulSets_ReturnsStatefulSetList(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			"global_statefulset_info{namespace=\"ns1\",region=\"region-a\"}": {
				{Metric: map[string]string{"region": "region-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "statefulset": "ss-1"}, Value: 1},
			},
			"global_statefulset_replicas_desired{namespace=\"ns1\",region=\"region-a\"}": {
				{Metric: map[string]string{"region": "region-a", "cluster": "c1", "namespace": "ns1", "statefulset": "ss-1"}, Value: 3},
			},
			"global_statefulset_replicas_ready{namespace=\"ns1\",region=\"region-a\"}": {
				{Metric: map[string]string{"region": "region-a", "cluster": "c1", "namespace": "ns1", "statefulset": "ss-1"}, Value: 3},
			},
		},
	}
	h := New(testConfig(), mock)
	user := &auth.User{Name: "alice", VisibleRegions: []string{"region-a"}}
	req := requestWithUser(http.MethodGet, "/regions/region-a/namespaces/ns1/statefulsets", user)
	req.SetPathValue("region", "region-a")
	req.SetPathValue("namespace", "ns1")
	rec := httptest.NewRecorder()

	h.ListStatefulSets(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp ListStatefulSetsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, 1, resp.Total)
	assert.Equal(t, "ss-1", resp.Items[0].StatefulSet)
	assert.Equal(t, 3.0, resp.Items[0].ReplicasDesired)
}

func TestListDaemonSets_ReturnsDaemonSetList(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			"global_daemonset_info{namespace=\"ns1\",region=\"region-a\"}": {
				{Metric: map[string]string{"region": "region-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "daemonset": "ds-1"}, Value: 1},
			},
			"global_daemonset_replicas_desired{namespace=\"ns1\",region=\"region-a\"}": {
				{Metric: map[string]string{"region": "region-a", "cluster": "c1", "namespace": "ns1", "daemonset": "ds-1"}, Value: 2},
			},
			"global_daemonset_replicas_ready{namespace=\"ns1\",region=\"region-a\"}": {
				{Metric: map[string]string{"region": "region-a", "cluster": "c1", "namespace": "ns1", "daemonset": "ds-1"}, Value: 2},
			},
		},
	}
	h := New(testConfig(), mock)
	user := &auth.User{Name: "alice", VisibleRegions: []string{"region-a"}}
	req := requestWithUser(http.MethodGet, "/regions/region-a/namespaces/ns1/daemonsets", user)
	req.SetPathValue("region", "region-a")
	req.SetPathValue("namespace", "ns1")
	rec := httptest.NewRecorder()

	h.ListDaemonSets(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp ListDaemonSetsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, 1, resp.Total)
	assert.Equal(t, "ds-1", resp.Items[0].DaemonSet)
	assert.Equal(t, 2.0, resp.Items[0].ReplicasDesired)
}

func TestListWorkloads_ReturnsAllWorkloads(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			"global_deployment_info{namespace=\"ns1\",region=\"region-a\"}": {
				{Metric: map[string]string{"region": "region-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "deployment": "dep-1"}, Value: 1},
			},
			"global_statefulset_info{namespace=\"ns1\",region=\"region-a\"}": {
				{Metric: map[string]string{"region": "region-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "statefulset": "ss-1"}, Value: 1},
			},
			"global_daemonset_info{namespace=\"ns1\",region=\"region-a\"}": {
				{Metric: map[string]string{"region": "region-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "daemonset": "ds-1"}, Value: 1},
			},
		},
	}
	h := New(testConfig(), mock)
	user := &auth.User{Name: "alice", VisibleRegions: []string{"region-a"}}
	req := requestWithUser(http.MethodGet, "/regions/region-a/namespaces/ns1/workloads", user)
	req.SetPathValue("region", "region-a")
	req.SetPathValue("namespace", "ns1")
	rec := httptest.NewRecorder()

	h.ListWorkloads(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp ListWorkloadsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, 3, resp.Total)
	assert.Equal(t, "DaemonSet", resp.Items[0].Kind) // sorted by kind then name
	assert.Equal(t, "Deployment", resp.Items[1].Kind)
	assert.Equal(t, "StatefulSet", resp.Items[2].Kind)
}

func TestListPods_IgnoresInactivePhases(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			"global_pod_info{namespace=\"ns1\",region=\"region-a\"}": {
				{Metric: map[string]string{"region": "region-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "pod": "pod-1", "node": "node-1"}, Value: 1},
			},
			"global_pod_phase{namespace=\"ns1\",region=\"region-a\"}": {
				// Inactive phases with value 0 must be ignored.
				{Metric: map[string]string{"region": "region-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "pod": "pod-1", "phase": "Failed"}, Value: 0},
				{Metric: map[string]string{"region": "region-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "pod": "pod-1", "phase": "Pending"}, Value: 0},
				// Active phase must be selected.
				{Metric: map[string]string{"region": "region-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "pod": "pod-1", "phase": "Running"}, Value: 1},
				{Metric: map[string]string{"region": "region-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "pod": "pod-1", "phase": "Succeeded"}, Value: 0},
				{Metric: map[string]string{"region": "region-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "pod": "pod-1", "phase": "Unknown"}, Value: 0},
			},
			"global_pod_restart_count{namespace=\"ns1\",region=\"region-a\"}": {
				{Metric: map[string]string{"region": "region-a", "cluster": "c1", "namespace": "ns1", "pod": "pod-1"}, Value: 0},
			},
		},
	}
	h := New(testConfig(), mock)
	user := &auth.User{Name: "alice", VisibleRegions: []string{"region-a"}}
	req := requestWithUser(http.MethodGet, "/regions/region-a/namespaces/ns1/pods", user)
	req.SetPathValue("region", "region-a")
	req.SetPathValue("namespace", "ns1")
	rec := httptest.NewRecorder()

	h.ListPods(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp ListPodsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Items, 1)
	assert.Equal(t, "Running", resp.Items[0].Phase)
}


func TestListHandlers_ReturnEmptySliceNotNull(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{},
	}
	h := New(testConfig(), mock)
	user := &auth.User{Name: "alice", VisibleRegions: []string{"region-a"}}

	tests := []struct {
		name     string
		path     string
		handler  func(http.ResponseWriter, *http.Request)
		respPtr  interface{}
		itemsKey string
	}{
		{"namespaces", "/regions/region-a/namespaces", h.ListNamespaces, &ListNamespacesResponse{}, "Items"},
		{"pods", "/regions/region-a/namespaces/ns1/pods", h.ListPods, &ListPodsResponse{}, "Items"},
		{"deployments", "/regions/region-a/namespaces/ns1/deployments", h.ListDeployments, &ListDeploymentsResponse{}, "Items"},
		{"statefulsets", "/regions/region-a/namespaces/ns1/statefulsets", h.ListStatefulSets, &ListStatefulSetsResponse{}, "Items"},
		{"daemonsets", "/regions/region-a/namespaces/ns1/daemonsets", h.ListDaemonSets, &ListDaemonSetsResponse{}, "Items"},
		{"workloads", "/regions/region-a/namespaces/ns1/workloads", h.ListWorkloads, &ListWorkloadsResponse{}, "Items"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := requestWithUser(http.MethodGet, tt.path, user)
			req.SetPathValue("region", "region-a")
			req.SetPathValue("namespace", "ns1")
			rec := httptest.NewRecorder()
			tt.handler(rec, req)
			require.Equal(t, http.StatusOK, rec.Code)
			require.NotContains(t, string(rec.Body.Bytes()), "null", "response should contain empty JSON array, not null")
		})
	}
}

func TestListWorkloads_DeduplicatesByKindClusterNamespaceName(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			"global_deployment_info{namespace=\"ns1\",region=\"region-a\"}": {
				// duplicate series can occur when label sets change (e.g. stale node label)
				{Metric: map[string]string{"region": "region-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "deployment": "dep-1", "node": "old-node"}, Value: 1},
				{Metric: map[string]string{"region": "region-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "deployment": "dep-1"}, Value: 1},
			},
			"global_statefulset_info{namespace=\"ns1\",region=\"region-a\"}": {
				{Metric: map[string]string{"region": "region-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "statefulset": "ss-1"}, Value: 1},
			},
			"global_daemonset_info{namespace=\"ns1\",region=\"region-a\"}": {
				{Metric: map[string]string{"region": "region-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "daemonset": "ds-1"}, Value: 1},
			},
		},
	}
	h := New(testConfig(), mock)
	user := &auth.User{Name: "alice", VisibleRegions: []string{"region-a"}}
	req := requestWithUser(http.MethodGet, "/regions/region-a/namespaces/ns1/workloads", user)
	req.SetPathValue("region", "region-a")
	req.SetPathValue("namespace", "ns1")
	rec := httptest.NewRecorder()

	h.ListWorkloads(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp ListWorkloadsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, 3, resp.Total)
	assert.Len(t, resp.Items, 3)
}
