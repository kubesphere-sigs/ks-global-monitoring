package handlers

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlatformOverview_ReturnsAllPlatformPayloadWithoutSelectors(t *testing.T) {
	now := time.Now()
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			"count(count by (fleet) (global_fleet_cluster_total))":                 {{Value: 2}},
			"sum(global_fleet_cluster_total)":                                      {{Value: 3}},
			"sum(global_fleet_node_total)":                                         {{Value: 12}},
			"count(count by (fleet,workspace) (global_workspace_namespace_total))": {{Value: 4}},
			"count(global_namespace_info)":                                         {{Value: 9}},
			"sum(global_cluster_pod_total)":                                        {{Value: 30}},
			"count(global_deployment_info)":                                        {{Value: 5}},
			"count(global_statefulset_info)":                                       {{Value: 4}},
			"count(global_daemonset_info)":                                         {{Value: 3}},
			"count(global_job_info)":                                               {{Value: 2}},
			"count(global_cronjob_info)":                                           {{Value: 1}},
			"sum(global_cluster_cpu_usage_cores)":                                  {{Value: 6}},
			"sum(global_cluster_cpu_capacity_cores)":                               {{Value: 12}},
			"sum(global_fleet_memory_usage_bytes)":                                 {{Value: 30}},
			"sum(global_fleet_memory_capacity_bytes)":                              {{Value: 60}},
			"sum(global_fleet_storage_usage_bytes)":                                {{Value: 20}},
			"sum(global_fleet_storage_capacity_bytes)":                             {{Value: 80}},
			"count by (fleet) (global_fleet_cluster_total)": {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 1},
				{Metric: map[string]string{"fleet": "fleet-b"}, Value: 1},
				{Metric: map[string]string{"fleet": "fleet-c"}, Value: 1},
				{Metric: map[string]string{"fleet": ""}, Value: 1},
			},
			"global_fleet_adapter_up": {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 1},
				{Metric: map[string]string{"fleet": "fleet-b"}, Value: 0},
				{Metric: map[string]string{"fleet": "fleet-c"}, Value: 1},
			},
			"global_fleet_adapter_last_successful_collect_timestamp_seconds": {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: float64(now.Unix())},
				{Metric: map[string]string{"fleet": "fleet-b"}, Value: float64(now.Unix())},
				{Metric: map[string]string{"fleet": "fleet-c"}, Value: float64(now.Add(-10 * time.Minute).Unix())},
			},
			"count(global_cluster_node_ready_total > 0)": {{Value: 2}},
			"sum by (fleet) (global_fleet_cpu_usage_cores)": {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 9},
				{Metric: map[string]string{"fleet": "fleet-b"}, Value: 4},
			},
			"sum by (fleet) (global_fleet_cpu_capacity_cores)": {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 10},
				{Metric: map[string]string{"fleet": "fleet-b"}, Value: 10},
			},
			"sum by (fleet) (global_fleet_memory_usage_bytes)": {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 20},
				{Metric: map[string]string{"fleet": "fleet-b"}, Value: 3},
			},
			"sum by (fleet) (global_fleet_memory_capacity_bytes)": {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 40},
				{Metric: map[string]string{"fleet": "fleet-b"}, Value: 10},
			},
			"sum by (fleet,cluster) (global_cluster_cpu_usage_cores)": {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1"}, Value: 7},
				{Metric: map[string]string{"fleet": "fleet-b", "cluster": "c2"}, Value: 6},
			},
			"sum by (fleet,cluster) (global_cluster_cpu_capacity_cores)": {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1"}, Value: 10},
				{Metric: map[string]string{"fleet": "fleet-b", "cluster": "c2"}, Value: 20},
			},
			"sum by (fleet,cluster) (global_cluster_memory_usage_bytes)": {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1"}, Value: 5},
				{Metric: map[string]string{"fleet": "fleet-b", "cluster": "c2"}, Value: 18},
			},
			"sum by (fleet,cluster) (global_cluster_memory_capacity_bytes)": {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1"}, Value: 10},
				{Metric: map[string]string{"fleet": "fleet-b", "cluster": "c2"}, Value: 20},
			},
		},
		RangeResponse: []prometheus.Series{{
			Points: []prometheus.Point{
				{Timestamp: now.Add(-5 * time.Minute), Value: 41},
				{Timestamp: now, Value: 50},
			},
		}},
	}

	h := New(testConfig(), mock)
	req := httptest.NewRequest(http.MethodGet, "/platform-overview?fleets=ignored&limit=1&time_range=30m&step=10m", nil)
	rec := httptest.NewRecorder()

	h.PlatformOverview(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	var resp PlatformOverviewResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Equal(t, 2.0, resp.ResourceStats.RegionTotal)
	assert.Equal(t, 3.0, resp.ResourceStats.ClusterTotal)
	assert.Equal(t, 12.0, resp.ResourceStats.NodeTotal)
	assert.Equal(t, 4.0, resp.ResourceStats.WorkspaceTotal)
	assert.Equal(t, 9.0, resp.ResourceStats.NamespaceTotal)
	assert.Equal(t, 15.0, resp.ResourceStats.WorkloadTotal)
	assert.Nil(t, resp.ResourceStats.UserTotal)
	assert.Equal(t, 50.0, resp.RealtimeUsage.CPUUsagePercent)
	assert.Equal(t, 50.0, resp.RealtimeUsage.MemoryUsagePercent)
	assert.Equal(t, 25.0, resp.RealtimeUsage.StorageUsagePercent)
	require.Len(t, resp.RealtimeUsage.CPUUsagePercentSeries, 2)
	assert.Equal(t, 3.0, resp.RegionStatus.Total)
	assert.Equal(t, 1.0, resp.RegionStatus.Normal)
	assert.Equal(t, 1.0, resp.RegionStatus.Abnormal)
	assert.Equal(t, 1.0, resp.RegionStatus.Delayed)
	assert.Equal(t, 3.0, resp.MemberClusterStatus.Total)
	assert.Equal(t, 2.0, resp.MemberClusterStatus.Running)
	assert.Contains(t, mock.InstantCalls, "count(global_cluster_node_ready_total > 0)")
	assert.NotContains(t, mock.InstantCalls, "sum(global_cluster_node_ready_total > 0)")
	assert.Nil(t, resp.MemberClusterStatus.Updating)
	assert.Nil(t, resp.MemberClusterStatus.Unready)
	assert.Nil(t, resp.MemberClusterStatus.Failed)
	require.Len(t, resp.TopRegions, 1)
	assert.Equal(t, "fleet-a", resp.TopRegions[0].Region)
	assert.Equal(t, 90.0, resp.TopRegions[0].CPUUsagePercent)
	assert.Equal(t, 50.0, resp.TopRegions[0].MemoryUsagePercent)
	require.Len(t, resp.TopClusters, 1)
	assert.Equal(t, "c1", resp.TopClusters[0].Cluster)
	assert.Equal(t, 70.0, resp.TopClusters[0].CPUUsagePercent)
	assert.Equal(t, 50.0, resp.TopClusters[0].MemoryUsagePercent)
	assert.Equal(t, []string{"sum(global_cluster_cpu_usage_cores) / sum(global_cluster_cpu_capacity_cores) * 100"}, mock.RangeCalls)

	for _, call := range append(append([]string{}, mock.InstantCalls...), mock.RangeCalls...) {
		assert.False(t, strings.Contains(call, "{fleet="), "platform overview must not add fleet selectors: %s", call)
		assert.False(t, strings.Contains(call, "{cluster="), "platform overview must not add cluster selectors: %s", call)
		assert.False(t, strings.Contains(call, "{workspace="), "platform overview must not add workspace selectors: %s", call)
		assert.False(t, strings.Contains(call, "{namespace="), "platform overview must not add namespace selectors: %s", call)
	}
}

func TestPlatformMemberClusterStatus_UsesCountForRunningClusters(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			"sum(global_fleet_cluster_total)":            {{Value: 100}},
			"count(global_cluster_node_ready_total > 0)": {{Value: 100}},
			"sum(global_cluster_node_ready_total > 0)":   {{Value: 1000}},
		},
	}
	h := New(testConfig(), mock)
	var lastErr error

	status := h.platformMemberClusterStatus(context.Background(), &lastErr)
	require.NoError(t, lastErr)
	assert.Equal(t, 100.0, status.Total)
	assert.Equal(t, 100.0, status.Running)
	assert.Contains(t, mock.InstantCalls, "count(global_cluster_node_ready_total > 0)")
	assert.NotContains(t, mock.InstantCalls, "sum(global_cluster_node_ready_total > 0)")
}

func TestPlatformOverviewLimit_DefaultsToFive(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/platform-overview", nil)
	assert.Equal(t, 5, platformOverviewLimit(req))

	req = httptest.NewRequest(http.MethodGet, "/platform-overview?limit=2", nil)
	assert.Equal(t, 2, platformOverviewLimit(req))

	req = httptest.NewRequest(http.MethodGet, "/platform-overview?limit=bad", nil)
	assert.Equal(t, 5, platformOverviewLimit(req))
}

func TestPlatformTopSorting_FiltersNaNAndInf(t *testing.T) {
	regions := sortedTopRegions(map[string]*PlatformTopRegion{
		"nan":   {Region: "nan", CPUUsagePercent: math.NaN(), MemoryUsagePercent: 10},
		"inf":   {Region: "inf", CPUUsagePercent: math.Inf(1), MemoryUsagePercent: 10},
		"valid": {Region: "valid", CPUUsagePercent: 50, MemoryUsagePercent: 40},
	}, 5)
	require.Len(t, regions, 1)
	assert.Equal(t, "valid", regions[0].Region)

	clusters := sortedTopClusters(map[string]*PlatformTopCluster{
		"nan":   {Region: "r1", Cluster: "nan", CPUUsagePercent: math.NaN(), MemoryUsagePercent: 10},
		"inf":   {Region: "r1", Cluster: "inf", CPUUsagePercent: math.Inf(-1), MemoryUsagePercent: 10},
		"valid": {Region: "r1", Cluster: "valid", CPUUsagePercent: 50, MemoryUsagePercent: 40},
	}, 5)
	require.Len(t, clusters, 1)
	assert.Equal(t, "valid", clusters[0].Cluster)
}

func TestPlatformOverview_CPUTrendEmptyOrErrorReturnsEmptyArray(t *testing.T) {
	h := New(testConfig(), &prometheus.MockClient{})
	usage := PlatformRealtimeUsage{}
	var lastErr error

	req := httptest.NewRequest(http.MethodGet, "/platform-overview", nil)
	h.fillPlatformRealtimeUsage(req.Context(), parseParams(req), &usage, &lastErr)
	require.NoError(t, lastErr)
	assert.NotNil(t, usage.CPUUsagePercentSeries)
	assert.Empty(t, usage.CPUUsagePercentSeries)

	h = New(testConfig(), &prometheus.MockClient{RangeErr: assert.AnError})
	usage = PlatformRealtimeUsage{}
	lastErr = nil
	h.fillPlatformRealtimeUsage(req.Context(), parseParams(req), &usage, &lastErr)
	require.Error(t, lastErr)
	assert.NotNil(t, usage.CPUUsagePercentSeries)
	assert.Empty(t, usage.CPUUsagePercentSeries)
}

func TestPlatformOverviewTopLists_FilterMissingCapacity(t *testing.T) {
	mock := &prometheus.MockClient{
		InstantResults: map[string][]prometheus.Sample{
			"sum by (fleet) (global_fleet_cpu_usage_cores)": {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 9},
				{Metric: map[string]string{"fleet": "fleet-missing"}, Value: 100},
			},
			"sum by (fleet) (global_fleet_cpu_capacity_cores)": {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 10},
			},
			"sum by (fleet) (global_fleet_memory_usage_bytes)": {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 20},
				{Metric: map[string]string{"fleet": "fleet-missing"}, Value: 50},
			},
			"sum by (fleet) (global_fleet_memory_capacity_bytes)": {
				{Metric: map[string]string{"fleet": "fleet-a"}, Value: 40},
			},
			"sum by (fleet,cluster) (global_cluster_cpu_usage_cores)": {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1"}, Value: 7},
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "missing"}, Value: 100},
			},
			"sum by (fleet,cluster) (global_cluster_cpu_capacity_cores)": {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1"}, Value: 10},
			},
			"sum by (fleet,cluster) (global_cluster_memory_usage_bytes)": {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1"}, Value: 5},
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "missing"}, Value: 50},
			},
			"sum by (fleet,cluster) (global_cluster_memory_capacity_bytes)": {
				{Metric: map[string]string{"fleet": "fleet-a", "cluster": "c1"}, Value: 10},
			},
		},
	}
	h := New(testConfig(), mock)
	var lastErr error

	regions := h.platformTopRegions(context.Background(), 5, &lastErr)
	require.NoError(t, lastErr)
	require.Len(t, regions, 1)
	assert.Equal(t, "fleet-a", regions[0].Region)

	clusters := h.platformTopClusters(context.Background(), 5, &lastErr)
	require.NoError(t, lastErr)
	require.Len(t, clusters, 1)
	assert.Equal(t, "c1", clusters[0].Cluster)
}
