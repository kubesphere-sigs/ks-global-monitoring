package handlers

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"sort"
	"sync"
	"time"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/response"
)

const platformOverviewTimeout = 10 * time.Second

// PlatformResourceStats contains all count cards for the platform overview page.
type PlatformResourceStats struct {
	RegionTotal    float64  `json:"regionTotal"`
	ClusterTotal   float64  `json:"clusterTotal"`
	NodeTotal      float64  `json:"nodeTotal"`
	WorkspaceTotal float64  `json:"workspaceTotal"`
	NamespaceTotal float64  `json:"namespaceTotal"`
	WorkloadTotal  float64  `json:"workloadTotal"`
	PodTotal       float64  `json:"podTotal"`
	UserTotal      *float64 `json:"userTotal"`
}

// PlatformRealtimeUsage contains realtime resource usage and the CPU trend.
type PlatformRealtimeUsage struct {
	CPUUsageCores         float64           `json:"cpuUsageCores"`
	CPUCapacityCores      float64           `json:"cpuCapacityCores"`
	CPUUsagePercent       float64           `json:"cpuUsagePercent"`
	MemoryUsageBytes      float64           `json:"memoryUsageBytes"`
	MemoryCapacityBytes   float64           `json:"memoryCapacityBytes"`
	MemoryUsagePercent    float64           `json:"memoryUsagePercent"`
	StorageUsageBytes     float64           `json:"storageUsageBytes"`
	StorageCapacityBytes  float64           `json:"storageCapacityBytes"`
	StorageUsagePercent   float64           `json:"storageUsagePercent"`
	CPUUsagePercentSeries []TimeseriesPoint `json:"cpuUsagePercentSeries"`
}

// RegionStatusSummary contains Region health counts for the platform overview.
type RegionStatusSummary struct {
	Total    float64 `json:"total"`
	Normal   float64 `json:"normal"`
	Abnormal float64 `json:"abnormal"`
	Delayed  float64 `json:"delayed"`
}

// MemberClusterStatusSummary contains member cluster status counts.
type MemberClusterStatusSummary struct {
	Total    float64  `json:"total"`
	Running  float64  `json:"running"`
	Updating *float64 `json:"updating"`
	Unready  *float64 `json:"unready"`
	Failed   *float64 `json:"failed"`
}

// PlatformTopRegion is one Region usage-ranking row.
type PlatformTopRegion struct {
	Region             string  `json:"region"`
	CPUUsagePercent    float64 `json:"cpuUsagePercent"`
	MemoryUsagePercent float64 `json:"memoryUsagePercent"`
}

// PlatformTopCluster is one member-cluster usage-ranking row.
type PlatformTopCluster struct {
	Cluster            string  `json:"cluster"`
	Region             string  `json:"region"`
	CPUUsagePercent    float64 `json:"cpuUsagePercent"`
	MemoryUsagePercent float64 `json:"memoryUsagePercent"`
}

// PlatformOverviewResponse is the page-level response for the platform overview.
type PlatformOverviewResponse struct {
	response.Base
	ResourceStats       PlatformResourceStats      `json:"resourceStats"`
	RealtimeUsage       PlatformRealtimeUsage      `json:"realtimeUsage"`
	RegionStatus        RegionStatusSummary        `json:"regionStatus"`
	MemberClusterStatus MemberClusterStatusSummary `json:"memberClusterStatus"`
	TopRegions          []PlatformTopRegion        `json:"topRegions"`
	TopClusters         []PlatformTopCluster       `json:"topClusters"`
}

// PlatformOverview returns the all-platform overview payload. It intentionally
// does not accept business selectors; this page is always a global summary.
func (h *Handlers) PlatformOverview(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), platformOverviewTimeout)
	defer cancel()
	base := response.OKBase()
	params := parseParams(r)
	limit := platformOverviewLimit(r)

	resp, lastErr := h.collectPlatformOverview(ctx, params, limit)

	if lastErr != nil {
		base.Status = response.StatusAdapterFailure
		base.Message = lastErr.Error()
	}
	resp.Base = base
	resp.UpdatedAt = base.UpdatedAt

	response.JSON(w, http.StatusOK, resp)
}

func (h *Handlers) collectPlatformOverview(ctx context.Context, params queryParams, limit int) (PlatformOverviewResponse, error) {
	var resp PlatformOverviewResponse
	errs := make([]error, 6)

	var wg sync.WaitGroup
	wg.Add(6)
	go func() {
		defer wg.Done()
		h.fillPlatformResourceStats(ctx, &resp.ResourceStats, &errs[0])
	}()
	go func() {
		defer wg.Done()
		resp.RealtimeUsage = PlatformRealtimeUsage{CPUUsagePercentSeries: []TimeseriesPoint{}}
		h.fillPlatformRealtimeUsage(ctx, params, &resp.RealtimeUsage, &errs[1])
	}()
	go func() {
		defer wg.Done()
		resp.RegionStatus = h.platformRegionStatus(ctx, &errs[2])
	}()
	go func() {
		defer wg.Done()
		resp.MemberClusterStatus = h.platformMemberClusterStatus(ctx, &errs[3])
	}()
	go func() {
		defer wg.Done()
		resp.TopRegions = h.platformTopRegions(ctx, limit, &errs[4])
	}()
	go func() {
		defer wg.Done()
		resp.TopClusters = h.platformTopClusters(ctx, limit, &errs[5])
	}()
	wg.Wait()

	for _, err := range errs {
		if err != nil {
			return resp, err
		}
	}
	return resp, nil
}

func platformOverviewLimit(r *http.Request) int {
	return parseLimit(r.URL.Query().Get("limit"), 5)
}

func (h *Handlers) fillPlatformResourceStats(ctx context.Context, stats *PlatformResourceStats, lastErr *error) {
	queries := []struct {
		expr   string
		target *float64
	}{
		{"count(count by (fleet) (global_fleet_cluster_total))", &stats.RegionTotal},
		{"sum(global_fleet_cluster_total)", &stats.ClusterTotal},
		{"sum(global_fleet_node_total)", &stats.NodeTotal},
		{"count(count by (fleet,workspace) (global_workspace_namespace_total))", &stats.WorkspaceTotal},
		{"count(global_namespace_info)", &stats.NamespaceTotal},
		{"sum(global_cluster_pod_total)", &stats.PodTotal},
	}
	for _, query := range queries {
		samples, err := h.instant(ctx, query.expr)
		if err != nil {
			recordFirstErr(lastErr, err)
			continue
		}
		*query.target = sumSamples(samples)
	}

	for _, expr := range []string{
		"count(global_deployment_info)",
		"count(global_statefulset_info)",
		"count(global_daemonset_info)",
		"count(global_job_info)",
		"count(global_cronjob_info)",
	} {
		samples, err := h.instant(ctx, expr)
		if err != nil {
			recordFirstErr(lastErr, err)
			continue
		}
		stats.WorkloadTotal += sumSamples(samples)
	}
}

func (h *Handlers) fillPlatformRealtimeUsage(ctx context.Context, params queryParams, usage *PlatformRealtimeUsage, lastErr *error) {
	usage.CPUUsagePercentSeries = []TimeseriesPoint{}
	queries := []struct {
		expr   string
		target *float64
	}{
		{"sum(global_cluster_cpu_usage_cores)", &usage.CPUUsageCores},
		{"sum(global_cluster_cpu_capacity_cores)", &usage.CPUCapacityCores},
		{"sum(global_fleet_memory_usage_bytes)", &usage.MemoryUsageBytes},
		{"sum(global_fleet_memory_capacity_bytes)", &usage.MemoryCapacityBytes},
		{"sum(global_fleet_storage_usage_bytes)", &usage.StorageUsageBytes},
		{"sum(global_fleet_storage_capacity_bytes)", &usage.StorageCapacityBytes},
	}
	for _, query := range queries {
		samples, err := h.instant(ctx, query.expr)
		if err != nil {
			recordFirstErr(lastErr, err)
			continue
		}
		*query.target = sumSamples(samples)
	}
	usage.CPUUsagePercent = percent(usage.CPUUsageCores, usage.CPUCapacityCores)
	usage.MemoryUsagePercent = percent(usage.MemoryUsageBytes, usage.MemoryCapacityBytes)
	usage.StorageUsagePercent = percent(usage.StorageUsageBytes, usage.StorageCapacityBytes)

	expr := "sum(global_cluster_cpu_usage_cores) / sum(global_cluster_cpu_capacity_cores) * 100"
	seriesList, err := h.rangeQuery(ctx, expr, params.start, params.end, params.step)
	if err != nil {
		recordFirstErr(lastErr, err)
		return
	}
	if len(seriesList) == 0 {
		return
	}
	usage.CPUUsagePercentSeries = make([]TimeseriesPoint, 0, len(seriesList[0].Points))
	for _, p := range seriesList[0].Points {
		usage.CPUUsagePercentSeries = append(usage.CPUUsagePercentSeries, TimeseriesPoint{
			Timestamp: p.Timestamp.Unix(),
			Value:     p.Value,
		})
	}
}

func (h *Handlers) platformRegionStatus(ctx context.Context, lastErr *error) RegionStatusSummary {
	fleetSamples, err := h.instant(ctx, "count by (fleet) (global_fleet_cluster_total)")
	if err != nil {
		recordFirstErr(lastErr, err)
		return RegionStatusSummary{}
	}

	upIndex := make(map[string]bool)
	if upSamples, err := h.instant(ctx, "global_fleet_adapter_up"); err != nil {
		recordFirstErr(lastErr, err)
	} else {
		for _, s := range upSamples {
			if name := s.Metric["fleet"]; name != "" && s.Value > 0 {
				upIndex[name] = true
			}
		}
	}

	freshnessIndex := make(map[string]float64)
	if freshSamples, err := h.instant(ctx, "global_fleet_adapter_last_successful_collect_timestamp_seconds"); err != nil {
		recordFirstErr(lastErr, err)
	} else {
		for _, s := range freshSamples {
			if name := s.Metric["fleet"]; name != "" {
				freshnessIndex[name] = s.Value
			}
		}
	}

	now := float64(time.Now().Unix())
	summary := RegionStatusSummary{}
	for _, s := range fleetSamples {
		name := s.Metric["fleet"]
		if name == "" {
			continue
		}
		summary.Total++
		ts, ok := freshnessIndex[name]
		if !ok || now-ts > freshnessThreshold.Seconds() {
			summary.Delayed++
			continue
		}
		if upIndex[name] {
			summary.Normal++
		} else {
			summary.Abnormal++
		}
	}
	return summary
}

func (h *Handlers) platformMemberClusterStatus(ctx context.Context, lastErr *error) MemberClusterStatusSummary {
	summary := MemberClusterStatusSummary{}
	if samples, err := h.instant(ctx, "sum(global_fleet_cluster_total)"); err != nil {
		recordFirstErr(lastErr, err)
	} else {
		summary.Total = sumSamples(samples)
	}
	if samples, err := h.instant(ctx, "count(global_cluster_node_ready_total > 0)"); err != nil {
		recordFirstErr(lastErr, err)
	} else {
		summary.Running = sumSamples(samples)
	}
	return summary
}

func (h *Handlers) platformTopRegions(ctx context.Context, limit int, lastErr *error) []PlatformTopRegion {
	type usage struct {
		cpuUsage, cpuCapacity       float64
		memoryUsage, memoryCapacity float64
	}
	values := make(map[string]*usage)
	ensure := func(region string) *usage {
		if values[region] == nil {
			values[region] = &usage{}
		}
		return values[region]
	}
	queries := []struct {
		expr string
		set  func(item *usage, v float64)
	}{
		{"sum by (fleet) (global_fleet_cpu_usage_cores)", func(item *usage, v float64) { item.cpuUsage = v }},
		{"sum by (fleet) (global_fleet_cpu_capacity_cores)", func(item *usage, v float64) { item.cpuCapacity = v }},
		{"sum by (fleet) (global_fleet_memory_usage_bytes)", func(item *usage, v float64) { item.memoryUsage = v }},
		{"sum by (fleet) (global_fleet_memory_capacity_bytes)", func(item *usage, v float64) { item.memoryCapacity = v }},
	}
	for _, query := range queries {
		samples, err := h.instant(ctx, query.expr)
		if err != nil {
			recordFirstErr(lastErr, err)
			continue
		}
		for _, s := range samples {
			region := s.Metric["fleet"]
			if region == "" {
				continue
			}
			query.set(ensure(region), s.Value)
		}
	}

	items := make(map[string]*PlatformTopRegion, len(values))
	for region, value := range values {
		if value.cpuCapacity <= 0 || value.memoryCapacity <= 0 {
			continue
		}
		cpuUsagePercent := percent(value.cpuUsage, value.cpuCapacity)
		memoryUsagePercent := percent(value.memoryUsage, value.memoryCapacity)
		if !validPercent(cpuUsagePercent) || !validPercent(memoryUsagePercent) {
			continue
		}
		items[region] = &PlatformTopRegion{Region: region, CPUUsagePercent: cpuUsagePercent, MemoryUsagePercent: memoryUsagePercent}
	}
	return sortedTopRegions(items, limit)
}

func (h *Handlers) platformTopClusters(ctx context.Context, limit int, lastErr *error) []PlatformTopCluster {
	type usage struct {
		region, cluster             string
		cpuUsage, cpuCapacity       float64
		memoryUsage, memoryCapacity float64
	}
	values := make(map[string]*usage)
	ensure := func(region, cluster string) *usage {
		key := fmt.Sprintf("%s/%s", region, cluster)
		if values[key] == nil {
			values[key] = &usage{region: region, cluster: cluster}
		}
		return values[key]
	}
	queries := []struct {
		expr string
		set  func(item *usage, v float64)
	}{
		{"sum by (fleet,cluster) (global_cluster_cpu_usage_cores)", func(item *usage, v float64) { item.cpuUsage = v }},
		{"sum by (fleet,cluster) (global_cluster_cpu_capacity_cores)", func(item *usage, v float64) { item.cpuCapacity = v }},
		{"sum by (fleet,cluster) (global_cluster_memory_usage_bytes)", func(item *usage, v float64) { item.memoryUsage = v }},
		{"sum by (fleet,cluster) (global_cluster_memory_capacity_bytes)", func(item *usage, v float64) { item.memoryCapacity = v }},
	}
	for _, query := range queries {
		samples, err := h.instant(ctx, query.expr)
		if err != nil {
			recordFirstErr(lastErr, err)
			continue
		}
		for _, s := range samples {
			region := s.Metric["fleet"]
			cluster := s.Metric["cluster"]
			if region == "" || cluster == "" {
				continue
			}
			query.set(ensure(region, cluster), s.Value)
		}
	}

	items := make(map[string]*PlatformTopCluster, len(values))
	for key, value := range values {
		if value.cpuCapacity <= 0 || value.memoryCapacity <= 0 {
			continue
		}
		cpuUsagePercent := percent(value.cpuUsage, value.cpuCapacity)
		memoryUsagePercent := percent(value.memoryUsage, value.memoryCapacity)
		if !validPercent(cpuUsagePercent) || !validPercent(memoryUsagePercent) {
			continue
		}
		items[key] = &PlatformTopCluster{Region: value.region, Cluster: value.cluster, CPUUsagePercent: cpuUsagePercent, MemoryUsagePercent: memoryUsagePercent}
	}
	return sortedTopClusters(items, limit)
}

func recordFirstErr(target *error, err error) {
	if err != nil && *target == nil {
		*target = err
	}
}

func validPercent(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func sortedTopRegions(items map[string]*PlatformTopRegion, limit int) []PlatformTopRegion {
	result := make([]PlatformTopRegion, 0, len(items))
	for _, item := range items {
		if !validPercent(item.CPUUsagePercent) || !validPercent(item.MemoryUsagePercent) {
			continue
		}
		result = append(result, *item)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].CPUUsagePercent == result[j].CPUUsagePercent {
			return result[i].Region < result[j].Region
		}
		return result[i].CPUUsagePercent > result[j].CPUUsagePercent
	})
	if limit > 0 && len(result) > limit {
		result = result[:limit]
	}
	return result
}

func sortedTopClusters(items map[string]*PlatformTopCluster, limit int) []PlatformTopCluster {
	result := make([]PlatformTopCluster, 0, len(items))
	for _, item := range items {
		if !validPercent(item.CPUUsagePercent) || !validPercent(item.MemoryUsagePercent) {
			continue
		}
		result = append(result, *item)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].CPUUsagePercent == result[j].CPUUsagePercent {
			if result[i].Region != result[j].Region {
				return result[i].Region < result[j].Region
			}
			return result[i].Cluster < result[j].Cluster
		}
		return result[i].CPUUsagePercent > result[j].CPUUsagePercent
	})
	if limit > 0 && len(result) > limit {
		result = result[:limit]
	}
	return result
}
