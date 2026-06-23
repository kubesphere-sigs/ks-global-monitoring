package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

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

func TestListFleets_ReturnsAllDiscoveredFleets(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			"count by (fleet) (global_fleet_cluster_total)": {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 1},
				{Metric: map[string]string{"fleet": "fleet-b"}, Value: 1},
			},
			"global_fleet_adapter_up": {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 1},
			},
			"global_fleet_adapter_last_successful_collect_timestamp_seconds": {},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/fleets", nil)
	rec := httptest.NewRecorder()

	h.ListFleets(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp ListFleetsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Items, 2)
	assert.Equal(t, "fleet-a", resp.Items[0].Name)
	assert.Equal(t, "fleet-b", resp.Items[1].Name)
}

func TestFleetOverview_ReturnsData(t *testing.T) {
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
	req := httptest.NewRequest(http.MethodGet, "/fleets/fleet-a/overview", nil)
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

func TestNamespaceUsage_RequiresFleet(t *testing.T) {
	mock := &prometheus.MockClient{}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/namespaces/ns1/usage?workspace=ws1", nil)
	req.SetPathValue("namespace", "ns1")
	rec := httptest.NewRecorder()

	h.NamespaceUsage(rec, req)
	require.Equal(t, http.StatusBadRequest, rec.Code)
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
	req := httptest.NewRequest(http.MethodGet, "/rankings?metric=memory&scope=workspace&fleet=fleet-a", nil)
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

func TestMonitoringStatus_ReturnsAllFleets(t *testing.T) {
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
	req := httptest.NewRequest(http.MethodGet, "/status", nil)
	rec := httptest.NewRecorder()

	h.MonitoringStatus(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MonitoringStatusResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Fleets, 2)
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
	req := httptest.NewRequest(http.MethodGet, "/fleets/fleet-a/control-plane?zone=z1&cluster=c1", nil)
	req.SetPathValue("fleet", "fleet-a")
	rec := httptest.NewRecorder()

	h.ControlPlaneOverview(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp ControlPlaneResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, 20.0, resp.APIServer.RequestQPS)
	assert.Contains(t, mock.InstantCalls, "sum(global_apiserver_request_qps{cluster=\"c1\",fleet=\"fleet-a\",zone=\"z1\"})")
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
	req := httptest.NewRequest(http.MethodGet, "/fleets/fleet-a/nodes/n1", nil)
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
	req := httptest.NewRequest(http.MethodGet, "/workspaces/ws1/clusters", nil)
	req.SetPathValue("workspace", "ws1")
	rec := httptest.NewRecorder()

	h.WorkspaceClusterUsage(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp WorkspaceClusterUsageResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Items, 2)
	assert.Equal(t, "ws1", resp.Workspace)

	clusterPhases := make(map[string]map[string]float64)
	for _, item := range resp.Items {
		clusterPhases[item.Cluster] = item.PodPhases
	}
	assert.Equal(t, 8.0, clusterPhases["c1"]["Running"])
	assert.Equal(t, 1.0, clusterPhases["c1"]["Pending"])
	assert.Equal(t, 15.0, clusterPhases["c2"]["Running"])
	assert.Equal(t, 2.0, clusterPhases["c2"]["Failed"])
}
