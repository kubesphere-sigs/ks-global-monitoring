package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClusterMetrics_FiltersSortsAndPagesNamedMetrics(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			`sum by (fleet, cluster) (global_cluster_cpu_usage_cores{fleet="fleet-a"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1"}, Value: 1},
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c2"}, Value: 3},
			},
			`sum by (fleet, cluster) (global_cluster_memory_usage_bytes{fleet="fleet-a"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1"}, Value: 10},
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c2"}, Value: 30},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/cluster_metrics?fleets=fleet-a&metrics_filter=cluster_cpu_usage_cores|cluster_memory_usage_bytes&sort_metric=cluster_cpu_usage_cores&limit=1", nil)
	rec := httptest.NewRecorder()

	h.ClusterMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MetricsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Results, 2)
	assert.Equal(t, 2, resp.TotalItems)
	assert.Equal(t, 2, resp.TotalPages)
	require.Len(t, resp.Results[0].Data.Result, 1)
	assert.Equal(t, "c2", resp.Results[0].Data.Result[0].Metric["cluster"])
	assert.ElementsMatch(t, []string{
		`sum by (fleet, cluster) (global_cluster_cpu_usage_cores{fleet="fleet-a"})`,
		`sum by (fleet, cluster) (global_cluster_memory_usage_bytes{fleet="fleet-a"})`,
	}, mock.InstantCalls)
}

func TestPlatformMetrics_WorkspaceWorkloadTypeCounts(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			`sum(global_workspace_namespace_total{workspace="ws-a"})`:   {{Metric: map[string]string{}, Value: 6}},
			`sum(global_workspace_deployment_total{workspace="ws-a"})`:  {{Metric: map[string]string{}, Value: 10}},
			`sum(global_workspace_statefulset_total{workspace="ws-a"})`: {{Metric: map[string]string{}, Value: 4}},
			`sum(global_workspace_daemonset_total{workspace="ws-a"})`:   {{Metric: map[string]string{}, Value: 3}},
			`sum(global_workspace_job_total{workspace="ws-a"})`:         {{Metric: map[string]string{}, Value: 8}},
			`sum(global_workspace_service_total{workspace="ws-a"})`:     {{Metric: map[string]string{}, Value: 25}},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet,
		"/platform_metrics?workspaces=ws-a&metrics_filter=platform_workspace_deployment_total|platform_workspace_statefulset_total|platform_workspace_daemonset_total|platform_workspace_job_total|platform_workspace_service_total|platform_workspace_namespace_total",
		nil,
	)
	rec := httptest.NewRecorder()

	h.PlatformMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MetricsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Results, 6)

	assert.Equal(t, "platform_workspace_namespace_total", resp.Results[0].MetricName)
	assert.Equal(t, "6", resp.Results[0].Data.Result[0].Value[1])

	assert.Equal(t, "platform_workspace_deployment_total", resp.Results[1].MetricName)
	assert.Equal(t, "10", resp.Results[1].Data.Result[0].Value[1])

	assert.Equal(t, "platform_workspace_statefulset_total", resp.Results[2].MetricName)
	assert.Equal(t, "4", resp.Results[2].Data.Result[0].Value[1])

	assert.Equal(t, "platform_workspace_daemonset_total", resp.Results[3].MetricName)
	assert.Equal(t, "3", resp.Results[3].Data.Result[0].Value[1])

	assert.Equal(t, "platform_workspace_job_total", resp.Results[4].MetricName)
	assert.Equal(t, "8", resp.Results[4].Data.Result[0].Value[1])

	assert.Equal(t, "platform_workspace_service_total", resp.Results[5].MetricName)
	assert.Equal(t, "25", resp.Results[5].Data.Result[0].Value[1])
}

func TestPlatformMetrics_AutoRoutesPodTotalToWorkspaceSource(t *testing.T) {
	expr := `sum(global_workspace_pod_total{workspace="ws-a"})`
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			expr: {{Metric: map[string]string{}, Value: 42}},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/platform_metrics?workspaces=ws-a&metrics_filter=platform_pod_total", nil)
	rec := httptest.NewRecorder()

	h.PlatformMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MetricsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Results, 1)
	assert.Equal(t, "platform_pod_total", resp.Results[0].MetricName)
	assert.Empty(t, resp.Results[0].Error)
	require.Len(t, resp.Results[0].Data.Result, 1)
	assert.Equal(t, "42", resp.Results[0].Data.Result[0].Value[1])
	assert.Equal(t, []string{expr}, mock.InstantCalls)
}

func TestPlatformMetrics_AutoRoutesRunningPodTotalToWorkspaceSource(t *testing.T) {
	expr := `sum(global_workspace_running_pod_total{workspace="ws-a"})`
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			expr: {{Metric: map[string]string{}, Value: 15}},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/platform_metrics?workspaces=ws-a&metrics_filter=platform_running_pod_total", nil)
	rec := httptest.NewRecorder()

	h.PlatformMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MetricsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Results, 1)
	assert.Equal(t, "platform_running_pod_total", resp.Results[0].MetricName)
	assert.Empty(t, resp.Results[0].Error)
	require.Len(t, resp.Results[0].Data.Result, 1)
	assert.Equal(t, "15", resp.Results[0].Data.Result[0].Value[1])
	assert.Equal(t, []string{expr}, mock.InstantCalls)
}

func TestPlatformMetrics_AutoRoutesWorkloadTotalToWorkspaceSource(t *testing.T) {
	expr := `sum(global_workspace_workload_total{workspace="ws-a"})`
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			expr: {{Metric: map[string]string{}, Value: 7}},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/platform_metrics?workspaces=ws-a&metrics_filter=platform_workload_total", nil)
	rec := httptest.NewRecorder()

	h.PlatformMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MetricsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Results, 1)
	assert.Equal(t, "platform_workload_total", resp.Results[0].MetricName)
	assert.Empty(t, resp.Results[0].Error)
	require.Len(t, resp.Results[0].Data.Result, 1)
	assert.Equal(t, "7", resp.Results[0].Data.Result[0].Value[1])
	assert.Equal(t, []string{expr}, mock.InstantCalls)
}

func TestPlatformMetrics_KeepsClusterPodTotalWithoutWorkspaceFilter(t *testing.T) {
	expr := `sum(global_cluster_pod_total)`
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			expr: {{Metric: map[string]string{}, Value: 100}},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/platform_metrics?metrics_filter=platform_pod_total", nil)
	rec := httptest.NewRecorder()

	h.PlatformMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MetricsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Results, 1)
	assert.Equal(t, "platform_pod_total", resp.Results[0].MetricName)
	assert.Empty(t, resp.Results[0].Error)
	require.Len(t, resp.Results[0].Data.Result, 1)
	assert.Equal(t, "100", resp.Results[0].Data.Result[0].Value[1])
	assert.Equal(t, []string{expr}, mock.InstantCalls)
}

func TestPlatformMetrics_NamespaceOnlyFilterStillRejectedForCountMetrics(t *testing.T) {
	expr := `sum(global_namespace_cpu_used_cores{namespace="ns1"})`
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			expr: {{Metric: map[string]string{}, Value: 5}},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/platform_metrics?namespaces=ns1&metrics_filter=platform_pod_total|platform_namespace_cpu_used_cores", nil)
	rec := httptest.NewRecorder()

	h.PlatformMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MetricsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Results, 2)
	assert.Equal(t, "platform_pod_total", resp.Results[0].MetricName)
	assert.Contains(t, resp.Results[0].Error, "does not support workspace or namespace selectors")
	assert.Equal(t, "platform_namespace_cpu_used_cores", resp.Results[1].MetricName)
	assert.Empty(t, resp.Results[1].Error)
	// Only the successful metric issues a PromQL query
	assert.Equal(t, []string{expr}, mock.InstantCalls)
}

func TestClusterMetrics_SupportsUsagePercentTemplates(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			`(sum by (fleet, cluster) (global_cluster_cpu_usage_cores{fleet="fleet-a"}) / sum by (fleet, cluster) (global_cluster_cpu_capacity_cores{fleet="fleet-a"}))`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1"}, Value: 50},
			},
			`(sum by (fleet, cluster) (global_cluster_memory_usage_bytes{fleet="fleet-a"}) / sum by (fleet, cluster) (global_cluster_memory_capacity_bytes{fleet="fleet-a"}))`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1"}, Value: 75},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/cluster_metrics?fleets=fleet-a&metrics_filter=cluster_cpu_usage_percent|cluster_memory_usage_percent&sort_metric=cluster_cpu_usage_percent", nil)
	rec := httptest.NewRecorder()

	h.ClusterMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MetricsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Results, 2)
	assert.Equal(t, "cluster_cpu_usage_percent", resp.Results[0].MetricName)
	assert.Equal(t, "50", resp.Results[0].Data.Result[0].Value[1])
	assert.ElementsMatch(t, []string{
		`(sum by (fleet, cluster) (global_cluster_cpu_usage_cores{fleet="fleet-a"}) / sum by (fleet, cluster) (global_cluster_cpu_capacity_cores{fleet="fleet-a"}))`,
		`(sum by (fleet, cluster) (global_cluster_memory_usage_bytes{fleet="fleet-a"}) / sum by (fleet, cluster) (global_cluster_memory_capacity_bytes{fleet="fleet-a"}))`,
	}, mock.InstantCalls)
}

func TestPlatformMetrics_RangeQueryAggregatesPhysicalCPUPercent(t *testing.T) {
	start := time.Unix(1000, 0)
	end := time.Unix(1600, 0)
	expr := `(sum(global_cluster_cpu_usage_cores{cluster="host",fleet="fleet-a"}) / sum(global_cluster_cpu_capacity_cores{cluster="host",fleet="fleet-a"}))`
	mock := &prometheus.MockClient{
		RangeResults: map[string][]prometheus.Series{
			expr + `|` + start.Format(time.RFC3339) + `|` + end.Format(time.RFC3339) + `|1m0s`: {
				{
					Metric: map[string]string{},
					Points: []prometheus.Point{
						{Timestamp: start, Value: 40},
						{Timestamp: end, Value: 50},
					},
				},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/platform_metrics?fleets=fleet-a&clusters=host&metrics_filter=platform_cpu_usage_percent&start=1000&end=1600&step=1m", nil)
	rec := httptest.NewRecorder()

	h.PlatformMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MetricsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Results, 1)
	assert.Equal(t, "platform_cpu_usage_percent", resp.Results[0].MetricName)
	assert.Equal(t, "matrix", resp.Results[0].Data.ResultType)
	require.Len(t, resp.Results[0].Data.Result, 1)
	assert.Len(t, resp.Results[0].Data.Result[0].Values, 2)
	assert.Equal(t, []string{expr}, mock.RangeCalls)
}

func TestPlatformMetrics_RejectsPhysicalMetricsForBusinessScopeAndKeepsOtherResults(t *testing.T) {
	expr := `sum(global_namespace_cpu_used_cores{workspace="ws-a"})`
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			expr: {
				{Metric: map[string]string{}, Value: 3},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/platform_metrics?workspaces=ws-a&metrics_filter=platform_cpu_usage_percent|platform_namespace_cpu_used_cores", nil)
	rec := httptest.NewRecorder()

	h.PlatformMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MetricsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Results, 2)
	assert.Equal(t, "platform_cpu_usage_percent", resp.Results[0].MetricName)
	assert.Contains(t, resp.Results[0].Error, "does not support workspace or namespace selectors")
	assert.Equal(t, "platform_namespace_cpu_used_cores", resp.Results[1].MetricName)
	require.Len(t, resp.Results[1].Data.Result, 1)
	assert.Equal(t, "3", resp.Results[1].Data.Result[0].Value[1])
	assert.Equal(t, []string{expr}, mock.InstantCalls)
}

func TestPlatformMetrics_WorkspaceSelectorUsesWorkspaceBusinessMetrics(t *testing.T) {
	expr := `(sum(global_workspace_cpu_used_cores{workspace="ws-a"}) / sum(global_workspace_cpu_requests_cores{workspace="ws-a"}))`
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			expr: {
				{Metric: map[string]string{}, Value: 25},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/platform_metrics?workspaces=ws-a&metrics_filter=platform_workspace_cpu_requests_usage_percent", nil)
	rec := httptest.NewRecorder()

	h.PlatformMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MetricsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Results, 1)
	assert.Equal(t, "platform_workspace_cpu_requests_usage_percent", resp.Results[0].MetricName)
	assert.Equal(t, "25", resp.Results[0].Data.Result[0].Value[1])
	assert.Equal(t, []string{expr}, mock.InstantCalls)
}

func TestPlatformMetrics_WorkspaceAggregationTemplates(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			`sum(global_workspace_cpu_used_cores{workspace="ws-a"})`: {
				{Metric: map[string]string{}, Value: 1},
			},
			`sum(global_workspace_cpu_limits_cores{workspace="ws-a"})`: {
				{Metric: map[string]string{}, Value: 2},
			},
			`sum(global_workspace_memory_used_bytes{workspace="ws-a"})`: {
				{Metric: map[string]string{}, Value: 3},
			},
			`sum(global_workspace_memory_limits_bytes{workspace="ws-a"})`: {
				{Metric: map[string]string{}, Value: 4},
			},
			`sum(global_workspace_pvc_used_bytes{workspace="ws-a"})`: {
				{Metric: map[string]string{}, Value: 10737418240},
			},
			`sum(global_workspace_pvc_requested_bytes{workspace="ws-a"})`: {
				{Metric: map[string]string{}, Value: 21474836480},
			},
			`count(count by (fleet) (global_namespace_info{workspace="ws-a"}))`: {
				{Metric: map[string]string{}, Value: 2},
			},
			`count(count by (fleet, cluster) (global_namespace_info{workspace="ws-a"}))`: {
				{Metric: map[string]string{}, Value: 2},
			},
			`sum(global_ingress_info * on(fleet, cluster, namespace) group_left(workspace) max by (fleet, cluster, namespace, workspace) (global_namespace_info{workspace="ws-a"}))`: {
				{Metric: map[string]string{}, Value: 7},
			},
			`sum(global_workspace_pvc_total{workspace="ws-a"})`: {
				{Metric: map[string]string{}, Value: 8},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/platform_metrics?workspaces=ws-a&metrics_filter=platform_workspace_cpu_usage|platform_workspace_cpu_limit|platform_workspace_memory_usage|platform_workspace_memory_limit|platform_workspace_pvc_usage|platform_workspace_pvc_limit|platform_workspace_fleet_total|platform_workspace_cluster_total|platform_workspace_route_total|platform_workspace_pvc_total", nil)
	rec := httptest.NewRecorder()

	h.PlatformMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MetricsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Results, 10)
	assert.Equal(t, "platform_workspace_cpu_used_cores", resp.Results[0].MetricName)
	assert.Equal(t, "platform_workspace_cpu_limits_cores", resp.Results[1].MetricName)
	assert.Equal(t, "platform_workspace_memory_used_bytes", resp.Results[2].MetricName)
	assert.Equal(t, "platform_workspace_memory_limits_bytes", resp.Results[3].MetricName)
	assert.Equal(t, "platform_workspace_pvc_used_bytes", resp.Results[4].MetricName)
	assert.Equal(t, "platform_workspace_pvc_requested_bytes", resp.Results[5].MetricName)
	assert.Equal(t, "platform_workspace_fleet_total", resp.Results[6].MetricName)
	assert.Equal(t, "platform_workspace_cluster_total", resp.Results[7].MetricName)
	assert.Equal(t, "platform_workspace_route_total", resp.Results[8].MetricName)
	assert.Equal(t, "platform_workspace_pvc_total", resp.Results[9].MetricName)
	assert.Empty(t, resp.Results[0].Data.Result[0].Metric)
	assert.ElementsMatch(t, []string{
		`sum(global_workspace_cpu_used_cores{workspace="ws-a"})`,
		`sum(global_workspace_cpu_limits_cores{workspace="ws-a"})`,
		`sum(global_workspace_memory_used_bytes{workspace="ws-a"})`,
		`sum(global_workspace_memory_limits_bytes{workspace="ws-a"})`,
		`sum(global_workspace_pvc_used_bytes{workspace="ws-a"})`,
		`sum(global_workspace_pvc_requested_bytes{workspace="ws-a"})`,
		`count(count by (fleet) (global_namespace_info{workspace="ws-a"}))`,
		`count(count by (fleet, cluster) (global_namespace_info{workspace="ws-a"}))`,
		`sum(global_ingress_info * on(fleet, cluster, namespace) group_left(workspace) max by (fleet, cluster, namespace, workspace) (global_namespace_info{workspace="ws-a"}))`,
		`sum(global_workspace_pvc_total{workspace="ws-a"})`,
	}, mock.InstantCalls)
}

func TestPlatformMetrics_WorkspaceAggregationAppliesAllSelectorsBeforeSumming(t *testing.T) {
	expr := `sum(global_workspace_cpu_used_cores{cluster=~"c1|c2",fleet=~"fleet1|fleet2",workspace=~"ws1|ws2"})`
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			expr: {
				{Metric: map[string]string{}, Value: 42},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/platform_metrics?fleets=fleet1,fleet2&clusters=c1,c2&workspaces=ws1,ws2&metrics_filter=platform_workspace_cpu_used_cores", nil)
	rec := httptest.NewRecorder()

	h.PlatformMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MetricsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Results, 1)
	require.Len(t, resp.Results[0].Data.Result, 1)
	assert.Empty(t, resp.Results[0].Data.Result[0].Metric)
	assert.Equal(t, "42", resp.Results[0].Data.Result[0].Value[1])
	assert.Equal(t, []string{expr}, mock.InstantCalls)
}

func TestPlatformMetrics_WorkspaceRatioQuotaAndStorageTypeTemplatesAggregateSelectedScope(t *testing.T) {
	expressions := []string{
		`(sum(global_workspace_cpu_used_cores{workspace="ws-a"}) / sum(global_workspace_cpu_limits_cores{workspace="ws-a"}))`,
		`(sum(global_workspace_memory_used_bytes{workspace="ws-a"}) / sum(global_workspace_memory_limits_bytes{workspace="ws-a"}))`,
		`sum(global_workspace_pvc_used_bytes{storage_type=~"BlockStorage|FileStorage",workspace="ws-a"})`,
		`(sum by (resource) (global_workspace_resourcequota_used{workspace="ws-a"}) / sum by (resource) (global_workspace_resourcequota_hard{workspace="ws-a"}))`,
	}
	mock := &prometheus.MockClient{InstantResults: map[string][]prometheus.Sample{}}
	for i, expr := range expressions[:3] {
		mock.InstantResults[expr] = []prometheus.Sample{{Metric: map[string]string{}, Value: float64(i + 1)}}
	}
	mock.InstantResults[expressions[3]] = []prometheus.Sample{{Metric: map[string]string{"resource": "limits.cpu"}, Value: 4}}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/platform_metrics?workspaces=ws-a&storage_types=BlockStorage,FileStorage&metrics_filter=platform_workspace_cpu_limits_usage_percent|platform_workspace_memory_limits_usage_percent|platform_workspace_pvc_used_bytes_by_storage_type|platform_workspace_resourcequota_usage_percent", nil)
	rec := httptest.NewRecorder()

	h.PlatformMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MetricsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Results, 4)
	for _, result := range resp.Results[:3] {
		require.Len(t, result.Data.Result, 1)
		assert.Empty(t, result.Data.Result[0].Metric)
	}
	require.Len(t, resp.Results[3].Data.Result, 1)
	assert.Equal(t, map[string]string{"resource": "limits.cpu"}, resp.Results[3].Data.Result[0].Metric)
	assert.ElementsMatch(t, expressions, mock.InstantCalls)
}

func TestWorkspaceMetrics_FiltersPVCByStorageTypeOnly(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			`sum by (fleet, workspace) (global_workspace_cpu_used_cores{workspace="ws-a"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws-a"}, Value: 1},
			},
			`sum by (fleet, workspace) (global_workspace_pvc_used_bytes{storage_type="BlockStorage",workspace="ws-a"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws-a"}, Value: 5},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/workspace_metrics?workspaces=ws-a&storage_types=BlockStorage&metrics_filter=workspace_cpu_used_cores|workspace_pvc_used_bytes", nil)
	rec := httptest.NewRecorder()

	h.WorkspaceMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MetricsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Results, 2)
	assert.Equal(t, "workspace_cpu_used_cores", resp.Results[0].MetricName)
	assert.Equal(t, "workspace_pvc_used_bytes", resp.Results[1].MetricName)
	assert.ElementsMatch(t, []string{
		`sum by (fleet, workspace) (global_workspace_cpu_used_cores{workspace="ws-a"})`,
		`sum by (fleet, workspace) (global_workspace_pvc_used_bytes{storage_type="BlockStorage",workspace="ws-a"})`,
	}, mock.InstantCalls)
}

func TestWorkspaceMetrics_GroupsPVCByStorageType(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			`sum by (fleet, workspace, storage_type) (global_workspace_pvc_used_bytes{workspace="ws-a"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws-a", "storage_type": "BlockStorage"}, Value: 5},
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws-a", "storage_type": "Unclassified"}, Value: 2},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/workspace_metrics?workspaces=ws-a&metrics_filter=workspace_pvc_used_bytes_by_storage_type", nil)
	rec := httptest.NewRecorder()

	h.WorkspaceMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MetricsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Results, 1)
	assert.Equal(t, "workspace_pvc_used_bytes_by_storage_type", resp.Results[0].MetricName)
	require.Len(t, resp.Results[0].Data.Result, 2)
	assert.Equal(t, "BlockStorage", resp.Results[0].Data.Result[0].Metric["storage_type"])
	assert.ElementsMatch(t, []string{
		`sum by (fleet, workspace, storage_type) (global_workspace_pvc_used_bytes{workspace="ws-a"})`,
	}, mock.InstantCalls)
}

func TestPlatformMetrics_WorkspacePodStatusTemplates(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			`sum(global_workspace_pod_total{workspace="ws-a"})`:                  {},
			`sum(global_pod_phase{phase="Running",workspace="ws-a"})`:            {},
			`sum(global_pod_phase{phase="Succeeded",workspace="ws-a"})`:          {},
			`sum(global_pod_phase{phase="Failed",workspace="ws-a"})`:             {},
			`sum(global_pod_phase{phase="Pending",workspace="ws-a"})`:            {},
			`sum(global_pod_phase{phase="Unknown",workspace="ws-a"})`:            {},
			`sum(global_workspace_pod_oomkilled_total{workspace="ws-a"})`:        {},
			`sum(global_pod_restart_count{workspace="ws-a"})`:                    {},
			`sum(global_pod_qos_class{qos_class="Guaranteed",workspace="ws-a"})`: {},
			`sum(global_pod_qos_class{qos_class="Burstable",workspace="ws-a"})`:  {},
			`sum(global_pod_qos_class{qos_class="BestEffort",workspace="ws-a"})`: {
				{Metric: map[string]string{}, Value: 1},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/platform_metrics?workspaces=ws-a&metrics_filter=platform_workspace_pod_total|platform_workspace_pod_running|platform_workspace_pod_succeeded|platform_workspace_pod_failed|platform_workspace_pod_pending|platform_workspace_pod_unknown|platform_workspace_pod_oomkilled|platform_workspace_pod_restart|platform_workspace_pod_guaranteed|platform_workspace_pod_burstable|platform_workspace_pod_besteffort", nil)
	rec := httptest.NewRecorder()

	h.PlatformMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MetricsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, []string{
		"platform_workspace_pod_total",
		"platform_workspace_pod_running",
		"platform_workspace_pod_succeeded",
		"platform_workspace_pod_failed",
		"platform_workspace_pod_pending",
		"platform_workspace_pod_unknown",
		"platform_workspace_pod_oomkilled",
		"platform_workspace_pod_restart",
		"platform_workspace_pod_guaranteed",
		"platform_workspace_pod_burstable",
		"platform_workspace_pod_besteffort",
	}, []string{
		resp.Results[0].MetricName,
		resp.Results[1].MetricName,
		resp.Results[2].MetricName,
		resp.Results[3].MetricName,
		resp.Results[4].MetricName,
		resp.Results[5].MetricName,
		resp.Results[6].MetricName,
		resp.Results[7].MetricName,
		resp.Results[8].MetricName,
		resp.Results[9].MetricName,
		resp.Results[10].MetricName,
	})
	assert.ElementsMatch(t, []string{
		`sum(global_workspace_pod_total{workspace="ws-a"})`,
		`sum(global_pod_phase{phase="Running",workspace="ws-a"})`,
		`sum(global_pod_phase{phase="Succeeded",workspace="ws-a"})`,
		`sum(global_pod_phase{phase="Failed",workspace="ws-a"})`,
		`sum(global_pod_phase{phase="Pending",workspace="ws-a"})`,
		`sum(global_pod_phase{phase="Unknown",workspace="ws-a"})`,
		`sum(global_workspace_pod_oomkilled_total{workspace="ws-a"})`,
		`sum(global_pod_restart_count{workspace="ws-a"})`,
		`sum(global_pod_qos_class{qos_class="Guaranteed",workspace="ws-a"})`,
		`sum(global_pod_qos_class{qos_class="Burstable",workspace="ws-a"})`,
		`sum(global_pod_qos_class{qos_class="BestEffort",workspace="ws-a"})`,
	}, mock.InstantCalls)
}

func TestPlatformMetrics_NamespaceQuotaAndPodOperationalTemplates(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			`sum by (resource) (global_namespace_resourcequota_hard{namespace="ns-a"})`:                                                                               {{Metric: map[string]string{"resource": "limits.cpu"}, Value: 10}},
			`sum by (resource) (global_namespace_resourcequota_used{namespace="ns-a"})`:                                                                               {{Metric: map[string]string{"resource": "limits.cpu"}, Value: 5}},
			`(sum by (resource) (global_namespace_resourcequota_used{namespace="ns-a"}) / sum by (resource) (global_namespace_resourcequota_hard{namespace="ns-a"}))`: {{Metric: map[string]string{"resource": "limits.cpu"}, Value: 0.5}},
			`sum(global_namespace_pod_oomkilled_total{namespace="ns-a"})`:                                                                                             {},
			`sum(global_namespace_pod_waiting_total{namespace="ns-a"})`:                                                                                               {},
			`sum(global_pod_restart_count{namespace="ns-a"})`:                                                                                                         {},
			`sum(increase(global_pod_restart_count{namespace="ns-a"}[1h]))`:                                                                                           {{Metric: map[string]string{}, Value: 1}},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/platform_metrics?namespaces=ns-a&metrics_filter=platform_namespace_resourcequota_hard|platform_namespace_resourcequota_used|platform_namespace_resourcequota_usage_percent|platform_namespace_pod_oomkilled|platform_namespace_pod_waiting|platform_namespace_pod_restart_count|platform_namespace_pod_restart_increase_1h", nil)
	rec := httptest.NewRecorder()

	h.PlatformMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MetricsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, []string{
		"platform_namespace_resourcequota_hard",
		"platform_namespace_resourcequota_used",
		"platform_namespace_resourcequota_usage_percent",
		"platform_namespace_pod_oomkilled",
		"platform_namespace_pod_waiting",
		"platform_namespace_pod_restart_count",
		"platform_namespace_pod_restart_increase_1h",
	}, []string{
		resp.Results[0].MetricName,
		resp.Results[1].MetricName,
		resp.Results[2].MetricName,
		resp.Results[3].MetricName,
		resp.Results[4].MetricName,
		resp.Results[5].MetricName,
		resp.Results[6].MetricName,
	})
	for i := range 3 {
		require.Len(t, resp.Results[i].Data.Result, 1)
		assert.Equal(t, map[string]string{"resource": "limits.cpu"}, resp.Results[i].Data.Result[0].Metric)
	}
	assert.ElementsMatch(t, []string{
		`sum by (resource) (global_namespace_resourcequota_hard{namespace="ns-a"})`,
		`sum by (resource) (global_namespace_resourcequota_used{namespace="ns-a"})`,
		`(sum by (resource) (global_namespace_resourcequota_used{namespace="ns-a"}) / sum by (resource) (global_namespace_resourcequota_hard{namespace="ns-a"}))`,
		`sum(global_namespace_pod_oomkilled_total{namespace="ns-a"})`,
		`sum(global_namespace_pod_waiting_total{namespace="ns-a"})`,
		`sum(global_pod_restart_count{namespace="ns-a"})`,
		`sum(increase(global_pod_restart_count{namespace="ns-a"}[1h]))`,
	}, mock.InstantCalls)
}

func TestResourceMetrics_RejectsRemovedWorkspaceNamespaceStorageFilters(t *testing.T) {
	h := New(testConfig(), &prometheus.MockClient{})

	for _, path := range []string{
		"/workspace_metrics?metrics_filter=workspace_storage_used_bytes",
		"/namespace_metrics?metrics_filter=namespace_storage_used_bytes",
	} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()

		switch {
		case strings.HasPrefix(path, "/workspace_metrics"):
			h.WorkspaceMetrics(rec, req)
		case strings.HasPrefix(path, "/namespace_metrics"):
			h.NamespaceMetrics(rec, req)
		}

		require.Equal(t, http.StatusBadRequest, rec.Code)
	}
}

func TestClusterMetrics_SupportsBackwardCompatibleRegions(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			`sum by (fleet, cluster) (global_cluster_cpu_usage_cores{fleet="fleet-a"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1"}, Value: 1},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/cluster_metrics?regions=fleet-a&metrics_filter=cluster_cpu_usage_cores", nil)
	rec := httptest.NewRecorder()

	h.ClusterMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	assert.Equal(t, []string{
		`sum by (fleet, cluster) (global_cluster_cpu_usage_cores{fleet="fleet-a"})`,
	}, mock.InstantCalls)
}

func TestClusterMetrics_MergesFleetsAndBackwardCompatibleRegions(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			`sum by (fleet, cluster) (global_cluster_cpu_usage_cores{fleet=~"fleet-a|fleet-b"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1"}, Value: 1},
				{Metric: map[string]string{"fleet": "fleet-b", "cluster": "c2"}, Value: 2},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/cluster_metrics?fleets=fleet-a&regions=fleet-b,fleet-a&metrics_filter=cluster_cpu_usage_cores", nil)
	rec := httptest.NewRecorder()

	h.ClusterMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	assert.Equal(t, []string{
		`sum by (fleet, cluster) (global_cluster_cpu_usage_cores{fleet=~"fleet-a|fleet-b"})`,
	}, mock.InstantCalls)
}

func TestClusterMetrics_SupportsClusterReadyTemplate(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			`sum by (fleet, cluster) (global_cluster_ready{fleet="fleet-a"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1"}, Value: 1},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/cluster_metrics?fleets=fleet-a&metrics_filter=cluster_ready", nil)
	rec := httptest.NewRecorder()

	h.ClusterMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MetricsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Results, 1)
	assert.Equal(t, "cluster_ready", resp.Results[0].MetricName)
	assert.ElementsMatch(t, []string{
		`sum by (fleet, cluster) (global_cluster_ready{fleet="fleet-a"})`,
	}, mock.InstantCalls)
}

func TestRegionMetrics_SupportsDiskTemplates(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			`sum by (fleet) (global_fleet_disk_used_bytes{fleet="fleet-a"})`: {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 25},
			},
			`sum by (fleet) (global_fleet_disk_capacity_bytes{fleet="fleet-a"})`: {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 100},
			},
			`(sum by (fleet) (global_fleet_disk_used_bytes{fleet="fleet-a"}) / sum by (fleet) (global_fleet_disk_capacity_bytes{fleet="fleet-a"}))`: {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 25},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/region_metrics?fleets=fleet-a&metrics_filter=fleet_disk_used_bytes|fleet_disk_capacity_bytes|fleet_disk_usage_percent", nil)
	rec := httptest.NewRecorder()

	h.RegionMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MetricsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Results, 3)
	assert.Equal(t, "fleet_disk_used_bytes", resp.Results[0].MetricName)
	assert.Equal(t, "fleet_disk_capacity_bytes", resp.Results[1].MetricName)
	assert.Equal(t, "fleet_disk_usage_percent", resp.Results[2].MetricName)
	assert.ElementsMatch(t, []string{
		`sum by (fleet) (global_fleet_disk_used_bytes{fleet="fleet-a"})`,
		`sum by (fleet) (global_fleet_disk_capacity_bytes{fleet="fleet-a"})`,
		`(sum by (fleet) (global_fleet_disk_used_bytes{fleet="fleet-a"}) / sum by (fleet) (global_fleet_disk_capacity_bytes{fleet="fleet-a"}))`,
	}, mock.InstantCalls)
}

func TestRegionMetrics_AcceptsDeprecatedRegionMetricFilters(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			`sum by (fleet) (global_fleet_cpu_usage_cores{fleet="fleet-a"})`: {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 1},
			},
			`sum by (fleet) (global_fleet_memory_usage_bytes{fleet="fleet-a"})`: {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 2},
			},
			`sum by (fleet) (global_fleet_storage_usage_bytes{fleet="fleet-a"})`: {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 3},
			},
			`sum by (fleet) (global_fleet_disk_used_bytes{fleet="fleet-a"})`: {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 25},
			},
			`sum by (fleet) (global_fleet_disk_capacity_bytes{fleet="fleet-a"})`: {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 100},
			},
			`(sum by (fleet) (global_fleet_disk_used_bytes{fleet="fleet-a"}) / sum by (fleet) (global_fleet_disk_capacity_bytes{fleet="fleet-a"}))`: {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 25},
			},
			`sum by (fleet) (global_fleet_node_total{fleet="fleet-a"})`: {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 3},
			},
			`sum by (fleet) (global_fleet_cluster_total{fleet="fleet-a"})`: {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 1},
			},
			`global_fleet_relay_up{fleet="fleet-a"}`: {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 1},
			},
			`global_fleet_relay_last_successful_collect_timestamp_seconds{fleet="fleet-a"}`: {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 1000},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/region_metrics?fleets=fleet-a&metrics_filter=region_cpu_usage_cores|region_memory_usage_bytes|region_storage_usage_bytes|region_disk_used_bytes|region_disk_capacity_bytes|region_disk_usage_percent|region_node_total|region_cluster_total|region_relay_up|region_freshness_timestamp_seconds", nil)
	rec := httptest.NewRecorder()

	h.RegionMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MetricsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Results, 10)
	assert.Equal(t, []string{
		"fleet_cpu_usage_cores",
		"fleet_memory_usage_bytes",
		"fleet_storage_usage_bytes",
		"fleet_disk_used_bytes",
		"fleet_disk_capacity_bytes",
		"fleet_disk_usage_percent",
		"fleet_node_total",
		"fleet_cluster_total",
		"fleet_relay_up",
		"fleet_freshness_timestamp_seconds",
	}, []string{
		resp.Results[0].MetricName,
		resp.Results[1].MetricName,
		resp.Results[2].MetricName,
		resp.Results[3].MetricName,
		resp.Results[4].MetricName,
		resp.Results[5].MetricName,
		resp.Results[6].MetricName,
		resp.Results[7].MetricName,
		resp.Results[8].MetricName,
		resp.Results[9].MetricName,
	})
	assert.ElementsMatch(t, []string{
		`sum by (fleet) (global_fleet_cpu_usage_cores{fleet="fleet-a"})`,
		`sum by (fleet) (global_fleet_memory_usage_bytes{fleet="fleet-a"})`,
		`sum by (fleet) (global_fleet_storage_usage_bytes{fleet="fleet-a"})`,
		`sum by (fleet) (global_fleet_disk_used_bytes{fleet="fleet-a"})`,
		`sum by (fleet) (global_fleet_disk_capacity_bytes{fleet="fleet-a"})`,
		`(sum by (fleet) (global_fleet_disk_used_bytes{fleet="fleet-a"}) / sum by (fleet) (global_fleet_disk_capacity_bytes{fleet="fleet-a"}))`,
		`sum by (fleet) (global_fleet_node_total{fleet="fleet-a"})`,
		`sum by (fleet) (global_fleet_cluster_total{fleet="fleet-a"})`,
		`global_fleet_relay_up{fleet="fleet-a"}`,
		`global_fleet_relay_last_successful_collect_timestamp_seconds{fleet="fleet-a"}`,
	}, mock.InstantCalls)
}

func TestNamespaceMetrics_SupportsProjectTablePercentSort(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_cpu_used_cores{workspace="ws-a"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "workspace": "ws-a", "namespace": "ns-a"}, Value: 1},
			},
			`(sum by (fleet, cluster, workspace, namespace) (global_namespace_cpu_used_cores{workspace="ws-a"}) / sum by (fleet, cluster, workspace, namespace) (global_namespace_cpu_requests_cores{workspace="ws-a"}))`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "workspace": "ws-a", "namespace": "ns-a"}, Value: 25},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/namespace_metrics?workspaces=ws-a&metrics_filter=namespace_cpu_used_cores|namespace_cpu_requests_usage_percent&sort_metric=namespace_cpu_requests_usage_percent&page=1&limit=10", nil)
	rec := httptest.NewRecorder()

	h.NamespaceMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MetricsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Results, 2)
	assert.Equal(t, 1, resp.TotalItems)
	assert.ElementsMatch(t, []string{
		`sum by (fleet, cluster, workspace, namespace) (global_namespace_cpu_used_cores{workspace="ws-a"})`,
		`(sum by (fleet, cluster, workspace, namespace) (global_namespace_cpu_used_cores{workspace="ws-a"}) / sum by (fleet, cluster, workspace, namespace) (global_namespace_cpu_requests_cores{workspace="ws-a"}))`,
	}, mock.InstantCalls)
}

func TestNamespaceMetrics_SupportsQuotaAndPodOperationalTemplates(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			`sum by (fleet, cluster, workspace, namespace, resource) (global_namespace_resourcequota_hard{workspace="ws-a"})`:                                                                                                                     {},
			`sum by (fleet, cluster, workspace, namespace, resource) (global_namespace_resourcequota_used{workspace="ws-a"})`:                                                                                                                     {},
			`(sum by (fleet, cluster, workspace, namespace, resource) (global_namespace_resourcequota_used{workspace="ws-a"}) / sum by (fleet, cluster, workspace, namespace, resource) (global_namespace_resourcequota_hard{workspace="ws-a"}))`: {},
			`sum by (fleet, cluster, workspace, namespace) (global_namespace_pod_oomkilled_total{workspace="ws-a"})`:                                                                                                                              {},
			`sum by (fleet, cluster, workspace, namespace, reason) (global_namespace_pod_waiting_total{workspace="ws-a"})`:                                                                                                                        {},
			`sum by (fleet, cluster, workspace, namespace) (global_pod_restart_count{workspace="ws-a"})`:                                                                                                                                          {},
			`sum by (fleet, cluster, workspace, namespace) (increase(global_pod_restart_count{workspace="ws-a"}[1h]))`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "workspace": "ws-a", "namespace": "ns-a"}, Value: 1},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/namespace_metrics?workspaces=ws-a&metrics_filter=namespace_resourcequota_hard|namespace_resourcequota_used|namespace_resourcequota_usage_percent|namespace_pod_oomkilled_total|namespace_pod_waiting_total|namespace_pod_restart_count|namespace_pod_restart_increase_1h", nil)
	rec := httptest.NewRecorder()

	h.NamespaceMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MetricsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, []string{
		"namespace_resourcequota_hard",
		"namespace_resourcequota_used",
		"namespace_resourcequota_usage_percent",
		"namespace_pod_oomkilled_total",
		"namespace_pod_waiting_total",
		"namespace_pod_restart_count",
		"namespace_pod_restart_increase_1h",
	}, []string{
		resp.Results[0].MetricName,
		resp.Results[1].MetricName,
		resp.Results[2].MetricName,
		resp.Results[3].MetricName,
		resp.Results[4].MetricName,
		resp.Results[5].MetricName,
		resp.Results[6].MetricName,
	})
	assert.ElementsMatch(t, []string{
		`sum by (fleet, cluster, workspace, namespace, resource) (global_namespace_resourcequota_hard{workspace="ws-a"})`,
		`sum by (fleet, cluster, workspace, namespace, resource) (global_namespace_resourcequota_used{workspace="ws-a"})`,
		`(sum by (fleet, cluster, workspace, namespace, resource) (global_namespace_resourcequota_used{workspace="ws-a"}) / sum by (fleet, cluster, workspace, namespace, resource) (global_namespace_resourcequota_hard{workspace="ws-a"}))`,
		`sum by (fleet, cluster, workspace, namespace) (global_namespace_pod_oomkilled_total{workspace="ws-a"})`,
		`sum by (fleet, cluster, workspace, namespace, reason) (global_namespace_pod_waiting_total{workspace="ws-a"})`,
		`sum by (fleet, cluster, workspace, namespace) (global_pod_restart_count{workspace="ws-a"})`,
		`sum by (fleet, cluster, workspace, namespace) (increase(global_pod_restart_count{workspace="ws-a"}[1h]))`,
	}, mock.InstantCalls)
}

func TestWorkspaceMetrics_RangeQuery(t *testing.T) {
	start := time.Unix(1000, 0)
	end := time.Unix(1600, 0)
	mock := &prometheus.MockClient{
		RangeResults: map[string][]prometheus.Series{
			`sum by (fleet, workspace) (global_workspace_cpu_used_cores{workspace="ws-a"})|` + start.Format(time.RFC3339) + `|` + end.Format(time.RFC3339) + `|5m0s`: {
				{
					Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws-a"},
					Points: []prometheus.Point{
						{Timestamp: start, Value: 1},
						{Timestamp: end, Value: 2},
					},
				},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/workspace_metrics?workspaces=ws-a&metrics_filter=workspace_cpu_used_cores&start=1000&end=1600&step=5m", nil)
	rec := httptest.NewRecorder()

	h.WorkspaceMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MetricsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Results, 1)
	assert.Equal(t, "matrix", resp.Results[0].Data.ResultType)
	require.Len(t, resp.Results[0].Data.Result, 1)
	assert.Len(t, resp.Results[0].Data.Result[0].Values, 2)
}

func TestWorkspaceMetrics_SupportsResourceQuotaTemplates(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			`sum by (fleet, workspace, resource) (global_workspace_resourcequota_hard{workspace="ws-a"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws-a", "resource": "requests.cpu"}, Value: 10},
			},
			`sum by (fleet, workspace, resource) (global_workspace_resourcequota_used{workspace="ws-a"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws-a", "resource": "requests.cpu"}, Value: 4},
			},
			`(sum by (fleet, workspace, resource) (global_workspace_resourcequota_used{workspace="ws-a"}) / sum by (fleet, workspace, resource) (global_workspace_resourcequota_hard{workspace="ws-a"}))`: {
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws-a", "resource": "requests.cpu"}, Value: 0.4},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/workspace_metrics?workspaces=ws-a&metrics_filter=workspace_resourcequota_hard|workspace_resourcequota_used|workspace_resourcequota_usage_percent", nil)
	rec := httptest.NewRecorder()

	h.WorkspaceMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MetricsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Results, 3)
	assert.Equal(t, "workspace_resourcequota_hard", resp.Results[0].MetricName)
	assert.Equal(t, "requests.cpu", resp.Results[0].Data.Result[0].Metric["resource"])
	assert.ElementsMatch(t, []string{
		`sum by (fleet, workspace, resource) (global_workspace_resourcequota_hard{workspace="ws-a"})`,
		`sum by (fleet, workspace, resource) (global_workspace_resourcequota_used{workspace="ws-a"})`,
		`(sum by (fleet, workspace, resource) (global_workspace_resourcequota_used{workspace="ws-a"}) / sum by (fleet, workspace, resource) (global_workspace_resourcequota_hard{workspace="ws-a"}))`,
	}, mock.InstantCalls)
}

func TestWorkspaceMetrics_SupportsClusterAggregationTemplates(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			`count by (fleet, workspace) (count by (fleet, cluster, workspace) (global_namespace_info{workspace="ws-a"}))`: {
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws-a"}, Value: 2},
			},
			`count by (fleet, cluster, workspace) (global_namespace_info{workspace="ws-a"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "host", "workspace": "ws-a"}, Value: 3},
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1", "workspace": "ws-a"}, Value: 4},
			},
			`sum by (fleet, cluster, workspace) (global_workspace_pvc_total{workspace="ws-a"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "host", "workspace": "ws-a"}, Value: 5},
			},
			`sum by (fleet, cluster, workspace) (global_workspace_pvc_requested_bytes{workspace="ws-a"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "host", "workspace": "ws-a"}, Value: 6000},
			},
			`sum by (fleet, cluster, workspace) (global_workspace_pvc_used_bytes{workspace="ws-a"})`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "host", "workspace": "ws-a"}, Value: 3000},
			},
			`sum by (fleet, workspace) (global_ingress_info * on(fleet, cluster, namespace) group_left(workspace) max by (fleet, cluster, namespace, workspace) (global_namespace_info{workspace="ws-a"}))`: {
				{Metric: map[string]string{"fleet": "fleet-a", "workspace": "ws-a"}, Value: 6},
			},
			`sum by (fleet, cluster, workspace) (global_ingress_info * on(fleet, cluster, namespace) group_left(workspace) max by (fleet, cluster, namespace, workspace) (global_namespace_info{workspace="ws-a"}))`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "host", "workspace": "ws-a"}, Value: 2},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/workspace_metrics?workspaces=ws-a&metrics_filter=workspace_cluster_total|workspace_cluster_namespace_total|workspace_cluster_pvc_total|workspace_cluster_pvc_requested_bytes|workspace_cluster_pvc_used_bytes|workspace_route_total|workspace_cluster_route_total", nil)
	rec := httptest.NewRecorder()

	h.WorkspaceMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MetricsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Results, 7)
	assert.Equal(t, "workspace_cluster_total", resp.Results[0].MetricName)
	assert.Equal(t, "2", resp.Results[0].Data.Result[0].Value[1])
	assert.Equal(t, "workspace_cluster_namespace_total", resp.Results[1].MetricName)
	assert.Equal(t, "host", resp.Results[1].Data.Result[0].Metric["cluster"])
	assert.Equal(t, "workspace_cluster_pvc_requested_bytes", resp.Results[2].MetricName)
	assert.Equal(t, "workspace_cluster_pvc_used_bytes", resp.Results[3].MetricName)
	assert.Equal(t, "workspace_cluster_pvc_total", resp.Results[4].MetricName)
	assert.Equal(t, "workspace_route_total", resp.Results[5].MetricName)
	assert.Equal(t, "workspace_cluster_route_total", resp.Results[6].MetricName)
	assert.ElementsMatch(t, []string{
		`count by (fleet, workspace) (count by (fleet, cluster, workspace) (global_namespace_info{workspace="ws-a"}))`,
		`count by (fleet, cluster, workspace) (global_namespace_info{workspace="ws-a"})`,
		`sum by (fleet, cluster, workspace) (global_workspace_pvc_requested_bytes{workspace="ws-a"})`,
		`sum by (fleet, cluster, workspace) (global_workspace_pvc_used_bytes{workspace="ws-a"})`,
		`sum by (fleet, cluster, workspace) (global_workspace_pvc_total{workspace="ws-a"})`,
		`sum by (fleet, workspace) (global_ingress_info * on(fleet, cluster, namespace) group_left(workspace) max by (fleet, cluster, namespace, workspace) (global_namespace_info{workspace="ws-a"}))`,
		`sum by (fleet, cluster, workspace) (global_ingress_info * on(fleet, cluster, namespace) group_left(workspace) max by (fleet, cluster, namespace, workspace) (global_namespace_info{workspace="ws-a"}))`,
	}, mock.InstantCalls)
}

func TestWorkspaceMetrics_RouteTotalDoesNotApplyWorkspaceSelectorToIngress(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			`sum by (fleet, cluster, workspace) (global_ingress_info{cluster="host",namespace="ns-a"} * on(fleet, cluster, namespace) group_left(workspace) max by (fleet, cluster, namespace, workspace) (global_namespace_info{cluster="host",namespace="ns-a",workspace="ws-a"}))`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "host", "workspace": "ws-a"}, Value: 1},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/workspace_metrics?workspaces=ws-a&clusters=host&namespaces=ns-a&metrics_filter=workspace_cluster_route_total", nil)
	rec := httptest.NewRecorder()

	h.WorkspaceMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MetricsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Results, 1)
	require.Len(t, mock.InstantCalls, 1)
	assert.NotContains(t, mock.InstantCalls[0], `global_ingress_info{cluster="host",namespace="ns-a",workspace="ws-a"}`)
	assert.Contains(t, mock.InstantCalls[0], `global_ingress_info{cluster="host",namespace="ns-a"}`)
}

func TestComponentMetrics_RequiresKnownComponent(t *testing.T) {
	h := New(testConfig(), &prometheus.MockClient{})
	req := httptest.NewRequest(http.MethodGet, "/component_metrics?component=unknown", nil)
	rec := httptest.NewRecorder()

	h.ComponentMetrics(rec, req)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestWorkloadMetrics_WorkloadKindNarrowsTemplatesWithoutLabelMatcher(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			`global_deployment_info{fleet="fleet-a"}`: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "host", "namespace": "default", "deployment": "app"}, Value: 1},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/workload_metrics?fleets=fleet-a&workload_kind=deployment", nil)
	rec := httptest.NewRecorder()

	h.WorkloadMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MetricsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Results, 1)
	assert.Equal(t, "deployment_info", resp.Results[0].MetricName)
	assert.Equal(t, []string{`global_deployment_info{fleet="fleet-a"}`}, mock.InstantCalls)
}

func TestAlertMetrics_FiltersByAlertClassifiers(t *testing.T) {
	expr := `sum by (fleet, cluster, severity, alertstate) (global_alerts{alertstate="firing",cluster="host",fleet="fleet-a",severity=~"critical|warning"})`
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			expr: {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "host", "severity": "critical", "alertstate": "firing"}, Value: 2},
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "host", "severity": "warning", "alertstate": "firing"}, Value: 3},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/alert_metrics?fleets=fleet-a&clusters=host&severities=warning,critical,warning&alertstates=firing&metrics_filter=cluster_alert_total", nil)
	rec := httptest.NewRecorder()

	h.AlertMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MetricsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Results, 1)
	assert.Equal(t, "cluster_alert_total", resp.Results[0].MetricName)
	assert.Equal(t, 2, resp.TotalItems)
	assert.Equal(t, []string{expr}, mock.InstantCalls)
}

func TestAlertMetrics_DefaultsToAllAlertTemplates(t *testing.T) {
	mock := &prometheus.MockClient{}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/alert_metrics?fleets=fleet-a", nil)
	rec := httptest.NewRecorder()

	h.AlertMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MetricsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Results, 5)
	assert.Equal(t, []string{"alert_total", "cluster_alert_total", "namespace_alert_total", "rule_alert_total", "alertname_total"}, []string{
		resp.Results[0].MetricName,
		resp.Results[1].MetricName,
		resp.Results[2].MetricName,
		resp.Results[3].MetricName,
		resp.Results[4].MetricName,
	})
}

func TestSelectorFromMetricsRequest_ParsesAlertClassifiers(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/alert_metrics?severities=warning,critical,warning&alertstates=firing,pending&alertnames=Watchdog&rule_groups=general-rules&rule_ids=r2,r1,r1&rule_levels=global&rule_types=custom&alerttypes=metric", nil)

	selector := selectorFromMetricsRequest(req)

	assert.Equal(t, []string{"critical", "warning"}, selector["severity"])
	assert.Equal(t, []string{"firing", "pending"}, selector["alertstate"])
	assert.Equal(t, []string{"Watchdog"}, selector["alertname"])
	assert.Equal(t, []string{"general-rules"}, selector["rule_group"])
	assert.Equal(t, []string{"r1", "r2"}, selector["rule_id"])
	assert.Equal(t, []string{"global"}, selector["rule_level"])
	assert.Equal(t, []string{"custom"}, selector["rule_type"])
	assert.Equal(t, []string{"metric"}, selector["alerttype"])
}

func TestAlertMetrics_RawAlertsTemplate(t *testing.T) {
	expr := `global_alerts{alertname="Watchdog",fleet="fleet-a",rule_group="general-rules"}`
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			expr: {
				{Metric: map[string]string{"fleet": "fleet-a", "alertname": "Watchdog", "rule_group": "general-rules", "severity": "info", "alertstate": "firing", "pod": "ruler-0", "container": "ruler"}, Value: 1},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/alert_metrics?fleets=fleet-a&alertnames=Watchdog&rule_groups=general-rules&metrics_filter=alerts", nil)
	rec := httptest.NewRecorder()

	h.AlertMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MetricsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Results, 1)
	assert.Equal(t, "alerts", resp.Results[0].MetricName)
	require.Len(t, resp.Results[0].Data.Result, 1)
	assert.Equal(t, "ruler-0", resp.Results[0].Data.Result[0].Metric["pod"])
	assert.Equal(t, "ruler", resp.Results[0].Data.Result[0].Metric["container"])
	assert.Equal(t, []string{expr}, mock.InstantCalls)
}

func TestAlertMetrics_FillsSeverityBucketsForSelectedFleet(t *testing.T) {
	expr := `sum by (fleet, severity, alertstate) (global_alerts{alertstate="firing",fleet="fleet-a"})`
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			expr: {
				{Metric: map[string]string{"fleet": "fleet-a", "severity": "critical", "alertstate": "firing"}, Value: 2},
			},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/alert_metrics?fleets=fleet-a&alertstates=firing&metrics_filter=alert_total", nil)
	rec := httptest.NewRecorder()

	h.AlertMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MetricsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Results, 1)
	got := map[string]string{}
	for _, value := range resp.Results[0].Data.Result {
		got[value.Metric["severity"]] = (*value.Value)[1].(string)
	}
	assert.Equal(t, map[string]string{
		"critical": "2",
		"error":    "0",
		"warning":  "0",
		"info":     "0",
	}, got)
}

func TestTargetLabelValues(t *testing.T) {
	mock := &prometheus.MockClient{LabelValuesResponse: []string{"host", "member-a"}}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/targets/labelvalues?label=cluster&metric=global_cluster_cpu_usage_cores&fleets=fleet-a&start=1000&end=1600", nil)
	rec := httptest.NewRecorder()

	h.TargetLabelValues(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp LabelValuesResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, []string{"host", "member-a"}, resp.Data)
	require.Len(t, mock.LabelValuesCalls, 1)
	assert.Contains(t, mock.LabelValuesCalls[0], `global_cluster_cpu_usage_cores{fleet="fleet-a"}`)
}

func TestTargetLabelValues_MergesFleetsAndBackwardCompatibleRegions(t *testing.T) {
	mock := &prometheus.MockClient{LabelValuesResponse: []string{"host", "member-a"}}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/targets/labelvalues?label=cluster&metric=global_cluster_cpu_usage_cores&fleets=fleet-a&regions=fleet-b,fleet-a&start=1000&end=1600", nil)
	rec := httptest.NewRecorder()

	h.TargetLabelValues(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	require.Len(t, mock.LabelValuesCalls, 1)
	assert.Contains(t, mock.LabelValuesCalls[0], `global_cluster_cpu_usage_cores{fleet=~"fleet-a|fleet-b"}`)
}

func TestTargetMetadata_MergesFleetsAndBackwardCompatibleRegions(t *testing.T) {
	mock := &prometheus.MockClient{LabelValuesResponse: []string{"global_cluster_cpu_usage_cores"}}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/targets/metadata?metric=global_cluster_cpu_usage_cores&fleets=fleet-a&regions=fleet-b,fleet-a&start=1000&end=1600", nil)
	rec := httptest.NewRecorder()

	h.TargetMetadata(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	require.Len(t, mock.LabelValuesCalls, 1)
	assert.Contains(t, mock.LabelValuesCalls[0], `global_cluster_cpu_usage_cores{fleet=~"fleet-a|fleet-b"}`)
}

func TestTargetLabelSets_MergesFleetsAndBackwardCompatibleRegions(t *testing.T) {
	mock := &prometheus.MockClient{
		SeriesResponse: []map[string]string{{"fleet": "fleet-a", "cluster": "c1"}},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/targets/labelsets?metric=global_cluster_cpu_usage_cores&fleets=fleet-a&regions=fleet-b,fleet-a&start=1000&end=1600", nil)
	rec := httptest.NewRecorder()

	h.TargetLabelSets(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	require.Len(t, mock.SeriesCalls, 1)
	assert.Contains(t, mock.SeriesCalls[0], `global_cluster_cpu_usage_cores{fleet=~"fleet-a|fleet-b"}`)
}

func TestWorkloadMetrics_PodKindIncludesPhaseQOSAndRestarts(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			`global_pod_info{workspace="ws-a"}`:          {{Metric: map[string]string{"pod": "pod-a"}, Value: 1}},
			`global_pod_phase{workspace="ws-a"}`:         {{Metric: map[string]string{"pod": "pod-a", "phase": "Running"}, Value: 1}},
			`global_pod_qos_class{workspace="ws-a"}`:     {{Metric: map[string]string{"pod": "pod-a", "qos_class": "Burstable"}, Value: 1}},
			`global_pod_restart_count{workspace="ws-a"}`: {{Metric: map[string]string{"pod": "pod-a"}, Value: 2}},
		},
	}
	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/workload_metrics?workspaces=ws-a&workload_kind=pod", nil)
	rec := httptest.NewRecorder()

	h.WorkloadMetrics(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp MetricsResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, []string{"pod_info", "pod_phase", "pod_qos_class", "pod_restart_count"}, []string{
		resp.Results[0].MetricName,
		resp.Results[1].MetricName,
		resp.Results[2].MetricName,
		resp.Results[3].MetricName,
	})
	assert.ElementsMatch(t, []string{
		`global_pod_info{workspace="ws-a"}`,
		`global_pod_phase{workspace="ws-a"}`,
		`global_pod_qos_class{workspace="ws-a"}`,
		`global_pod_restart_count{workspace="ws-a"}`,
	}, mock.InstantCalls)
}
