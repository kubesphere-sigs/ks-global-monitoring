package handlers

import (
	"fmt"
	"net/http"

	"github.com/Gentleelephant/global-support/global-api-server/internal/response"
)

// NodeSummaryResponse is the response for NodeSummary.
type NodeSummaryResponse struct {
	response.Base
	Node                   string  `json:"node"`
	Cluster                string  `json:"cluster"`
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

// NodeSummary returns a single node summary.
func (h *Handlers) NodeSummary(w http.ResponseWriter, r *http.Request) {
	region := h.regionFromRequest(r)
	if !requireRegionAccess(w, r, region) {
		return
	}
	ctx := r.Context()
	node := r.PathValue("node")
	base := response.OKBase()

	ns := NodeSummaryResponse{
		Node: node,
	}

	m := map[string]string{"region": region, "node": node}

	// Populate cluster from query param or from first query result.
	if cluster := r.URL.Query().Get("cluster"); cluster != "" {
		m["cluster"] = cluster
	}

	queries := []struct {
		expr   string
		target *float64
	}{
		{fmt.Sprintf("sum(global_node_cpu_usage_cores%s)", matchers(m)), &ns.CPUUsageCores},
		{fmt.Sprintf("sum(global_node_cpu_allocatable_cores%s)", matchers(m)), &ns.CPUAllocatableCores},
		{fmt.Sprintf("sum(global_node_memory_usage_bytes%s)", matchers(m)), &ns.MemoryUsageBytes},
		{fmt.Sprintf("sum(global_node_memory_allocatable_bytes%s)", matchers(m)), &ns.MemoryAllocatableBytes},
		{fmt.Sprintf("sum(global_node_pod_total%s)", matchers(m)), &ns.PodTotal},
		{fmt.Sprintf("sum(global_node_pod_capacity%s)", matchers(m)), &ns.PodCapacity},
	}

	for _, q := range queries {
		samples, err := h.instant(ctx, q.expr)
		// Populate cluster/zone from the first non-empty query result
		if ns.Cluster == "" && len(samples) > 0 {
			if c, ok := samples[0].Metric["cluster"]; ok {
				ns.Cluster = c
			}
			ns.Zone = samples[0].Metric["zone"]
		}
		if err != nil {
			base.Status = response.StatusAdapterFailure
			base.Message = err.Error()
			continue
		}
		*q.target = firstValue(samples)
	}

	readySamples, err := h.instant(ctx, fmt.Sprintf("sum(global_node_ready%s)", matchers(m)))
	if err == nil && firstValue(readySamples) > 0 {
		ns.Ready = true
	}

	ns.Base = base
	ns.UpdatedAt = base.UpdatedAt

	response.JSON(w, http.StatusOK, ns)
}
