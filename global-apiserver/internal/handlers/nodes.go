package handlers

import (
	"fmt"
	"net/http"
	"sort"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/response"
)

// NodeItem is the response shape for /nodes.
type NodeItem struct {
	Fleet                  string   `json:"fleet"`
	Node                   string   `json:"node"`
	Cluster                string   `json:"cluster"`
	NodeRoles              []string `json:"nodeRoles"`
	Ready                  bool     `json:"ready"`
	CPUUsageCores          float64  `json:"cpuUsageCores"`
	CPUAllocatableCores    float64  `json:"cpuAllocatableCores"`
	MemoryUsageBytes       float64  `json:"memoryUsageBytes"`
	MemoryAllocatableBytes float64  `json:"memoryAllocatableBytes"`
	PodTotal               float64  `json:"podTotal"`
	PodCapacity            float64  `json:"podCapacity"`
	UpdatedAt              int64    `json:"updatedAt"`
}

// ListNodesResponse is the response for /nodes.
type ListNodesResponse struct {
	response.Base
	Items []NodeItem `json:"items"`
	Total int        `json:"total"`
}

// ListNodes returns node summaries filtered by fleet/cluster/node.
func (h *Handlers) ListNodes(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	base := response.OKBase()
	selector := selectorFromParams(parseParams(r))

	metricMap := map[string]func(item *NodeItem, v float64){
		"global_node_cpu_usage_cores":          func(item *NodeItem, v float64) { item.CPUUsageCores = v },
		"global_node_cpu_allocatable_cores":    func(item *NodeItem, v float64) { item.CPUAllocatableCores = v },
		"global_node_memory_usage_bytes":       func(item *NodeItem, v float64) { item.MemoryUsageBytes = v },
		"global_node_memory_allocatable_bytes": func(item *NodeItem, v float64) { item.MemoryAllocatableBytes = v },
		"global_node_pod_total":                func(item *NodeItem, v float64) { item.PodTotal = v },
		"global_node_pod_capacity":             func(item *NodeItem, v float64) { item.PodCapacity = v },
		"global_node_ready":                    func(item *NodeItem, v float64) { item.Ready = v > 0 },
	}

	items := make(map[string]*NodeItem)
	roles := make(map[string]map[string]struct{})
	var lastErr error
	for metric, setter := range metricMap {
		expr := fmt.Sprintf("sum by (fleet, cluster, node, node_role) (%s%s)", metric, matchers(selector))
		samples, err := h.instant(ctx, expr)
		if err != nil {
			lastErr = err
			continue
		}
		for _, s := range samples {
			fleet := s.Metric["fleet"]
			cluster := s.Metric["cluster"]
			node := s.Metric["node"]
			if fleet == "" {
				fleet = "unknown"
			}
			if cluster == "" {
				cluster = "unknown"
			}
			if node == "" {
				node = "unknown"
			}
			key := fleet + "/" + cluster + "/" + node
			if items[key] == nil {
				items[key] = &NodeItem{
					Fleet:     fleet,
					Node:      node,
					Cluster:   cluster,
					UpdatedAt: base.UpdatedAt,
				}
				roles[key] = make(map[string]struct{})
			}
			if role := s.Metric["node_role"]; role != "" {
				roles[key][role] = struct{}{}
			}
			setter(items[key], s.Value)
		}
	}

	for key, item := range items {
		roleSet := roles[key]
		item.NodeRoles = make([]string, 0, len(roleSet))
		for role := range roleSet {
			item.NodeRoles = append(item.NodeRoles, role)
		}
		sort.Strings(item.NodeRoles)
	}

	result := make([]NodeItem, 0, len(items))
	for _, item := range items {
		result = append(result, *item)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Fleet != result[j].Fleet {
			return result[i].Fleet < result[j].Fleet
		}
		if result[i].Cluster != result[j].Cluster {
			return result[i].Cluster < result[j].Cluster
		}
		return result[i].Node < result[j].Node
	})

	if lastErr != nil {
		base.Status = response.StatusAdapterFailure
		base.Message = lastErr.Error()
	}

	response.JSON(w, http.StatusOK, ListNodesResponse{
		Base:  base,
		Items: result,
		Total: len(result),
	})
}
