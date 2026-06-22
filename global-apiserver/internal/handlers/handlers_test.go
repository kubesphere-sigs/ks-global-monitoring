package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/auth"
	"github.com/Gentleelephant/global-support/global-apiserver/internal/config"
	"github.com/Gentleelephant/global-support/global-apiserver/internal/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type instantFuncClient struct {
	instant func(ctx context.Context, expr string) ([]prometheus.Sample, error)
}

func (c *instantFuncClient) InstantQuery(ctx context.Context, expr string) ([]prometheus.Sample, error) {
	return c.instant(ctx, expr)
}

func (c *instantFuncClient) RangeQuery(ctx context.Context, expr string, start, end time.Time, step time.Duration) ([]prometheus.Series, error) {
	return nil, nil
}

func testConfig() *config.Config {
	return &config.Config{
		APIPrefix:     "/kapis/global-monitoring/v1alpha1",
		PrometheusURL: "http://prom:9090",
	}
}

func requestWithUser(method, path string, user *auth.User) *http.Request {
	req := httptest.NewRequest(method, path, nil)
	if user != nil {
		req = req.WithContext(auth.WithUser(req.Context(), user))
	}
	return req
}

func TestListFleets_FiltersByVisibility(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			"count by (fleet) (global_fleet_cluster_total)": {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 1},
				{Metric: map[string]string{"fleet": "fleet-b"}, Value: 1},
			},
			"global_fleet_adapter_up": {},
			"global_fleet_adapter_last_successful_collect_timestamp_seconds": {},
		},
	}
	h := New(testConfig(), mock)
	user := &auth.User{Name: "alice", VisibleFleets: []string{"fleet-a"}}
	req := requestWithUser(http.MethodGet, "/fleets", user)
	rec := httptest.NewRecorder()

	h.ListFleets(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp ListFleetsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Items, 1)
	assert.Equal(t, "fleet-a", resp.Items[0].Name)
}

func TestListFleets_NoVisibleFleets(t *testing.T) {
	mock := &prometheus.MockClient{}
	h := New(testConfig(), mock)
	user := &auth.User{Name: "alice", VisibleFleets: []string{}}
	req := requestWithUser(http.MethodGet, "/fleets", user)
	rec := httptest.NewRecorder()

	h.ListFleets(rec, req)
	require.Equal(t, http.StatusForbidden, rec.Code)
}

func TestFleetOverview_DeniesInvisibleFleet(t *testing.T) {
	mock := &prometheus.MockClient{}
	h := New(testConfig(), mock)
	user := &auth.User{Name: "alice", VisibleFleets: []string{"fleet-a"}}
	req := requestWithUser(http.MethodGet, "/fleets/fleet-b/overview", user)
	req.SetPathValue("fleet", "fleet-b")
	rec := httptest.NewRecorder()

	h.FleetOverview(rec, req)
	require.Equal(t, http.StatusForbidden, rec.Code)
}

func TestFleetOverview_ReturnsDataForVisibleFleet(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			"sum(global_fleet_cpu_usage_cores{fleet=\"fleet-a\"})":        {{Value: 1}},
			"sum(global_fleet_cpu_capacity_cores{fleet=\"fleet-a\"})":     {{Value: 2}},
			"sum(global_fleet_memory_usage_bytes{fleet=\"fleet-a\"})":     {{Value: 3}},
			"sum(global_fleet_memory_capacity_bytes{fleet=\"fleet-a\"})":  {{Value: 4}},
			"sum(global_fleet_storage_usage_bytes{fleet=\"fleet-a\"})":    {{Value: 5}},
			"sum(global_fleet_storage_capacity_bytes{fleet=\"fleet-a\"})": {{Value: 6}},
			"sum(global_fleet_node_total{fleet=\"fleet-a\"})":             {{Value: 7}},
			"sum(global_fleet_node_ready_total{fleet=\"fleet-a\"})":       {{Value: 8}},
			"sum(global_fleet_cluster_total{fleet=\"fleet-a\"})":          {{Value: 9}},
			"count(global_namespace_info{fleet=\"fleet-a\"})":             {{Value: 12}},
			"sum(global_cluster_pod_total{fleet=\"fleet-a\"})":            {{Value: 10}},
			"sum(global_cluster_running_pod_total{fleet=\"fleet-a\"})":    {{Value: 11}},
			"count(global_deployment_info{fleet=\"fleet-a\"})":            {{Value: 13}},
			"count(global_statefulset_info{fleet=\"fleet-a\"})":           {{Value: 14}},
			"count(global_daemonset_info{fleet=\"fleet-a\"})":             {{Value: 15}},
			"count(global_job_info{fleet=\"fleet-a\"})":                   {{Value: 16}},
			"count(global_cronjob_info{fleet=\"fleet-a\"})":               {{Value: 17}},
			"count(global_pvc_info{fleet=\"fleet-a\"})":                   {{Value: 18}},
			"count(global_service_info{fleet=\"fleet-a\"})":               {{Value: 19}},
			"count(global_ingress_info{fleet=\"fleet-a\"})":               {{Value: 20}},
			"sum(global_pod_phase{fleet=\"fleet-a\"}) by (phase)": {
				{Metric: map[string]string{"phase": "Running"}, Value: 8},
				{Metric: map[string]string{"phase": "Pending"}, Value: 2},
				{Metric: map[string]string{"phase": "Failed"}, Value: 1},
			},
		},
	}
	h := New(testConfig(), mock)
	user := &auth.User{Name: "alice", VisibleFleets: []string{"fleet-a"}}
	req := requestWithUser(http.MethodGet, "/fleets/fleet-a/overview", user)
	req.SetPathValue("fleet", "fleet-a")
	rec := httptest.NewRecorder()

	h.FleetOverview(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp FleetOverviewResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, 1.0, resp.CPUUsageCores)
	assert.Equal(t, 12.0, resp.NamespaceTotal)
	assert.Equal(t, 11.0, resp.RunningPodTotal)
	assert.Equal(t, 13.0, resp.DeploymentTotal)
	assert.Equal(t, 14.0, resp.StatefulSetTotal)
	assert.Equal(t, 15.0, resp.DaemonSetTotal)
	assert.Equal(t, 16.0, resp.JobTotal)
	assert.Equal(t, 17.0, resp.CronJobTotal)
	assert.Equal(t, 18.0, resp.PVCTotal)
	assert.Equal(t, 19.0, resp.ServiceTotal)
	assert.Equal(t, 20.0, resp.RouteTotal)
	assert.Equal(t, 8.0, resp.PodPhases["Running"])
	assert.Equal(t, 2.0, resp.PodPhases["Pending"])
	assert.Equal(t, 1.0, resp.PodPhases["Failed"])
}

func TestWorkspaceUsage_DeniesInvisibleWorkspace(t *testing.T) {
	mock := &prometheus.MockClient{}
	h := New(testConfig(), mock)
	user := &auth.User{Name: "alice", VisibleWorkspaces: []string{"ws1"}}
	req := requestWithUser(http.MethodGet, "/workspaces/ws2/usage", user)
	req.SetPathValue("workspace", "ws2")
	rec := httptest.NewRecorder()

	h.WorkspaceUsage(rec, req)
	require.Equal(t, http.StatusForbidden, rec.Code)
}

func TestNamespaceUsage_RequiresFleet(t *testing.T) {
	mock := &prometheus.MockClient{}
	h := New(testConfig(), mock)
	user := &auth.User{Name: "alice", VisibleFleets: []string{"fleet-a"}, VisibleWorkspaces: []string{"ws1"}, VisibleNamespaces: map[string][]string{"ws1": {"ns1"}}}
	req := requestWithUser(http.MethodGet, "/namespaces/ns1/usage?workspace=ws1", user)
	req.SetPathValue("namespace", "ns1")
	rec := httptest.NewRecorder()

	h.NamespaceUsage(rec, req)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestNamespaceUsage_DeniesInvisibleNamespace(t *testing.T) {
	mock := &prometheus.MockClient{}
	h := New(testConfig(), mock)
	user := &auth.User{Name: "alice", VisibleFleets: []string{"fleet-a"}, VisibleWorkspaces: []string{"ws1"}, VisibleNamespaces: map[string][]string{"ws1": {"ns1"}}}
	req := requestWithUser(http.MethodGet, "/namespaces/ns2/usage?workspace=ws1&fleet=fleet-a", user)
	req.SetPathValue("namespace", "ns2")
	rec := httptest.NewRecorder()

	h.NamespaceUsage(rec, req)
	require.Equal(t, http.StatusForbidden, rec.Code)
}

func TestRankings_FiltersWorkspacesByVisibility(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			"sum by (fleet,workspace) (global_workspace_cpu_used_cores)": {
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws1"}, Value: 10},
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws2"}, Value: 20},
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws3"}, Value: 30},
			},
		},
	}
	h := New(testConfig(), mock)
	user := &auth.User{Name: "alice", VisibleFleets: []string{"fleet-a"}, VisibleWorkspaces: []string{"ws1", "ws3"}}
	req := requestWithUser(http.MethodGet, "/rankings?metric=cpu&scope=workspace", user)
	rec := httptest.NewRecorder()

	h.Rankings(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp RankingsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Items, 2)
	assert.Equal(t, "ws3", resp.Items[0].Name)
	assert.Equal(t, "ws1", resp.Items[1].Name)
}

func TestRankings_AggregatesWorkspacesBeforeSorting(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			"sum by (fleet,workspace) (global_workspace_memory_used_bytes{fleet=\"fleet-a\"})": {
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws-a"}, Value: 30},
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws-b"}, Value: 20},
			},
		},
	}
	h := New(testConfig(), mock)
	user := &auth.User{Name: "alice", VisibleFleets: []string{"fleet-a"}, VisibleWorkspaces: []string{"ws-a", "ws-b"}}
	req := requestWithUser(http.MethodGet, "/rankings?metric=memory&scope=workspace&fleet=fleet-a", user)
	rec := httptest.NewRecorder()

	h.Rankings(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp RankingsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Items, 2)
	assert.Equal(t, "ws-a", resp.Items[0].Name)
	assert.Equal(t, 30.0, resp.Items[0].Value)
	assert.Equal(t, []string{"sum by (fleet,workspace) (global_workspace_memory_used_bytes{fleet=\"fleet-a\"})"}, mock.InstantCalls)
}

func TestRankings_DeniesInvisibleFleet(t *testing.T) {
	mock := &prometheus.MockClient{}
	h := New(testConfig(), mock)
	user := &auth.User{Name: "alice", VisibleFleets: []string{"fleet-a"}}
	req := requestWithUser(http.MethodGet, "/rankings?metric=cpu&scope=cluster&fleet=fleet-b", user)
	rec := httptest.NewRecorder()

	h.Rankings(rec, req)
	require.Equal(t, http.StatusForbidden, rec.Code)
}

func TestRankings_FiltersClustersByFleetVisibility(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			"sum by (fleet,zone,cluster) (global_cluster_cpu_usage_cores)": {
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1"}, Value: 10},
				{Metric: map[string]string{"fleet": "fleet-b", "zone": "z2", "cluster": "c2"}, Value: 30},
			},
		},
	}
	h := New(testConfig(), mock)
	user := &auth.User{Name: "alice", VisibleFleets: []string{"fleet-a"}}
	req := requestWithUser(http.MethodGet, "/rankings?metric=cpu&scope=cluster", user)
	rec := httptest.NewRecorder()

	h.Rankings(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp RankingsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Items, 1)
	assert.Equal(t, "c1", resp.Items[0].Name)
	assert.Equal(t, "fleet-a", resp.Items[0].Fleet)
	assert.Equal(t, "z1", resp.Items[0].Zone)
}

func TestMonitoringStatus_FiltersFleetsByVisibility(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			"prometheus_build_info": {{Value: 1}},
			"count by (fleet) (global_fleet_cluster_total)": {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 1},
				{Metric: map[string]string{"fleet": "fleet-b"}, Value: 1},
			},
		},
	}
	h := New(testConfig(), mock)
	user := &auth.User{Name: "alice", VisibleFleets: []string{"fleet-a"}}
	req := requestWithUser(http.MethodGet, "/status", user)
	rec := httptest.NewRecorder()

	h.MonitoringStatus(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MonitoringStatusResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Fleets, 1)
	assert.Equal(t, "fleet-a", resp.Fleets[0].Name)
}

func TestControlPlaneOverview_FiltersByZoneAndCluster(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			"sum(global_etcd_up{cluster=\"c1\",fleet=\"fleet-a\",zone=\"z1\"})":                                       {{Value: 1}},
			"sum(global_etcd_has_leader{cluster=\"c1\",fleet=\"fleet-a\",zone=\"z1\"})":                               {{Value: 1}},
			"avg(global_etcd_backend_commit_duration_seconds_p99{cluster=\"c1\",fleet=\"fleet-a\",zone=\"z1\"})":      {{Value: 0.02}},
			"sum(global_etcd_request_failures_total{cluster=\"c1\",fleet=\"fleet-a\",zone=\"z1\"})":                   {{Value: 0}},
			"sum(global_apiserver_request_qps{cluster=\"c1\",fleet=\"fleet-a\",zone=\"z1\"})":                         {{Value: 20}},
			"avg(global_apiserver_request_duration_seconds_p99{cluster=\"c1\",fleet=\"fleet-a\",zone=\"z1\"})":        {{Value: 0.03}},
			"sum(global_apiserver_request_errors_total{cluster=\"c1\",fleet=\"fleet-a\",zone=\"z1\"})":                {{Value: 0}},
			"sum(global_scheduler_schedule_attempts_total{cluster=\"c1\",fleet=\"fleet-a\",zone=\"z1\"})":             {{Value: 10}},
			"avg(global_scheduler_e2e_scheduling_duration_seconds_p99{cluster=\"c1\",fleet=\"fleet-a\",zone=\"z1\"})": {{Value: 0.04}},
			"sum(global_scheduler_schedule_failures_total{cluster=\"c1\",fleet=\"fleet-a\",zone=\"z1\"})":             {{Value: 1}},
		},
	}
	h := New(testConfig(), mock)
	user := &auth.User{Name: "alice", VisibleFleets: []string{"fleet-a"}}
	req := requestWithUser(http.MethodGet, "/fleets/fleet-a/control-plane?zone=z1&cluster=c1", user)
	req.SetPathValue("fleet", "fleet-a")
	rec := httptest.NewRecorder()

	h.ControlPlaneOverview(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp ControlPlaneResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, 20.0, resp.APIServer.RequestQPS)
	assert.Contains(t, mock.InstantCalls, "sum(global_apiserver_request_qps{cluster=\"c1\",fleet=\"fleet-a\",zone=\"z1\"})")
}

func TestControlPlaneOverview_ReturnsDataForVisibleFleet(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			fmt.Sprintf("sum(global_etcd_up{fleet=\"fleet-a\"})"):                                       {{Value: 1}},
			fmt.Sprintf("sum(global_etcd_has_leader{fleet=\"fleet-a\"})"):                               {{Value: 1}},
			fmt.Sprintf("avg(global_etcd_backend_commit_duration_seconds_p99{fleet=\"fleet-a\"})"):      {{Value: 0.01}},
			fmt.Sprintf("sum(global_etcd_request_failures_total{fleet=\"fleet-a\"})"):                   {{Value: 0}},
			fmt.Sprintf("sum(global_apiserver_request_qps{fleet=\"fleet-a\"})"):                         {{Value: 100}},
			fmt.Sprintf("avg(global_apiserver_request_duration_seconds_p99{fleet=\"fleet-a\"})"):        {{Value: 0.05}},
			fmt.Sprintf("sum(global_apiserver_request_errors_total{fleet=\"fleet-a\"})"):                {{Value: 0}},
			fmt.Sprintf("sum(global_scheduler_schedule_attempts_total{fleet=\"fleet-a\"})"):             {{Value: 50}},
			fmt.Sprintf("avg(global_scheduler_e2e_scheduling_duration_seconds_p99{fleet=\"fleet-a\"})"): {{Value: 0.1}},
			fmt.Sprintf("sum(global_scheduler_schedule_failures_total{fleet=\"fleet-a\"})"):             {{Value: 1}},
		},
	}
	h := New(testConfig(), mock)
	user := &auth.User{Name: "alice", VisibleFleets: []string{"fleet-a"}}
	req := requestWithUser(http.MethodGet, "/fleets/fleet-a/control-plane", user)
	req.SetPathValue("fleet", "fleet-a")
	rec := httptest.NewRecorder()

	h.ControlPlaneOverview(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp ControlPlaneResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, 1.0, resp.Etcd.Up)
	assert.Equal(t, 100.0, resp.APIServer.RequestQPS)
}

func TestNodeSummary_PreservesClusterAndZoneMetadata(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			`sum by (cluster,zone,node_role) (global_node_ready{cluster="c1",fleet="fleet-a",node="n1"})`: {
				{Metric: map[string]string{"cluster": "c1", "zone": "z1", "node_role": "worker"}, Value: 1},
			},
			`sum(global_node_cpu_usage_cores{cluster="c1",fleet="fleet-a",node="n1"})`:          {{Value: 1.5}},
			`sum(global_node_cpu_allocatable_cores{cluster="c1",fleet="fleet-a",node="n1"})`:    {{Value: 4}},
			`sum(global_node_memory_usage_bytes{cluster="c1",fleet="fleet-a",node="n1"})`:       {{Value: 100}},
			`sum(global_node_memory_allocatable_bytes{cluster="c1",fleet="fleet-a",node="n1"})`: {{Value: 200}},
			`sum(global_node_pod_total{cluster="c1",fleet="fleet-a",node="n1"})`:                {{Value: 10}},
			`sum(global_node_pod_capacity{cluster="c1",fleet="fleet-a",node="n1"})`:             {{Value: 110}},
			`sum(global_node_ready{cluster="c1",fleet="fleet-a",node="n1"})`:                    {{Value: 1}},
		},
	}
	h := New(testConfig(), mock)
	user := &auth.User{Name: "alice", VisibleFleets: []string{"fleet-a"}}
	req := requestWithUser(http.MethodGet, "/fleets/fleet-a/nodes/n1?cluster=c1", user)
	req.SetPathValue("fleet", "fleet-a")
	req.SetPathValue("node", "n1")
	rec := httptest.NewRecorder()

	h.NodeSummary(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp NodeSummaryResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, "c1", resp.Cluster)
	assert.Equal(t, "z1", resp.Zone)
	assert.Equal(t, "worker", resp.NodeRole)
	assert.True(t, resp.Ready)
	assert.Equal(t, 1.5, resp.CPUUsageCores)
}

func TestNodeSummary_DoesNotFailWhenMetadataFallbackSucceeds(t *testing.T) {
	client := &instantFuncClient{
		instant: func(ctx context.Context, expr string) ([]prometheus.Sample, error) {
			switch expr {
			case `sum by (cluster,zone,node_role) (global_node_ready{fleet="fleet-a",node="n1"})`:
				return nil, assert.AnError
			case `sum by (cluster,zone,node_role) (global_node_cpu_usage_cores{fleet="fleet-a",node="n1"})`:
				return []prometheus.Sample{{Metric: map[string]string{"cluster": "c1", "zone": "z1", "node_role": "worker"}, Value: 1.5}}, nil
			case `sum(global_node_cpu_usage_cores{fleet="fleet-a",node="n1"})`:
				return []prometheus.Sample{{Value: 1.5}}, nil
			case `sum(global_node_cpu_allocatable_cores{fleet="fleet-a",node="n1"})`:
				return []prometheus.Sample{{Value: 4}}, nil
			case `sum(global_node_memory_usage_bytes{fleet="fleet-a",node="n1"})`:
				return []prometheus.Sample{{Value: 100}}, nil
			case `sum(global_node_memory_allocatable_bytes{fleet="fleet-a",node="n1"})`:
				return []prometheus.Sample{{Value: 200}}, nil
			case `sum(global_node_pod_total{fleet="fleet-a",node="n1"})`:
				return []prometheus.Sample{{Value: 10}}, nil
			case `sum(global_node_pod_capacity{fleet="fleet-a",node="n1"})`:
				return []prometheus.Sample{{Value: 110}}, nil
			case `sum(global_node_ready{fleet="fleet-a",node="n1"})`:
				return []prometheus.Sample{{Value: 1}}, nil
			default:
				return nil, fmt.Errorf("unexpected query: %s", expr)
			}
		},
	}
	h := New(testConfig(), client)
	user := &auth.User{Name: "alice", VisibleFleets: []string{"fleet-a"}}
	req := requestWithUser(http.MethodGet, "/fleets/fleet-a/nodes/n1", user)
	req.SetPathValue("fleet", "fleet-a")
	req.SetPathValue("node", "n1")
	rec := httptest.NewRecorder()

	h.NodeSummary(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp NodeSummaryResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, "healthy", string(resp.Status))
	assert.Equal(t, "c1", resp.Cluster)
	assert.Equal(t, "z1", resp.Zone)
	assert.Equal(t, "worker", resp.NodeRole)
	assert.True(t, resp.Ready)
	assert.Equal(t, 1.5, resp.CPUUsageCores)
}

func TestWorkspaceClusterUsage_ReturnsPerClusterBreakdown(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			`sum by (fleet, zone, cluster) (global_workspace_cpu_used_cores{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1"}, Value: 1.5},
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c2"}, Value: 2.5},
			},
			`sum by (fleet, zone, cluster) (global_workspace_memory_used_bytes{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1"}, Value: 1000},
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c2"}, Value: 2000},
			},
			`sum by (fleet, zone, cluster) (global_workspace_storage_used_bytes{workspace="ws1"})`: {},
			`sum by (fleet, zone, cluster) (global_workspace_pod_total{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1"}, Value: 10},
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c2"}, Value: 20},
			},
			`sum by (fleet, zone, cluster) (global_workspace_running_pod_total{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1"}, Value: 9},
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c2"}, Value: 18},
			},
			`sum by (fleet, zone, cluster) (global_workspace_workload_total{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1"}, Value: 5},
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c2"}, Value: 8},
			},
			`sum by (fleet, zone, cluster) (global_workspace_namespace_total{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1"}, Value: 2},
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c2"}, Value: 3},
			},
			`sum by (fleet, zone, cluster, phase) (global_pod_phase{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1", "phase": "Running"}, Value: 8},
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1", "phase": "Pending"}, Value: 1},
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c2", "phase": "Running"}, Value: 15},
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c2", "phase": "Failed"}, Value: 2},
			},
		},
	}
	h := New(testConfig(), mock)
	user := &auth.User{Name: "alice", VisibleFleets: []string{"fleet-a"}, VisibleWorkspaces: []string{"ws1"}}
	req := requestWithUser(http.MethodGet, "/workspaces/ws1/clusters", user)
	req.SetPathValue("workspace", "ws1")
	rec := httptest.NewRecorder()

	h.WorkspaceClusterUsage(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp WorkspaceClusterUsageResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Items, 2)
	assert.Equal(t, "ws1", resp.Workspace)

	clusterNames := []string{resp.Items[0].Cluster, resp.Items[1].Cluster}

	clusterPhases := make(map[string]map[string]float64)
	for _, item := range resp.Items {
		clusterPhases[item.Cluster] = item.PodPhases
	}
	assert.Equal(t, 8.0, clusterPhases["c1"]["Running"])
	assert.Equal(t, 1.0, clusterPhases["c1"]["Pending"])
	assert.Equal(t, 15.0, clusterPhases["c2"]["Running"])
	assert.Equal(t, 2.0, clusterPhases["c2"]["Failed"])
	assert.Contains(t, clusterNames, "c1")
	assert.Contains(t, clusterNames, "c2")
}

func TestWorkspaceClusterUsage_DeniesInvisibleWorkspace(t *testing.T) {
	mock := &prometheus.MockClient{}
	h := New(testConfig(), mock)
	user := &auth.User{Name: "alice", VisibleWorkspaces: []string{"ws1"}}
	req := requestWithUser(http.MethodGet, "/workspaces/ws2/clusters", user)
	req.SetPathValue("workspace", "ws2")
	rec := httptest.NewRecorder()

	h.WorkspaceClusterUsage(rec, req)
	require.Equal(t, http.StatusForbidden, rec.Code)
}

func TestWorkspaceClusterUsage_FiltersByFleet(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			`sum by (fleet, zone, cluster) (global_workspace_cpu_used_cores{fleet="fleet-a",workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1"}, Value: 1},
			},
			`sum by (fleet, zone, cluster) (global_workspace_memory_used_bytes{fleet="fleet-a",workspace="ws1"})`:  {},
			`sum by (fleet, zone, cluster) (global_workspace_storage_used_bytes{fleet="fleet-a",workspace="ws1"})`: {},
			`sum by (fleet, zone, cluster) (global_workspace_pod_total{fleet="fleet-a",workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1"}, Value: 5},
			},
			`sum by (fleet, zone, cluster) (global_workspace_running_pod_total{fleet="fleet-a",workspace="ws1"})`: {},
			`sum by (fleet, zone, cluster) (global_workspace_workload_total{fleet="fleet-a",workspace="ws1"})`:    {},
			`sum by (fleet, zone, cluster) (global_workspace_namespace_total{fleet="fleet-a",workspace="ws1"})`:   {},
			`sum by (fleet, zone, cluster, phase) (global_pod_phase{fleet="fleet-a",workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1", "phase": "Running"}, Value: 3},
			},
		},
	}
	h := New(testConfig(), mock)
	user := &auth.User{Name: "alice", VisibleFleets: []string{"fleet-a", "fleet-b"}, VisibleWorkspaces: []string{"ws1"}}
	req := requestWithUser(http.MethodGet, "/workspaces/ws1/clusters?fleet=fleet-a", user)
	req.SetPathValue("workspace", "ws1")
	rec := httptest.NewRecorder()

	h.WorkspaceClusterUsage(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp WorkspaceClusterUsageResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Items, 1)
	assert.Equal(t, "fleet-a", resp.Items[0].Fleet)
	assert.Equal(t, "c1", resp.Items[0].Cluster)
}
