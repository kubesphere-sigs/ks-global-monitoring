package handlers

import (
	"fmt"
	"net/http"
	"sort"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/response"
)

// ClusterItem describes a cluster in the ListClusters response.
type ClusterItem struct {
	Cluster             string             `json:"cluster"`
	Zone                string             `json:"zone"`
	Status              response.Status    `json:"status"`
	CPUUsageCores       float64            `json:"cpuUsageCores"`
	CPUCapacityCores    float64            `json:"cpuCapacityCores"`
	MemoryUsageBytes    float64            `json:"memoryUsageBytes"`
	MemoryCapacityBytes float64            `json:"memoryCapacityBytes"`
	NodeTotal           float64            `json:"nodeTotal"`
	NodeReadyTotal      float64            `json:"nodeReadyTotal"`
	PodTotal            float64            `json:"podTotal"`
	RunningPodTotal     float64            `json:"runningPodTotal"`
	PodPhases           map[string]float64 `json:"podPhases"`
	WorkloadTotal       float64            `json:"workloadTotal"`
	UpdatedAt           int64              `json:"updatedAt"`
}

// ListClustersResponse is the response for ListClusters.
type ListClustersResponse struct {
	response.Base
	Items []ClusterItem `json:"items"`
}

// ListClusters returns cluster summaries for a Region.
func (h *Handlers) ListClusters(w http.ResponseWriter, r *http.Request) {
	region := h.regionFromRequest(r)
	if !requireRegionAccess(w, r, region) {
		return
	}
	ctx := r.Context()
	base := response.OKBase()

	m := map[string]string{"region": region}
	metricMap := map[string]func(item *ClusterItem, v float64){
		"global_cluster_cpu_usage_cores":       func(item *ClusterItem, v float64) { item.CPUUsageCores = v },
		"global_cluster_cpu_capacity_cores":    func(item *ClusterItem, v float64) { item.CPUCapacityCores = v },
		"global_cluster_memory_usage_bytes":    func(item *ClusterItem, v float64) { item.MemoryUsageBytes = v },
		"global_cluster_memory_capacity_bytes": func(item *ClusterItem, v float64) { item.MemoryCapacityBytes = v },
		"global_cluster_node_total":            func(item *ClusterItem, v float64) { item.NodeTotal = v },
		"global_cluster_node_ready_total":      func(item *ClusterItem, v float64) { item.NodeReadyTotal = v },
		"global_cluster_pod_total":             func(item *ClusterItem, v float64) { item.PodTotal = v },
		"global_cluster_running_pod_total":     func(item *ClusterItem, v float64) { item.RunningPodTotal = v },
		"global_cluster_workload_total":        func(item *ClusterItem, v float64) { item.WorkloadTotal = v },
	}

	items := make(map[string]*ClusterItem)
	var lastErr error
	for metric, setter := range metricMap {
		expr := fmt.Sprintf("sum by (cluster,zone) (%s%s)", metric, matchers(m))
		samples, err := h.instant(ctx, expr)
		if err != nil {
			lastErr = err
			continue
		}
		for _, s := range samples {
			cluster := s.Metric["cluster"]
			if cluster == "" {
				cluster = "unknown"
			}
			if items[cluster] == nil {
				items[cluster] = &ClusterItem{
					Cluster:   cluster,
					Zone:      s.Metric["zone"],
					Status:    response.StatusHealthy,
					PodPhases: make(map[string]float64),
					UpdatedAt: base.UpdatedAt,
				}
			}
			setter(items[cluster], s.Value)
		}
	}

	// Aggregate pod phases per cluster.
	phaseExpr := fmt.Sprintf("sum by (cluster,zone,phase) (global_pod_phase%s)", matchers(m))
	if phaseSamples, err := h.instant(ctx, phaseExpr); err != nil {
		lastErr = err
	} else {
		for _, s := range phaseSamples {
			cluster := s.Metric["cluster"]
			if cluster == "" {
				cluster = "unknown"
			}
			if items[cluster] == nil {
				items[cluster] = &ClusterItem{
					Cluster:   cluster,
					Zone:      s.Metric["zone"],
					Status:    response.StatusHealthy,
					PodPhases: make(map[string]float64),
					UpdatedAt: base.UpdatedAt,
				}
			}
			if phase := s.Metric["phase"]; phase != "" {
				items[cluster].PodPhases[phase] += s.Value
			}
		}
	}

	result := make([]ClusterItem, 0, len(items))
	for _, item := range items {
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

// ClusterNodeItem describes a node in the ListClusterNodes response.
type ClusterNodeItem struct {
	Node                   string  `json:"node"`
	Zone                   string  `json:"zone"`
	NodeRole               string  `json:"nodeRole"`
	Ready                  bool    `json:"ready"`
	CPUUsageCores          float64 `json:"cpuUsageCores"`
	CPUAllocatableCores    float64 `json:"cpuAllocatableCores"`
	MemoryUsageBytes       float64 `json:"memoryUsageBytes"`
	MemoryAllocatableBytes float64 `json:"memoryAllocatableBytes"`
	PodTotal               float64 `json:"podTotal"`
	PodCapacity            float64 `json:"podCapacity"`
	UpdatedAt              int64   `json:"updatedAt"`
}

// ListClusterNodesResponse is the response for ListClusterNodes.
type ListClusterNodesResponse struct {
	response.Base
	Items []ClusterNodeItem `json:"items"`
}

// ListClusterNodes returns node summaries for a cluster.
func (h *Handlers) ListClusterNodes(w http.ResponseWriter, r *http.Request) {
	region := h.regionFromRequest(r)
	if !requireRegionAccess(w, r, region) {
		return
	}
	ctx := r.Context()
	cluster := r.PathValue("cluster")
	base := response.OKBase()

	m := map[string]string{"region": region, "cluster": cluster}
	metricMap := map[string]func(item *ClusterNodeItem, v float64){
		"global_node_cpu_usage_cores":          func(item *ClusterNodeItem, v float64) { item.CPUUsageCores = v },
		"global_node_cpu_allocatable_cores":    func(item *ClusterNodeItem, v float64) { item.CPUAllocatableCores = v },
		"global_node_memory_usage_bytes":       func(item *ClusterNodeItem, v float64) { item.MemoryUsageBytes = v },
		"global_node_memory_allocatable_bytes": func(item *ClusterNodeItem, v float64) { item.MemoryAllocatableBytes = v },
		"global_node_pod_total":                func(item *ClusterNodeItem, v float64) { item.PodTotal = v },
		"global_node_pod_capacity":             func(item *ClusterNodeItem, v float64) { item.PodCapacity = v },
		"global_node_ready":                    func(item *ClusterNodeItem, v float64) { item.Ready = v > 0 },
	}

	items := make(map[string]*ClusterNodeItem)
	var lastErr error
	for metric, setter := range metricMap {
		expr := fmt.Sprintf("sum by (node,zone,node_role) (%s%s)", metric, matchers(m))
		samples, err := h.instant(ctx, expr)
		if err != nil {
			lastErr = err
			continue
		}
		for _, s := range samples {
			node := s.Metric["node"]
			if node == "" {
				node = "unknown"
			}
			if items[node] == nil {
				items[node] = &ClusterNodeItem{
					Node:      node,
					Zone:      s.Metric["zone"],
					NodeRole:  s.Metric["node_role"],
					UpdatedAt: base.UpdatedAt,
				}
			}
			setter(items[node], s.Value)
		}
	}

	result := make([]ClusterNodeItem, 0, len(items))
	for _, item := range items {
		result = append(result, *item)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Node < result[j].Node
	})

	if lastErr != nil {
		base.Status = response.StatusAdapterFailure
		base.Message = lastErr.Error()
	}

	response.JSON(w, http.StatusOK, ListClusterNodesResponse{Base: base, Items: result})
}
