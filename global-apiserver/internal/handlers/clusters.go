package handlers

import (
	"fmt"
	"net/http"
	"sort"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/response"
)

// ClusterItem describes a cluster in the ListClusters response.
type ClusterItem struct {
	Fleet                string             `json:"fleet"`
	Cluster              string             `json:"cluster"`
	Zone                 string             `json:"zone"`
	Status               response.Status    `json:"status"`
	CPUUsageCores        float64            `json:"cpuUsageCores"`
	CPURequestsCores     float64            `json:"cpuRequestsCores"`
	CPULimitsCores       float64            `json:"cpuLimitsCores"`
	CPUCapacityCores     float64            `json:"cpuCapacityCores"`
	CPURequestPercent    float64            `json:"cpuRequestPercent"`
	CPULimitPercent      float64            `json:"cpuLimitPercent"`
	MemoryUsageBytes     float64            `json:"memoryUsageBytes"`
	MemoryRequestsBytes  float64            `json:"memoryRequestsBytes"`
	MemoryLimitsBytes    float64            `json:"memoryLimitsBytes"`
	MemoryCapacityBytes  float64            `json:"memoryCapacityBytes"`
	MemoryRequestPercent float64            `json:"memoryRequestPercent"`
	MemoryLimitPercent   float64            `json:"memoryLimitPercent"`
	DiskUsedBytes        float64            `json:"diskUsedBytes"`
	DiskCapacityBytes    float64            `json:"diskCapacityBytes"`
	DiskUsagePercent     float64            `json:"diskUsagePercent"`
	NodeTotal            float64            `json:"nodeTotal"`
	NodeReadyTotal       float64            `json:"nodeReadyTotal"`
	PodTotal             float64            `json:"podTotal"`
	PodCapacity          float64            `json:"podCapacity"`
	PodUsagePercent      float64            `json:"podUsagePercent"`
	RunningPodTotal      float64            `json:"runningPodTotal"`
	PodPhases            map[string]float64 `json:"podPhases"`
	WorkloadTotal        float64            `json:"workloadTotal"`
	UpdatedAt            int64              `json:"updatedAt"`
}

// ListClustersResponse is the response for ListClusters.
type ListClustersResponse struct {
	response.Base
	Items []ClusterItem `json:"items"`
}

// ListClusters returns cluster summaries filtered by query parameters.
func (h *Handlers) ListClusters(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	base := response.OKBase()
	selector := selectorFromParams(parseParams(r))

	metricMap := map[string]func(item *ClusterItem, v float64){
		"global_cluster_cpu_usage_cores":       func(item *ClusterItem, v float64) { item.CPUUsageCores = v },
		"global_cluster_cpu_requests_cores":    func(item *ClusterItem, v float64) { item.CPURequestsCores = v },
		"global_cluster_cpu_limits_cores":      func(item *ClusterItem, v float64) { item.CPULimitsCores = v },
		"global_cluster_cpu_capacity_cores":    func(item *ClusterItem, v float64) { item.CPUCapacityCores = v },
		"global_cluster_memory_usage_bytes":    func(item *ClusterItem, v float64) { item.MemoryUsageBytes = v },
		"global_cluster_memory_requests_bytes": func(item *ClusterItem, v float64) { item.MemoryRequestsBytes = v },
		"global_cluster_memory_limits_bytes":   func(item *ClusterItem, v float64) { item.MemoryLimitsBytes = v },
		"global_cluster_memory_capacity_bytes": func(item *ClusterItem, v float64) { item.MemoryCapacityBytes = v },
		"global_cluster_disk_used_bytes":       func(item *ClusterItem, v float64) { item.DiskUsedBytes = v },
		"global_cluster_disk_capacity_bytes":   func(item *ClusterItem, v float64) { item.DiskCapacityBytes = v },
		"global_cluster_node_total":            func(item *ClusterItem, v float64) { item.NodeTotal = v },
		"global_cluster_node_ready_total":      func(item *ClusterItem, v float64) { item.NodeReadyTotal = v },
		"global_cluster_pod_total":             func(item *ClusterItem, v float64) { item.PodTotal = v },
		"global_cluster_pod_capacity":          func(item *ClusterItem, v float64) { item.PodCapacity = v },
		"global_cluster_running_pod_total":     func(item *ClusterItem, v float64) { item.RunningPodTotal = v },
		"global_cluster_workload_total":        func(item *ClusterItem, v float64) { item.WorkloadTotal = v },
	}

	items := make(map[string]*ClusterItem)
	var lastErr error
	for metric, setter := range metricMap {
		expr := fmt.Sprintf("sum by (fleet, cluster, zone) (%s%s)", metric, matchers(selector))
		samples, err := h.instant(ctx, expr)
		if err != nil {
			lastErr = err
			continue
		}
		for _, s := range samples {
			fleet := s.Metric["fleet"]
			cluster := s.Metric["cluster"]
			if cluster == "" {
				cluster = "unknown"
			}
			if fleet == "" {
				fleet = "unknown"
			}
			key := fleet + "/" + cluster
			if items[key] == nil {
				items[key] = &ClusterItem{
					Fleet:     fleet,
					Cluster:   cluster,
					Zone:      s.Metric["zone"],
					Status:    response.StatusHealthy,
					PodPhases: make(map[string]float64),
					UpdatedAt: base.UpdatedAt,
				}
			}
			setter(items[key], s.Value)
		}
	}

	// Aggregate pod phases per cluster.
	phaseExpr := fmt.Sprintf("sum by (fleet, cluster, zone, phase) (global_pod_phase%s)", matchers(selector))
	if phaseSamples, err := h.instant(ctx, phaseExpr); err != nil {
		lastErr = err
	} else {
		for _, s := range phaseSamples {
			fleet := s.Metric["fleet"]
			cluster := s.Metric["cluster"]
			if cluster == "" {
				cluster = "unknown"
			}
			if fleet == "" {
				fleet = "unknown"
			}
			key := fleet + "/" + cluster
			if items[key] == nil {
				items[key] = &ClusterItem{
					Fleet:     fleet,
					Cluster:   cluster,
					Zone:      s.Metric["zone"],
					Status:    response.StatusHealthy,
					PodPhases: make(map[string]float64),
					UpdatedAt: base.UpdatedAt,
				}
			}
			if phase := s.Metric["phase"]; phase != "" {
				items[key].PodPhases[phase] += s.Value
			}
		}
	}

	result := make([]ClusterItem, 0, len(items))
	for _, item := range items {
		item.CPURequestPercent = percent(item.CPURequestsCores, item.CPUCapacityCores)
		item.CPULimitPercent = percent(item.CPULimitsCores, item.CPUCapacityCores)
		item.MemoryRequestPercent = percent(item.MemoryRequestsBytes, item.MemoryCapacityBytes)
		item.MemoryLimitPercent = percent(item.MemoryLimitsBytes, item.MemoryCapacityBytes)
		item.DiskUsagePercent = percent(item.DiskUsedBytes, item.DiskCapacityBytes)
		item.PodUsagePercent = percent(item.PodTotal, item.PodCapacity)
		result = append(result, *item)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Cluster < result[j].Cluster
	})

	if lastErr != nil {
		base.Status = response.StatusAdapterFailure
		base.Message = lastErr.Error()
	}

	response.JSON(w, http.StatusOK, ListClustersResponse{Base: base, Items: result})
}
