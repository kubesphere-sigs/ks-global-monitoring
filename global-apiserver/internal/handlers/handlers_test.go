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
	"github.com/Gentleelephant/global-support/global-apiserver/internal/response"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type instantFuncClient struct {
	instant func(ctx context.Context, expr string) ([]prometheus.Sample, error)
}

func (c *instantFuncClient) InstantQuery(ctx context.Context, expr string) ([]prometheus.Sample, error) {
	return c.instant(ctx, expr)
}

func (c *instantFuncClient) InstantQueryAt(ctx context.Context, expr string, ts time.Time) ([]prometheus.Sample, error) {
	return c.instant(ctx, expr)
}

func (c *instantFuncClient) RangeQuery(ctx context.Context, expr string, start, end time.Time, step time.Duration) ([]prometheus.Series, error) {
	return nil, nil
}

func (c *instantFuncClient) LabelValues(ctx context.Context, label string, matches []string, start, end time.Time) ([]string, error) {
	return nil, nil
}

func (c *instantFuncClient) Series(ctx context.Context, matches []string, start, end time.Time) ([]map[string]string, error) {
	return nil, nil
}

func testConfig() *config.Config {
	return &config.Config{
		APIPrefix:     "/kapis/global-monitoring.kubesphere.io/v1alpha1",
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
			"sum by (fleet) (global_fleet_cluster_total)": {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 3},
				{Metric: map[string]string{"fleet": "fleet-b"}, Value: 2},
			},
			"count by (fleet) (global_namespace_info)": {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 12},
				{Metric: map[string]string{"fleet": "fleet-b"}, Value: 8},
			},
			"count by (fleet) (count by (fleet, workspace) (global_workspace_namespace_total))": {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 4},
				{Metric: map[string]string{"fleet": "fleet-b"}, Value: 2},
			},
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
	assert.Equal(t, 3.0, resp.Items[0].ClusterTotal)
	assert.Equal(t, 12.0, resp.Items[0].NamespaceTotal)
	assert.Equal(t, 4.0, resp.Items[0].WorkspaceTotal)
	assert.Equal(t, "fleet-b", resp.Items[1].Name)
	assert.Equal(t, 2.0, resp.Items[1].ClusterTotal)
	assert.Equal(t, 8.0, resp.Items[1].NamespaceTotal)
	assert.Equal(t, 2.0, resp.Items[1].WorkspaceTotal)
	assert.Equal(t, 2, resp.Total)
	assert.Equal(t, 1, resp.Page)
	assert.Equal(t, 1, resp.TotalPages)
	assert.Contains(t, mock.InstantCalls, "sum by (fleet) (global_fleet_cluster_total)")
	assert.Contains(t, mock.InstantCalls, "count by (fleet) (global_namespace_info)")
	assert.Contains(t, mock.InstantCalls, "count by (fleet) (count by (fleet, workspace) (global_workspace_namespace_total))")
}

func TestListFleets_ReportsDiscoveryQueryError(t *testing.T) {
	mock := &prometheus.MockClient{InstantErr: fmt.Errorf("prometheus unavailable")}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/fleets", nil)
	rec := httptest.NewRecorder()

	h.ListFleets(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp ListFleetsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, response.StatusAdapterFailure, resp.Status)
	assert.Contains(t, resp.Message, "prometheus unavailable")
	assert.Empty(t, resp.Items)
	assert.Equal(t, 0, resp.Total)
	assert.Equal(t, 1, resp.Page)
	assert.Equal(t, 0, resp.TotalPages)
}
func TestListFleets_PaginatesResults(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			"count by (fleet) (global_fleet_cluster_total)": {
				{Metric: map[string]string{"fleet": "fleet-c"}, Value: 1},
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 1},
				{Metric: map[string]string{"fleet": "fleet-b"}, Value: 1},
			},
			"global_fleet_adapter_up": {},
			"global_fleet_adapter_last_successful_collect_timestamp_seconds":                    {},
			"sum by (fleet) (global_fleet_cluster_total)":                                       {},
			"count by (fleet) (global_namespace_info)":                                          {},
			"count by (fleet) (count by (fleet, workspace) (global_workspace_namespace_total))": {},
		},
	}
	h := New(testConfig(), mock)

	// Page 1 with limit=2 returns the first two fleets (name-sorted) and full totals.
	req := httptest.NewRequest(http.MethodGet, "/fleets?limit=2&page=1", nil)
	rec := httptest.NewRecorder()
	h.ListFleets(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var first ListFleetsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &first))
	require.Len(t, first.Items, 2)
	assert.Equal(t, "fleet-a", first.Items[0].Name)
	assert.Equal(t, "fleet-b", first.Items[1].Name)
	assert.Equal(t, 3, first.Total)
	assert.Equal(t, 1, first.Page)
	assert.Equal(t, 2, first.TotalPages)

	// Page 2 returns the remaining fleet.
	req = httptest.NewRequest(http.MethodGet, "/fleets?limit=2&page=2", nil)
	rec = httptest.NewRecorder()
	h.ListFleets(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var second ListFleetsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &second))
	require.Len(t, second.Items, 1)
	assert.Equal(t, "fleet-c", second.Items[0].Name)
	assert.Equal(t, 3, second.Total)
	assert.Equal(t, 2, second.Page)
	assert.Equal(t, 2, second.TotalPages)
}

func TestOverview_FiltersBySelectedFleets(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			`sum(global_fleet_cpu_usage_cores{fleet=~"fleet-a|fleet-b"})`:        {{Value: 1}},
			`sum(global_fleet_cpu_capacity_cores{fleet=~"fleet-a|fleet-b"})`:     {{Value: 2}},
			`sum(global_fleet_memory_usage_bytes{fleet=~"fleet-a|fleet-b"})`:     {{Value: 3}},
			`sum(global_fleet_memory_capacity_bytes{fleet=~"fleet-a|fleet-b"})`:  {{Value: 4}},
			`sum(global_fleet_storage_usage_bytes{fleet=~"fleet-a|fleet-b"})`:    {{Value: 5}},
			`sum(global_fleet_storage_capacity_bytes{fleet=~"fleet-a|fleet-b"})`: {{Value: 6}},
			`sum(global_fleet_node_total{fleet=~"fleet-a|fleet-b"})`:             {{Value: 7}},
			`sum(global_fleet_node_ready_total{fleet=~"fleet-a|fleet-b"})`:       {{Value: 8}},
			`sum(global_fleet_cluster_total{fleet=~"fleet-a|fleet-b"})`:          {{Value: 9}},
			`count(global_namespace_info{fleet=~"fleet-a|fleet-b"})`:             {{Value: 12}},
			`sum(global_cluster_pod_total{fleet=~"fleet-a|fleet-b"})`:            {{Value: 10}},
			`sum(global_cluster_running_pod_total{fleet=~"fleet-a|fleet-b"})`:    {{Value: 11}},
			`count(global_deployment_info{fleet=~"fleet-a|fleet-b"})`:            {{Value: 13}},
			`count(global_statefulset_info{fleet=~"fleet-a|fleet-b"})`:           {{Value: 14}},
			`count(global_daemonset_info{fleet=~"fleet-a|fleet-b"})`:             {{Value: 15}},
			`count(global_job_info{fleet=~"fleet-a|fleet-b"})`:                   {{Value: 16}},
			`count(global_cronjob_info{fleet=~"fleet-a|fleet-b"})`:               {{Value: 17}},
			`count(global_pvc_info{fleet=~"fleet-a|fleet-b"})`:                   {{Value: 18}},
			`count(global_service_info{fleet=~"fleet-a|fleet-b"})`:               {{Value: 19}},
			`count(global_ingress_info{fleet=~"fleet-a|fleet-b"})`:               {{Value: 20}},
			`sum(global_pod_phase{fleet=~"fleet-a|fleet-b"}) by (phase)`: {
				{Metric: map[string]string{"phase": "Running"}, Value: 8},
			},
			`sum by (fleet) (global_fleet_cpu_usage_cores{fleet=~"fleet-a|fleet-b"})`: {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 1},
				{Metric: map[string]string{"fleet": "fleet-b"}, Value: 0},
			},
			`sum by (fleet) (global_fleet_cpu_capacity_cores{fleet=~"fleet-a|fleet-b"})`: {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 2},
				{Metric: map[string]string{"fleet": "fleet-b"}, Value: 0},
			},
			`sum by (fleet) (global_fleet_memory_usage_bytes{fleet=~"fleet-a|fleet-b"})`: {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 3},
				{Metric: map[string]string{"fleet": "fleet-b"}, Value: 0},
			},
			`sum by (fleet) (global_fleet_memory_capacity_bytes{fleet=~"fleet-a|fleet-b"})`: {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 4},
				{Metric: map[string]string{"fleet": "fleet-b"}, Value: 0},
			},
			`sum by (fleet) (global_fleet_storage_usage_bytes{fleet=~"fleet-a|fleet-b"})`: {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 5},
				{Metric: map[string]string{"fleet": "fleet-b"}, Value: 0},
			},
			`sum by (fleet) (global_fleet_storage_capacity_bytes{fleet=~"fleet-a|fleet-b"})`: {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 6},
				{Metric: map[string]string{"fleet": "fleet-b"}, Value: 0},
			},
			`sum by (fleet) (global_fleet_node_total{fleet=~"fleet-a|fleet-b"})`: {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 7},
				{Metric: map[string]string{"fleet": "fleet-b"}, Value: 0},
			},
			`sum by (fleet) (global_fleet_node_ready_total{fleet=~"fleet-a|fleet-b"})`: {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 8},
				{Metric: map[string]string{"fleet": "fleet-b"}, Value: 0},
			},
			`sum by (fleet) (global_fleet_cluster_total{fleet=~"fleet-a|fleet-b"})`: {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 9},
				{Metric: map[string]string{"fleet": "fleet-b"}, Value: 0},
			},
			`count by (fleet) (global_namespace_info{fleet=~"fleet-a|fleet-b"})`: {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 12},
				{Metric: map[string]string{"fleet": "fleet-b"}, Value: 0},
			},
			`sum by (fleet) (global_cluster_pod_total{fleet=~"fleet-a|fleet-b"})`: {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 10},
				{Metric: map[string]string{"fleet": "fleet-b"}, Value: 0},
			},
			`sum by (fleet) (global_cluster_running_pod_total{fleet=~"fleet-a|fleet-b"})`: {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 11},
				{Metric: map[string]string{"fleet": "fleet-b"}, Value: 0},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/overview?fleets=fleet-a,fleet-b", nil)
	rec := httptest.NewRecorder()

	h.GlobalOverview(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp FleetOverviewResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, 1.0, resp.CPUUsageCores)
	assert.Equal(t, 12.0, resp.NamespaceTotal)
	assert.Contains(t, mock.InstantCalls, `sum(global_fleet_cpu_usage_cores{fleet=~"fleet-a|fleet-b"})`)
	require.Len(t, resp.Fleets, 2)
	assert.Equal(t, "fleet-a", resp.Fleets[0].Name)
	assert.Equal(t, 1.0, resp.Fleets[0].CPUUsageCores)
	assert.Equal(t, "fleet-b", resp.Fleets[1].Name)
}

func TestRankings_AggregatesWorkspacesBeforeSorting(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			`sum by (fleet,workspace) (global_workspace_memory_used_bytes{fleet="fleet-a"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws-a"}, Value: 30},
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws-b"}, Value: 20},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/rankings?metric=memory&scope=workspace&fleets=fleet-a", nil)
	rec := httptest.NewRecorder()

	h.Rankings(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp RankingsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Items, 2)
	assert.Equal(t, "ws-a", resp.Items[0].Name)
	assert.Equal(t, 30.0, resp.Items[0].Value)
	assert.Equal(t, []string{`sum by (fleet,workspace) (global_workspace_memory_used_bytes{fleet="fleet-a"})`}, mock.InstantCalls)
}

func TestRankings_SupportsUsagePercent(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			`(sum by (fleet,cluster) (global_cluster_cpu_usage_cores{fleet="fleet-a"}) / sum by (fleet,cluster) (global_cluster_cpu_capacity_cores{fleet="fleet-a"}))`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1"}, Value: 40},
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c2"}, Value: 70},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/rankings?metric=cpu_usage_percent&scope=cluster&regions=fleet-a&limit=1", nil)
	rec := httptest.NewRecorder()

	h.Rankings(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp RankingsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Items, 1)
	assert.Equal(t, "c2", resp.Items[0].Name)
	assert.Equal(t, 70.0, resp.Items[0].Value)
	assert.Equal(t, "%", resp.Items[0].Unit)
	assert.Equal(t, []string{`(sum by (fleet,cluster) (global_cluster_cpu_usage_cores{fleet="fleet-a"}) / sum by (fleet,cluster) (global_cluster_cpu_capacity_cores{fleet="fleet-a"}))`}, mock.InstantCalls)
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

func TestControlPlaneOverview_FiltersByCluster(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			`sum(global_etcd_up{cluster="c1",fleet="fleet-a"})`:                                       {{Value: 1}},
			`sum(global_etcd_has_leader{cluster="c1",fleet="fleet-a"})`:                               {{Value: 1}},
			`avg(global_etcd_backend_commit_duration_seconds_p99{cluster="c1",fleet="fleet-a"})`:      {{Value: 0.02}},
			`sum(global_etcd_request_failures_rate{cluster="c1",fleet="fleet-a"})`:                    {{Value: 0}},
			`sum(global_apiserver_request_qps{cluster="c1",fleet="fleet-a"})`:                         {{Value: 20}},
			`avg(global_apiserver_request_duration_seconds_p99{cluster="c1",fleet="fleet-a"})`:        {{Value: 0.03}},
			`sum(global_apiserver_request_errors_rate{cluster="c1",fleet="fleet-a"})`:                 {{Value: 0}},
			`sum(global_scheduler_schedule_attempts_rate{cluster="c1",fleet="fleet-a"})`:              {{Value: 10}},
			`avg(global_scheduler_e2e_scheduling_duration_seconds_p99{cluster="c1",fleet="fleet-a"})`: {{Value: 0.04}},
			`sum(global_scheduler_schedule_failures_rate{cluster="c1",fleet="fleet-a"})`:              {{Value: 1}},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/control-plane?fleets=fleet-a&clusters=c1", nil)
	rec := httptest.NewRecorder()

	h.ControlPlaneOverview(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp ControlPlaneResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, 20.0, resp.APIServer.RequestQPS)
	assert.Contains(t, mock.InstantCalls, `sum(global_apiserver_request_qps{cluster="c1",fleet="fleet-a"})`)
}

func TestListNodes_UsesQuerySelectors(t *testing.T) {
	client := &instantFuncClient{
		instant: func(ctx context.Context, expr string) ([]prometheus.Sample, error) {
			switch expr {
			case `sum by (fleet, cluster, node, node_role) (global_node_cpu_usage_cores{cluster="c1",fleet="fleet-a",node="n1"})`:
				return []prometheus.Sample{{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "node": "n1", "node_role": "worker"}, Value: 1.5}}, nil
			case `sum by (fleet, cluster, node, node_role) (global_node_cpu_allocatable_cores{cluster="c1",fleet="fleet-a",node="n1"})`:
				return []prometheus.Sample{{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "node": "n1", "node_role": "worker"}, Value: 4}}, nil
			case `sum by (fleet, cluster, node, node_role) (global_node_memory_usage_bytes{cluster="c1",fleet="fleet-a",node="n1"})`:
				return []prometheus.Sample{{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "node": "n1", "node_role": "worker"}, Value: 100}}, nil
			case `sum by (fleet, cluster, node, node_role) (global_node_memory_allocatable_bytes{cluster="c1",fleet="fleet-a",node="n1"})`:
				return []prometheus.Sample{{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "node": "n1", "node_role": "worker"}, Value: 200}}, nil
			case `sum by (fleet, cluster, node, node_role) (global_node_pod_total{cluster="c1",fleet="fleet-a",node="n1"})`:
				return []prometheus.Sample{{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "node": "n1", "node_role": "worker"}, Value: 10}}, nil
			case `sum by (fleet, cluster, node, node_role) (global_node_pod_capacity{cluster="c1",fleet="fleet-a",node="n1"})`:
				return []prometheus.Sample{{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "node": "n1", "node_role": "worker"}, Value: 110}}, nil
			case `sum by (fleet, cluster, node, node_role) (global_node_ready{cluster="c1",fleet="fleet-a",node="n1"})`:
				return []prometheus.Sample{{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "node": "n1", "node_role": "worker"}, Value: 1}}, nil
			default:
				return nil, fmt.Errorf("unexpected query: %s", expr)
			}
		},
	}
	h := New(testConfig(), client)
	req := httptest.NewRequest(http.MethodGet, "/nodes?fleets=fleet-a&clusters=c1&nodes=n1", nil)
	rec := httptest.NewRecorder()

	h.ListNodes(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp ListNodesResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Items, 1)
	assert.Equal(t, "c1", resp.Items[0].Cluster)
	assert.Equal(t, []string{"worker"}, resp.Items[0].NodeRoles)
	assert.True(t, resp.Items[0].Ready)
	assert.Equal(t, 1.5, resp.Items[0].CPUUsageCores)
}

func TestListNodes_AggregatesMultipleRoles(t *testing.T) {
	client := &instantFuncClient{
		instant: func(ctx context.Context, expr string) ([]prometheus.Sample, error) {
			switch expr {
			case `sum by (fleet, cluster, node, node_role) (global_node_cpu_usage_cores{cluster="c1",fleet="fleet-a",node="n1"})`:
				return []prometheus.Sample{
					{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "node": "n1", "node_role": "control-plane"}, Value: 1.5},
					{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "node": "n1", "node_role": "worker"}, Value: 1.5},
				}, nil
			case `sum by (fleet, cluster, node, node_role) (global_node_cpu_allocatable_cores{cluster="c1",fleet="fleet-a",node="n1"})`:
				return []prometheus.Sample{
					{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "node": "n1", "node_role": "control-plane"}, Value: 4},
					{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "node": "n1", "node_role": "worker"}, Value: 4},
				}, nil
			case `sum by (fleet, cluster, node, node_role) (global_node_memory_usage_bytes{cluster="c1",fleet="fleet-a",node="n1"})`:
				return []prometheus.Sample{
					{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "node": "n1", "node_role": "control-plane"}, Value: 100},
					{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "node": "n1", "node_role": "worker"}, Value: 100},
				}, nil
			case `sum by (fleet, cluster, node, node_role) (global_node_memory_allocatable_bytes{cluster="c1",fleet="fleet-a",node="n1"})`:
				return []prometheus.Sample{
					{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "node": "n1", "node_role": "control-plane"}, Value: 200},
					{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "node": "n1", "node_role": "worker"}, Value: 200},
				}, nil
			case `sum by (fleet, cluster, node, node_role) (global_node_pod_total{cluster="c1",fleet="fleet-a",node="n1"})`:
				return []prometheus.Sample{
					{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "node": "n1", "node_role": "control-plane"}, Value: 10},
					{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "node": "n1", "node_role": "worker"}, Value: 10},
				}, nil
			case `sum by (fleet, cluster, node, node_role) (global_node_pod_capacity{cluster="c1",fleet="fleet-a",node="n1"})`:
				return []prometheus.Sample{
					{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "node": "n1", "node_role": "control-plane"}, Value: 110},
					{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "node": "n1", "node_role": "worker"}, Value: 110},
				}, nil
			case `sum by (fleet, cluster, node, node_role) (global_node_ready{cluster="c1",fleet="fleet-a",node="n1"})`:
				return []prometheus.Sample{
					{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "node": "n1", "node_role": "control-plane"}, Value: 1},
					{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "node": "n1", "node_role": "worker"}, Value: 1},
				}, nil
			default:
				return nil, fmt.Errorf("unexpected query: %s", expr)
			}
		},
	}
	h := New(testConfig(), client)
	req := httptest.NewRequest(http.MethodGet, "/nodes?fleets=fleet-a&clusters=c1&nodes=n1", nil)
	rec := httptest.NewRecorder()

	h.ListNodes(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp ListNodesResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Items, 1)
	assert.Equal(t, []string{"control-plane", "worker"}, resp.Items[0].NodeRoles)
	assert.Equal(t, 1.5, resp.Items[0].CPUUsageCores)
}

func TestListClusters_ReturnsRequestsLimitsAndDisk(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			`sum by (fleet, cluster) (global_cluster_cpu_usage_cores{fleet="fleet-a"})`:       {{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1"}, Value: 2}},
			`sum by (fleet, cluster) (global_cluster_cpu_requests_cores{fleet="fleet-a"})`:    {{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1"}, Value: 4}},
			`sum by (fleet, cluster) (global_cluster_cpu_limits_cores{fleet="fleet-a"})`:      {{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1"}, Value: 6}},
			`sum by (fleet, cluster) (global_cluster_cpu_capacity_cores{fleet="fleet-a"})`:    {{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1"}, Value: 8}},
			`sum by (fleet, cluster) (global_cluster_memory_usage_bytes{fleet="fleet-a"})`:    {{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1"}, Value: 10}},
			`sum by (fleet, cluster) (global_cluster_memory_requests_bytes{fleet="fleet-a"})`: {{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1"}, Value: 20}},
			`sum by (fleet, cluster) (global_cluster_memory_limits_bytes{fleet="fleet-a"})`:   {{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1"}, Value: 40}},
			`sum by (fleet, cluster) (global_cluster_memory_capacity_bytes{fleet="fleet-a"})`: {{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1"}, Value: 80}},
			`sum by (fleet, cluster) (global_cluster_disk_used_bytes{fleet="fleet-a"})`:       {{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1"}, Value: 25}},
			`sum by (fleet, cluster) (global_cluster_disk_capacity_bytes{fleet="fleet-a"})`:   {{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1"}, Value: 100}},
			`sum by (fleet, cluster) (global_cluster_node_total{fleet="fleet-a"})`:            {{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1"}, Value: 3}},
			`sum by (fleet, cluster) (global_cluster_node_ready_total{fleet="fleet-a"})`:      {{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1"}, Value: 3}},
			`sum by (fleet, cluster) (global_cluster_pod_total{fleet="fleet-a"})`:             {{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1"}, Value: 50}},
			`sum by (fleet, cluster) (global_cluster_pod_capacity{fleet="fleet-a"})`:          {{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1"}, Value: 100}},
			`sum by (fleet, cluster) (global_cluster_running_pod_total{fleet="fleet-a"})`:     {{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1"}, Value: 45}},
			`sum by (fleet, cluster) (global_cluster_workload_total{fleet="fleet-a"})`:        {{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1"}, Value: 7}},
			`sum by (fleet, cluster, phase) (global_pod_phase{fleet="fleet-a"})`:              {{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "phase": "Running"}, Value: 45}},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/clusters?fleets=fleet-a", nil)
	rec := httptest.NewRecorder()

	h.ListClusters(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp ListClustersResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Items, 1)
	assert.Equal(t, 50.0, resp.Items[0].PodTotal)
	assert.Equal(t, 0.5, resp.Items[0].CPURequestPercent)
	assert.Equal(t, 0.75, resp.Items[0].CPULimitPercent)
	assert.Equal(t, 0.25, resp.Items[0].DiskUsagePercent)
	assert.Equal(t, 0.5, resp.Items[0].PodUsagePercent)
}

func TestOverviewTimeseries_ReturnsAggregateCPUsageRate(t *testing.T) {
	step := 5 * time.Minute
	end := time.Now().Truncate(time.Second)
	start := end.Add(-time.Hour)

	mock := &prometheus.MockClient{
		RangeResults: map[string][]prometheus.Series{
			fmt.Sprintf("sum(global_fleet_cpu_usage_cores) / sum(global_fleet_cpu_capacity_cores)|%s|%s|%s", start.Format(time.RFC3339), end.Format(time.RFC3339), step): {
				{
					Metric: map[string]string{},
					Points: []prometheus.Point{
						{Timestamp: start, Value: 25.0},
						{Timestamp: start.Add(step), Value: 30.0},
					},
				},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/overview/timeseries?metric=cpu_usage_rate&time_range=1h&step=5m", nil)
	rec := httptest.NewRecorder()

	h.OverviewTimeseries(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp OverviewTimeseriesResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, "cpu_usage_rate", resp.Metric)
	assert.Equal(t, "ratio", resp.Unit)
	require.Len(t, resp.Series.Points, 2)
	assert.Equal(t, 25.0, resp.Series.Points[0].Value)
	assert.Equal(t, 30.0, resp.Series.Points[1].Value)
}

func TestOverviewTimeseries_FiltersBySelectedFleets(t *testing.T) {
	step := 5 * time.Minute
	end := time.Now().Truncate(time.Second)
	start := end.Add(-time.Hour)

	mock := &prometheus.MockClient{
		RangeResults: map[string][]prometheus.Series{
			fmt.Sprintf("sum(global_fleet_cpu_usage_cores{fleet=~\"fleet-a|fleet-b\"}) / sum(global_fleet_cpu_capacity_cores{fleet=~\"fleet-a|fleet-b\"})|%s|%s|%s", start.Format(time.RFC3339), end.Format(time.RFC3339), step): {
				{
					Metric: map[string]string{"fleet": "fleet-a"},
					Points: []prometheus.Point{
						{Timestamp: start, Value: 50.0},
					},
				},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/overview/timeseries?metric=cpu_usage_rate&fleets=fleet-a,fleet-b&time_range=1h&step=5m", nil)
	rec := httptest.NewRecorder()

	h.OverviewTimeseries(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	require.Len(t, mock.RangeCalls, 1)
	assert.Contains(t, mock.RangeCalls[0], `fleet=~"fleet-a|fleet-b"`)
}

func TestListWorkspaces_ReturnsGroupedUsage(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			`sum by (fleet, workspace) (global_workspace_cpu_used_cores{workspaces?="never"})`: {},
			`sum by (fleet, workspace) (global_workspace_cpu_used_cores{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws1"}, Value: 1.5},
			},
			`sum by (fleet, workspace) (global_workspace_cpu_requests_cores{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws1"}, Value: 2.5},
			},
			`sum by (fleet, workspace) (global_workspace_cpu_limits_cores{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws1"}, Value: 5},
			},
			`sum by (fleet, workspace) (global_workspace_memory_used_bytes{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws1"}, Value: 1000},
			},
			`sum by (fleet, workspace) (global_workspace_memory_requests_bytes{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws1"}, Value: 2000},
			},
			`sum by (fleet, workspace) (global_workspace_memory_limits_bytes{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws1"}, Value: 4000},
			},
			`sum by (fleet, workspace) (global_workspace_pvc_requested_bytes{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws1"}, Value: 3000},
			},
			`sum by (fleet, workspace) (global_workspace_pvc_used_bytes{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws1"}, Value: 1500},
			},
			`sum by (fleet, workspace) (global_workspace_pod_total{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws1"}, Value: 10},
			},
			`sum by (fleet, workspace) (global_workspace_running_pod_total{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws1"}, Value: 9},
			},
			`sum by (fleet, workspace) (global_workspace_workload_total{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws1"}, Value: 5},
			},
			`sum by (fleet, workspace) (global_workspace_namespace_total{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws1"}, Value: 2},
			},
			`sum by (fleet, workspace) (global_workspace_deployment_total{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws1"}, Value: 3},
			},
			`sum by (fleet, workspace) (global_workspace_statefulset_total{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws1"}, Value: 1},
			},
			`sum by (fleet, workspace) (global_workspace_daemonset_total{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws1"}, Value: 1},
			},
			`sum by (fleet, workspace) (global_workspace_job_total{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws1"}, Value: 7},
			},
			`sum by (fleet, workspace) (global_workspace_cronjob_total{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws1"}, Value: 2},
			},
			`sum by (fleet, workspace) (global_workspace_service_total{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws1"}, Value: 4},
			},
			`sum by (fleet, workspace) (global_workspace_ingress_total{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws1"}, Value: 6},
			},
			`sum by (fleet, workspace, phase) (global_pod_phase{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws1", "phase": "Running"}, Value: 8},
			},
			`sum by (fleet, workspace, resource) (global_workspace_resourcequota_hard{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws1", "resource": "requests.cpu"}, Value: 10},
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws1", "resource": "requests.storage"}, Value: 0},
			},
			`sum by (fleet, workspace, resource) (global_workspace_resourcequota_used{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws1", "resource": "requests.cpu"}, Value: 4},
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws1", "resource": "requests.storage"}, Value: 100},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/workspaces?workspaces=ws1", nil)
	rec := httptest.NewRecorder()

	h.ListWorkspaces(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp ListWorkspacesResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Items, 1)
	assert.Equal(t, "ws1", resp.Items[0].Workspace)
	assert.Equal(t, 8.0, resp.Items[0].PodPhases["Running"])
	assert.Equal(t, 2.5, resp.Items[0].CPURequestsCores)
	assert.Equal(t, 5.0, resp.Items[0].CPULimitsCores)
	assert.Equal(t, 2000.0, resp.Items[0].MemoryRequestsBytes)
	assert.Equal(t, 4000.0, resp.Items[0].MemoryLimitsBytes)
	assert.Equal(t, 1500.0, resp.Items[0].StorageUsedBytes)
	assert.Equal(t, 3000.0, resp.Items[0].PVCRequestedBytes)
	assert.Equal(t, 1500.0, resp.Items[0].PVCUsedBytes)
	assert.Equal(t, 3.0, resp.Items[0].DeploymentTotal)
	assert.Equal(t, 1.0, resp.Items[0].StatefulSetTotal)
	assert.Equal(t, 1.0, resp.Items[0].DaemonSetTotal)
	assert.Equal(t, 7.0, resp.Items[0].JobTotal)
	assert.Equal(t, 2.0, resp.Items[0].CronJobTotal)
	assert.Equal(t, 4.0, resp.Items[0].ServiceTotal)
	assert.Equal(t, 6.0, resp.Items[0].RouteTotal)
	require.NotNil(t, resp.Items[0].Quota)
	assert.Equal(t, 4.0, resp.Items[0].Quota["requests.cpu"].Used)
	assert.Equal(t, 10.0, resp.Items[0].Quota["requests.cpu"].Hard)
	require.NotNil(t, resp.Items[0].Quota["requests.cpu"].UsagePercent)
	assert.Equal(t, 0.4, *resp.Items[0].Quota["requests.cpu"].UsagePercent)
	assert.Nil(t, resp.Items[0].Quota["requests.storage"].UsagePercent)
}

func TestWorkspaceOverview_ReturnsOnePagePayload(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			`count by (fleet, cluster) (global_namespace_info{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "host"}, Value: 2},
				{Metric: map[string]string{"fleet": "fleet-b", "cluster": "c1"}, Value: 3},
			},
			`sum(global_workspace_deployment_total{workspace="ws1"})`:      {{Value: 10}},
			`sum(global_workspace_statefulset_total{workspace="ws1"})`:     {{Value: 2}},
			`sum(global_workspace_daemonset_total{workspace="ws1"})`:       {{Value: 1}},
			`sum(global_workspace_job_total{workspace="ws1"})`:             {{Value: 7}},
			`sum(global_workspace_cronjob_total{workspace="ws1"})`:         {{Value: 3}},
			`sum(global_workspace_service_total{workspace="ws1"})`:         {{Value: 11}},
			`sum(global_workspace_ingress_total{workspace="ws1"})`:         {{Value: 4}},
			`sum(global_workspace_pvc_total{workspace="ws1"})`:             {{Value: 6}},
			`sum(global_workspace_pod_total{workspace="ws1"})`:             {{Value: 30}},
			`sum(global_workspace_workload_total{workspace="ws1"})`:        {{Value: 13}},
			`sum(global_workspace_cpu_used_cores{workspace="ws1"})`:        {{Value: 3.8}},
			`sum(global_workspace_cpu_requests_cores{workspace="ws1"})`:    {{Value: 24}},
			`sum(global_workspace_cpu_limits_cores{workspace="ws1"})`:      {{Value: 48}},
			`sum(global_workspace_memory_used_bytes{workspace="ws1"})`:     {{Value: 1000}},
			`sum(global_workspace_memory_requests_bytes{workspace="ws1"})`: {{Value: 2000}},
			`sum(global_workspace_memory_limits_bytes{workspace="ws1"})`:   {{Value: 4000}},
			`sum(global_workspace_pvc_used_bytes{workspace="ws1"})`:        {{Value: 3000}},
			`sum(global_workspace_pvc_requested_bytes{workspace="ws1"})`:   {{Value: 6000}},
			`sum by (phase) (global_pod_phase{workspace="ws1"})`: {
				{Metric: map[string]string{"phase": "Running"}, Value: 25},
				{Metric: map[string]string{"phase": "Pending"}, Value: 5},
			},
			`sum by (qos_class) (global_pod_qos_class{workspace="ws1"})`: {
				{Metric: map[string]string{"qos_class": "Burstable"}, Value: 20},
				{Metric: map[string]string{"qos_class": "BestEffort"}, Value: 10},
			},
			`sum by (fleet, cluster) (global_workspace_cpu_used_cores{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "host"}, Value: 1.8},
				{Metric: map[string]string{"fleet": "fleet-b", "cluster": "c1"}, Value: 2},
			},
			`sum by (fleet, cluster) (global_workspace_memory_used_bytes{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "host"}, Value: 400},
				{Metric: map[string]string{"fleet": "fleet-b", "cluster": "c1"}, Value: 600},
			},
			`sum by (fleet, cluster) (global_workspace_pvc_used_bytes{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "host"}, Value: 1000},
				{Metric: map[string]string{"fleet": "fleet-b", "cluster": "c1"}, Value: 2000},
			},
			`sum by (fleet, cluster) (global_workspace_pod_total{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "host"}, Value: 12},
				{Metric: map[string]string{"fleet": "fleet-b", "cluster": "c1"}, Value: 18},
			},
			`sum by (fleet, cluster, qos_class) (global_pod_qos_class{workspace="ws1"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "host", "qos_class": "Burstable"}, Value: 8},
				{Metric: map[string]string{"fleet": "fleet-b", "cluster": "c1", "qos_class": "BestEffort"}, Value: 10},
			},
			`sum by (resource) (global_workspace_resourcequota_hard{workspace="ws1"})`: {
				{Metric: map[string]string{"resource": "requests.cpu"}, Value: 11},
				{Metric: map[string]string{"resource": "requests.storage"}, Value: 0},
			},
			`sum by (resource) (global_workspace_resourcequota_used{workspace="ws1"})`: {
				{Metric: map[string]string{"resource": "requests.cpu"}, Value: 4.4},
				{Metric: map[string]string{"resource": "requests.storage"}, Value: 139586437120},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/workspace-overview?workspace=ws1", nil)
	rec := httptest.NewRecorder()

	h.WorkspaceOverview(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp WorkspaceOverviewResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, "ws1", resp.Workspace)
	assert.Equal(t, 2, resp.Topology.FleetTotal)
	assert.Equal(t, 2, resp.Topology.ClusterTotal)
	assert.Equal(t, 5.0, resp.Topology.NamespaceTotal)
	assert.Equal(t, 6.0, resp.ResourceStats.PVCTotal)
	assert.Equal(t, 30.0, resp.ResourceStats.PodTotal)
	assert.Equal(t, 3.8, resp.ResourceUsage.CPU.UsedCores)
	assert.Equal(t, 25.0, resp.PodStatus.Phases["Running"])
	assert.Equal(t, 20.0, resp.PodQOS["Burstable"])
	require.Len(t, resp.Clusters, 2)
	assert.Equal(t, "fleet-a", resp.Clusters[0].Fleet)
	assert.Equal(t, 8.0, resp.Clusters[0].PodQOS["Burstable"])
	assert.Equal(t, "fleet-b", resp.Clusters[1].Fleet)
	assert.Equal(t, 10.0, resp.Clusters[1].PodQOS["BestEffort"])
	require.NotNil(t, resp.Quota)
	assert.Equal(t, 4.4, resp.Quota["requests.cpu"].Used)
	assert.Equal(t, 11.0, resp.Quota["requests.cpu"].Hard)
	require.NotNil(t, resp.Quota["requests.cpu"].UsagePercent)
	assert.Equal(t, 0.4, *resp.Quota["requests.cpu"].UsagePercent)
	assert.Nil(t, resp.Quota["requests.storage"].UsagePercent)
	assert.Contains(t, mock.InstantCalls, `sum by (qos_class) (global_pod_qos_class{workspace="ws1"})`)
}

func TestWorkspaceOverview_RequiresWorkspace(t *testing.T) {
	h := New(testConfig(), &prometheus.MockClient{})
	req := httptest.NewRequest(http.MethodGet, "/workspace-overview", nil)
	rec := httptest.NewRecorder()

	h.WorkspaceOverview(rec, req)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}
