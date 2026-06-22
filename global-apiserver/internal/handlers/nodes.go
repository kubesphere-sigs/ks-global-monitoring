package handlers

import (
	"fmt"
	"net/http"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/response"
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

	if cluster := r.URL.Query().Get("cluster"); cluster != "" {
		m["cluster"] = cluster
		ns.Cluster = cluster
	}

	// Query a labeled node series first so cluster/zone/nodeRole survive.
	metadataExprs := []string{
		fmt.Sprintf("sum by (cluster,zone,node_role) (global_node_ready%s)", matchers(m)),
		fmt.Sprintf("sum by (cluster,zone,node_role) (global_node_cpu_usage_cores%s)", matchers(m)),
	}
	for _, expr := range metadataExprs {
		samples, err := h.instant(ctx, expr)
		if err != nil || len(samples) == 0 {
			continue
		}
		if ns.Cluster == "" {
			ns.Cluster = samples[0].Metric["cluster"]
		}
		ns.Zone = samples[0].Metric["zone"]
		ns.NodeRole = samples[0].Metric["node_role"]
		if expr == metadataExprs[0] && firstValue(samples) > 0 {
			ns.Ready = true
		}
		break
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
	} else if err != nil {
		base.Status = response.StatusAdapterFailure
		base.Message = err.Error()
	}

	ns.Base = base
	ns.UpdatedAt = base.UpdatedAt

	response.JSON(w, http.StatusOK, ns)
}
