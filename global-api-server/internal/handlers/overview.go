package handlers

import (
	"fmt"
	"net/http"

	"github.com/Gentleelephant/global-support/global-api-server/internal/response"
)

// RegionOverviewResponse is the response for RegionOverview.
type RegionOverviewResponse struct {
	response.Base
	CPUUsageCores        float64 `json:"cpuUsageCores"`
	CPUCapacityCores     float64 `json:"cpuCapacityCores"`
	MemoryUsageBytes     float64 `json:"memoryUsageBytes"`
	MemoryCapacityBytes  float64 `json:"memoryCapacityBytes"`
	StorageUsageBytes    float64 `json:"storageUsageBytes"`
	StorageCapacityBytes float64 `json:"storageCapacityBytes"`
	NodeTotal            float64 `json:"nodeTotal"`
	NodeReadyTotal       float64 `json:"nodeReadyTotal"`
	ClusterTotal         float64 `json:"clusterTotal"`
	PodTotal             float64 `json:"podTotal"`
	RunningPodTotal      float64 `json:"runningPodTotal"`
	UpdatedAt            int64   `json:"updatedAt"`
}

// RegionOverview returns summary metrics for a Region.
func (h *Handlers) RegionOverview(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	region := h.regionFromRequest(r)
	base := response.OKBase()

	overview := RegionOverviewResponse{}
	m := map[string]string{"region": region}
	queries := map[string]*float64{
		fmt.Sprintf("sum(global_region_cpu_usage_cores%s)", matchers(m)):        &overview.CPUUsageCores,
		fmt.Sprintf("sum(global_region_cpu_capacity_cores%s)", matchers(m)):     &overview.CPUCapacityCores,
		fmt.Sprintf("sum(global_region_memory_usage_bytes%s)", matchers(m)):     &overview.MemoryUsageBytes,
		fmt.Sprintf("sum(global_region_memory_capacity_bytes%s)", matchers(m)):  &overview.MemoryCapacityBytes,
		fmt.Sprintf("sum(global_region_storage_usage_bytes%s)", matchers(m)):    &overview.StorageUsageBytes,
		fmt.Sprintf("sum(global_region_storage_capacity_bytes%s)", matchers(m)): &overview.StorageCapacityBytes,
		fmt.Sprintf("sum(global_region_node_total%s)", matchers(m)):             &overview.NodeTotal,
		fmt.Sprintf("sum(global_region_node_ready_total%s)", matchers(m)):       &overview.NodeReadyTotal,
		fmt.Sprintf("sum(global_region_cluster_total%s)", matchers(m)):          &overview.ClusterTotal,
		fmt.Sprintf("sum(global_region_pod_total%s)", matchers(m)):              &overview.PodTotal,
		fmt.Sprintf("sum(global_region_running_pod_total%s)", matchers(m)):      &overview.RunningPodTotal,
	}

	var lastErr error
	for expr, target := range queries {
		samples, err := h.instant(ctx, expr)
		if err != nil {
			lastErr = err
			continue
		}
		*target = sumSamples(samples)
	}
	if lastErr != nil {
		base.Status = response.StatusAdapterFailure
		base.Message = lastErr.Error()
	}
	overview.Base = base
	overview.UpdatedAt = base.UpdatedAt

	response.JSON(w, http.StatusOK, overview)
}

// GlobalOverview returns summary metrics aggregated across all Regions.
func (h *Handlers) GlobalOverview(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	base := response.OKBase()

	overview := RegionOverviewResponse{}
	queries := map[string]*float64{
		"sum(global_region_cpu_usage_cores)":                              &overview.CPUUsageCores,
		"sum(global_region_cpu_capacity_cores)":                           &overview.CPUCapacityCores,
		"sum(global_region_memory_usage_bytes)":                           &overview.MemoryUsageBytes,
		"sum(global_region_memory_capacity_bytes)":                        &overview.MemoryCapacityBytes,
		"sum(global_region_storage_usage_bytes)":                          &overview.StorageUsageBytes,
		"sum(global_region_storage_capacity_bytes)":                       &overview.StorageCapacityBytes,
		"sum(global_region_node_total)":                                   &overview.NodeTotal,
		"sum(global_region_node_ready_total)":                             &overview.NodeReadyTotal,
		"sum(global_region_cluster_total)":                                &overview.ClusterTotal,
		"sum(global_region_pod_total)":                                    &overview.PodTotal,
		"sum(global_region_running_pod_total)":                            &overview.RunningPodTotal,
	}

	var lastErr error
	for expr, target := range queries {
		samples, err := h.instant(ctx, expr)
		if err != nil {
			lastErr = err
			continue
		}
		*target = sumSamples(samples)
	}
	if lastErr != nil {
		base.Status = response.StatusAdapterFailure
		base.Message = lastErr.Error()
	}
	overview.Base = base
	overview.UpdatedAt = base.UpdatedAt

	response.JSON(w, http.StatusOK, overview)
}
