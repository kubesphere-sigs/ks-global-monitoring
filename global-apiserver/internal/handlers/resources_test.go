package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListNamespaces_FiltersByWorkspace(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			"global_namespace_info{fleet=\"fleet-a\"}": {
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1", "workspace": "ws1", "namespace": "ns1"}, Value: 1},
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1", "workspace": "ws1", "namespace": "ns2"}, Value: 1},
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1", "workspace": "ws2", "namespace": "ns3"}, Value: 1},
			},
		},
	}
	h := New(testConfig(), mock)

	req := httptest.NewRequest(http.MethodGet, "/fleets/fleet-a/namespaces", nil)
	req.SetPathValue("fleet", "fleet-a")
	rec := httptest.NewRecorder()
	h.ListNamespaces(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp ListNamespacesResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, 3, resp.Total)

	req2 := httptest.NewRequest(http.MethodGet, "/fleets/fleet-a/namespaces?workspace=ws1", nil)
	req2.SetPathValue("fleet", "fleet-a")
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

func TestListPods_ReturnsPodList(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			"global_pod_info{fleet=\"fleet-a\",namespace=\"ns1\"}": {
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "pod": "pod-1", "node": "node-1"}, Value: 1},
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "pod": "pod-2", "node": "node-1"}, Value: 1},
			},
			"global_pod_phase{fleet=\"fleet-a\",namespace=\"ns1\"}": {
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "pod": "pod-1", "phase": "Running"}, Value: 1},
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "pod": "pod-2"}, Value: 1},
			},
			"global_pod_restart_count{fleet=\"fleet-a\",namespace=\"ns1\"}": {
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "pod": "pod-1"}, Value: 2},
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "pod": "pod-2"}, Value: 0},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/fleets/fleet-a/namespaces/ns1/pods", nil)
	req.SetPathValue("fleet", "fleet-a")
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
			"global_deployment_info{fleet=\"fleet-a\",namespace=\"ns1\"}": {
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "deployment": "dep-1"}, Value: 1},
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "deployment": "dep-2"}, Value: 1},
			},
			"global_deployment_replicas_desired{fleet=\"fleet-a\",namespace=\"ns1\"}": {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "namespace": "ns1", "deployment": "dep-1"}, Value: 3},
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "namespace": "ns1", "deployment": "dep-2"}, Value: 2},
			},
			"global_deployment_replicas_available{fleet=\"fleet-a\",namespace=\"ns1\"}": {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "namespace": "ns1", "deployment": "dep-1"}, Value: 3},
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "namespace": "ns1", "deployment": "dep-2"}, Value: 1},
			},
			"global_deployment_replicas_ready{fleet=\"fleet-a\",namespace=\"ns1\"}": {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "namespace": "ns1", "deployment": "dep-1"}, Value: 3},
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "namespace": "ns1", "deployment": "dep-2"}, Value: 1},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/fleets/fleet-a/namespaces/ns1/deployments", nil)
	req.SetPathValue("fleet", "fleet-a")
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
			"global_statefulset_info{fleet=\"fleet-a\",namespace=\"ns1\"}": {
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "statefulset": "ss-1"}, Value: 1},
			},
			"global_statefulset_replicas_desired{fleet=\"fleet-a\",namespace=\"ns1\"}": {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "namespace": "ns1", "statefulset": "ss-1"}, Value: 3},
			},
			"global_statefulset_replicas_ready{fleet=\"fleet-a\",namespace=\"ns1\"}": {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "namespace": "ns1", "statefulset": "ss-1"}, Value: 3},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/fleets/fleet-a/namespaces/ns1/statefulsets", nil)
	req.SetPathValue("fleet", "fleet-a")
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
			"global_daemonset_info{fleet=\"fleet-a\",namespace=\"ns1\"}": {
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "daemonset": "ds-1"}, Value: 1},
			},
			"global_daemonset_replicas_desired{fleet=\"fleet-a\",namespace=\"ns1\"}": {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "namespace": "ns1", "daemonset": "ds-1"}, Value: 2},
			},
			"global_daemonset_replicas_ready{fleet=\"fleet-a\",namespace=\"ns1\"}": {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "namespace": "ns1", "daemonset": "ds-1"}, Value: 2},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/fleets/fleet-a/namespaces/ns1/daemonsets", nil)
	req.SetPathValue("fleet", "fleet-a")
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
			"global_deployment_info{fleet=\"fleet-a\",namespace=\"ns1\"}": {
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "deployment": "dep-1"}, Value: 1},
			},
			"global_statefulset_info{fleet=\"fleet-a\",namespace=\"ns1\"}": {
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "statefulset": "ss-1"}, Value: 1},
			},
			"global_daemonset_info{fleet=\"fleet-a\",namespace=\"ns1\"}": {
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "daemonset": "ds-1"}, Value: 1},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/fleets/fleet-a/namespaces/ns1/workloads", nil)
	req.SetPathValue("fleet", "fleet-a")
	req.SetPathValue("namespace", "ns1")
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

func TestListPods_IgnoresInactivePhases(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			"global_pod_info{fleet=\"fleet-a\",namespace=\"ns1\"}": {
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "pod": "pod-1", "node": "node-1"}, Value: 1},
			},
			"global_pod_phase{fleet=\"fleet-a\",namespace=\"ns1\"}": {
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "pod": "pod-1", "phase": "Failed"}, Value: 0},
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "pod": "pod-1", "phase": "Pending"}, Value: 0},
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "pod": "pod-1", "phase": "Running"}, Value: 1},
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "pod": "pod-1", "phase": "Succeeded"}, Value: 0},
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "pod": "pod-1", "phase": "Unknown"}, Value: 0},
			},
			"global_pod_restart_count{fleet=\"fleet-a\",namespace=\"ns1\"}": {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "namespace": "ns1", "pod": "pod-1"}, Value: 0},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/fleets/fleet-a/namespaces/ns1/pods", nil)
	req.SetPathValue("fleet", "fleet-a")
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
		InstantResults: map[string][]prometheus.Sample{
			"global_namespace_info{fleet=\"fleet-a\"}":                                  {},
			"global_pod_info{fleet=\"fleet-a\",namespace=\"ns1\"}":                      {},
			"global_pod_phase{fleet=\"fleet-a\",namespace=\"ns1\"}":                     {},
			"global_pod_restart_count{fleet=\"fleet-a\",namespace=\"ns1\"}":             {},
			"global_deployment_info{fleet=\"fleet-a\",namespace=\"ns1\"}":               {},
			"global_deployment_replicas_desired{fleet=\"fleet-a\",namespace=\"ns1\"}":   {},
			"global_deployment_replicas_available{fleet=\"fleet-a\",namespace=\"ns1\"}": {},
			"global_deployment_replicas_ready{fleet=\"fleet-a\",namespace=\"ns1\"}":     {},
			"global_statefulset_info{fleet=\"fleet-a\",namespace=\"ns1\"}":              {},
			"global_statefulset_replicas_desired{fleet=\"fleet-a\",namespace=\"ns1\"}":  {},
			"global_statefulset_replicas_ready{fleet=\"fleet-a\",namespace=\"ns1\"}":    {},
			"global_daemonset_info{fleet=\"fleet-a\",namespace=\"ns1\"}":                {},
			"global_daemonset_replicas_desired{fleet=\"fleet-a\",namespace=\"ns1\"}":    {},
			"global_daemonset_replicas_ready{fleet=\"fleet-a\",namespace=\"ns1\"}":      {},
		},
	}
	h := New(testConfig(), mock)

	testCases := []struct {
		name       string
		path       string
		setup      func(*http.Request)
		call       func(*httptest.ResponseRecorder, *http.Request)
		assertBody func(*testing.T, []byte)
	}{
		{
			name: "namespaces",
			path: "/fleets/fleet-a/namespaces",
			setup: func(req *http.Request) {
				req.SetPathValue("fleet", "fleet-a")
			},
			call: func(rec *httptest.ResponseRecorder, req *http.Request) { h.ListNamespaces(rec, req) },
			assertBody: func(t *testing.T, body []byte) {
				var resp ListNamespacesResponse
				require.NoError(t, json.Unmarshal(body, &resp))
				require.NotNil(t, resp.Items)
				assert.Len(t, resp.Items, 0)
			},
		},
		{
			name: "pods",
			path: "/fleets/fleet-a/namespaces/ns1/pods",
			setup: func(req *http.Request) {
				req.SetPathValue("fleet", "fleet-a")
				req.SetPathValue("namespace", "ns1")
			},
			call: func(rec *httptest.ResponseRecorder, req *http.Request) { h.ListPods(rec, req) },
			assertBody: func(t *testing.T, body []byte) {
				var resp ListPodsResponse
				require.NoError(t, json.Unmarshal(body, &resp))
				require.NotNil(t, resp.Items)
				assert.Len(t, resp.Items, 0)
			},
		},
		{
			name: "deployments",
			path: "/fleets/fleet-a/namespaces/ns1/deployments",
			setup: func(req *http.Request) {
				req.SetPathValue("fleet", "fleet-a")
				req.SetPathValue("namespace", "ns1")
			},
			call: func(rec *httptest.ResponseRecorder, req *http.Request) { h.ListDeployments(rec, req) },
			assertBody: func(t *testing.T, body []byte) {
				var resp ListDeploymentsResponse
				require.NoError(t, json.Unmarshal(body, &resp))
				require.NotNil(t, resp.Items)
				assert.Len(t, resp.Items, 0)
			},
		},
		{
			name: "statefulsets",
			path: "/fleets/fleet-a/namespaces/ns1/statefulsets",
			setup: func(req *http.Request) {
				req.SetPathValue("fleet", "fleet-a")
				req.SetPathValue("namespace", "ns1")
			},
			call: func(rec *httptest.ResponseRecorder, req *http.Request) { h.ListStatefulSets(rec, req) },
			assertBody: func(t *testing.T, body []byte) {
				var resp ListStatefulSetsResponse
				require.NoError(t, json.Unmarshal(body, &resp))
				require.NotNil(t, resp.Items)
				assert.Len(t, resp.Items, 0)
			},
		},
		{
			name: "daemonsets",
			path: "/fleets/fleet-a/namespaces/ns1/daemonsets",
			setup: func(req *http.Request) {
				req.SetPathValue("fleet", "fleet-a")
				req.SetPathValue("namespace", "ns1")
			},
			call: func(rec *httptest.ResponseRecorder, req *http.Request) { h.ListDaemonSets(rec, req) },
			assertBody: func(t *testing.T, body []byte) {
				var resp ListDaemonSetsResponse
				require.NoError(t, json.Unmarshal(body, &resp))
				require.NotNil(t, resp.Items)
				assert.Len(t, resp.Items, 0)
			},
		},
		{
			name: "workloads",
			path: "/fleets/fleet-a/namespaces/ns1/workloads",
			setup: func(req *http.Request) {
				req.SetPathValue("fleet", "fleet-a")
				req.SetPathValue("namespace", "ns1")
			},
			call: func(rec *httptest.ResponseRecorder, req *http.Request) { h.ListWorkloads(rec, req) },
			assertBody: func(t *testing.T, body []byte) {
				var resp ListWorkloadsResponse
				require.NoError(t, json.Unmarshal(body, &resp))
				require.NotNil(t, resp.Items)
				assert.Len(t, resp.Items, 0)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			tc.setup(req)
			rec := httptest.NewRecorder()
			tc.call(rec, req)
			require.Equal(t, http.StatusOK, rec.Code)
			tc.assertBody(t, rec.Body.Bytes())
		})
	}
}

func TestListWorkloads_DeduplicatesByKindClusterNamespaceName(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			"global_deployment_info{fleet=\"fleet-a\",namespace=\"ns1\"}": {
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "deployment": "dep-1"}, Value: 1},
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "deployment": "dep-1"}, Value: 1},
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z2", "cluster": "c2", "namespace": "ns1", "deployment": "dep-1"}, Value: 1},
			},
			"global_statefulset_info{fleet=\"fleet-a\",namespace=\"ns1\"}": {
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "statefulset": "shared"}, Value: 1},
			},
			"global_daemonset_info{fleet=\"fleet-a\",namespace=\"ns1\"}": {
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1", "namespace": "ns1", "daemonset": "shared"}, Value: 1},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/fleets/fleet-a/namespaces/ns1/workloads", nil)
	req.SetPathValue("fleet", "fleet-a")
	req.SetPathValue("namespace", "ns1")
	rec := httptest.NewRecorder()

	h.ListWorkloads(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp ListWorkloadsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Items, 4)

	counts := make(map[string]int)
	for _, item := range resp.Items {
		key := item.Kind + "/" + item.Cluster + "/" + item.Namespace + "/" + item.Name
		counts[key]++
	}

	assert.Equal(t, 1, counts["Deployment/c1/ns1/dep-1"])
	assert.Equal(t, 1, counts["Deployment/c2/ns1/dep-1"])
	assert.Equal(t, 1, counts["StatefulSet/c1/ns1/shared"])
	assert.Equal(t, 1, counts["DaemonSet/c1/ns1/shared"])
}
