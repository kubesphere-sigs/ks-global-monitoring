package handlers

import (
	"fmt"
	"net/http"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/response"
)

// WorkspaceUsageResponse is the response for WorkspaceUsage.
type WorkspaceUsageResponse struct {
	response.Base
	Workspace        string             `json:"workspace"`
	CPUUsedCores     float64            `json:"cpuUsedCores"`
	MemoryUsedBytes  float64            `json:"memoryUsedBytes"`
	StorageUsedBytes float64            `json:"storageUsedBytes"`
	PodTotal         float64            `json:"podTotal"`
	RunningPodTotal  float64            `json:"runningPodTotal"`
	PodPhases        map[string]float64 `json:"podPhases"`
	WorkloadTotal    float64            `json:"workloadTotal"`
	NamespaceTotal   float64            `json:"namespaceTotal"`
	UpdatedAt        int64              `json:"updatedAt"`
}

// WorkspaceUsage returns aggregated resource usage for a workspace.
func (h *Handlers) WorkspaceUsage(w http.ResponseWriter, r *http.Request) {
	workspace := r.PathValue("workspace")
	if !requireWorkspaceAccess(w, r, workspace) {
		return
	}
	ctx := r.Context()
	region := h.regionFromRequest(r)
	base := response.OKBase()

	usage := WorkspaceUsageResponse{
		Workspace: workspace,
		PodPhases: make(map[string]float64),
	}
	m := map[string]string{"workspace": workspace}
	if region != "" {
		m["region"] = region
	}
	queries := map[string]*float64{
		fmt.Sprintf("sum(global_workspace_cpu_used_cores%s)", matchers(m)):     &usage.CPUUsedCores,
		fmt.Sprintf("sum(global_workspace_memory_used_bytes%s)", matchers(m)):  &usage.MemoryUsedBytes,
		fmt.Sprintf("sum(global_workspace_storage_used_bytes%s)", matchers(m)): &usage.StorageUsedBytes,
		fmt.Sprintf("sum(global_workspace_pod_total%s)", matchers(m)):          &usage.PodTotal,
		fmt.Sprintf("sum(global_workspace_running_pod_total%s)", matchers(m)):  &usage.RunningPodTotal,
		fmt.Sprintf("sum(global_workspace_workload_total%s)", matchers(m)):     &usage.WorkloadTotal,
		fmt.Sprintf("sum(global_workspace_namespace_total%s)", matchers(m)):    &usage.NamespaceTotal,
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
	phasesExpr := fmt.Sprintf("sum(global_pod_phase%s) by (phase)", matchers(m))
	if phaseSamples, err := h.instant(ctx, phasesExpr); err != nil {
		lastErr = err
	} else {
		usage.PodPhases = aggregatePodPhases(phaseSamples)
	}
	if lastErr != nil {
		base.Status = response.StatusAdapterFailure
		base.Message = lastErr.Error()
	}
	usage.Base = base
	usage.UpdatedAt = base.UpdatedAt

	response.JSON(w, http.StatusOK, usage)
}

// WorkspaceClusterItem describes resource usage for a single cluster within a workspace.
type WorkspaceClusterItem struct {
	Region           string             `json:"region"`
	Zone             string             `json:"zone"`
	Cluster          string             `json:"cluster"`
	CPUUsedCores     float64            `json:"cpuUsedCores"`
	MemoryUsedBytes  float64            `json:"memoryUsedBytes"`
	StorageUsedBytes float64            `json:"storageUsedBytes"`
	PodTotal         float64            `json:"podTotal"`
	RunningPodTotal  float64            `json:"runningPodTotal"`
	PodPhases        map[string]float64 `json:"podPhases"`
	WorkloadTotal    float64            `json:"workloadTotal"`
	NamespaceTotal   float64            `json:"namespaceTotal"`
	UpdatedAt        int64              `json:"updatedAt"`
}

// WorkspaceClusterUsageResponse is the response for WorkspaceClusterUsage.
type WorkspaceClusterUsageResponse struct {
	response.Base
	Workspace string                 `json:"workspace"`
	Items     []WorkspaceClusterItem `json:"items"`
}

// WorkspaceClusterUsage returns per-cluster resource usage for a workspace.
// This supports the PDF requirement to show workspace resource breakdown by cluster.
func (h *Handlers) WorkspaceClusterUsage(w http.ResponseWriter, r *http.Request) {
	workspace := r.PathValue("workspace")
	if !requireWorkspaceAccess(w, r, workspace) {
		return
	}

	ctx := r.Context()
	region := h.regionFromRequest(r)
	base := response.OKBase()

	m := map[string]string{"workspace": workspace}
	if region != "" {
		m["region"] = region
	}

	// Each metric is grouped by region, zone, cluster so we can build a per-cluster view.
	metricMap := map[string]func(item *WorkspaceClusterItem, v float64){
		"global_workspace_cpu_used_cores":     func(item *WorkspaceClusterItem, v float64) { item.CPUUsedCores = v },
		"global_workspace_memory_used_bytes":  func(item *WorkspaceClusterItem, v float64) { item.MemoryUsedBytes = v },
		"global_workspace_storage_used_bytes": func(item *WorkspaceClusterItem, v float64) { item.StorageUsedBytes = v },
		"global_workspace_pod_total":          func(item *WorkspaceClusterItem, v float64) { item.PodTotal = v },
		"global_workspace_running_pod_total":  func(item *WorkspaceClusterItem, v float64) { item.RunningPodTotal = v },
		"global_workspace_workload_total":     func(item *WorkspaceClusterItem, v float64) { item.WorkloadTotal = v },
		"global_workspace_namespace_total":    func(item *WorkspaceClusterItem, v float64) { item.NamespaceTotal = v },
	}

	items := make(map[string]*WorkspaceClusterItem)
	var lastErr error
	user := userFromRequest(r)

	for metric, setter := range metricMap {
		expr := fmt.Sprintf("sum by (region, zone, cluster) (%s%s)", metric, matchers(m))
		samples, err := h.instant(ctx, expr)
		if err != nil {
			lastErr = err
			continue
		}
		for _, s := range samples {
			regionName := s.Metric["region"]
			cluster := s.Metric["cluster"]
			if cluster == "" {
				cluster = "unknown"
			}
			if regionName == "" {
				regionName = "unknown"
			}
			if user != nil && !user.Admin && !user.CanSeeRegion(regionName) {
				continue
			}

			key := regionName + "/" + cluster
			if items[key] == nil {
				items[key] = &WorkspaceClusterItem{
					Region:    regionName,
					Zone:      s.Metric["zone"],
					Cluster:   cluster,
					PodPhases: make(map[string]float64),
					UpdatedAt: base.UpdatedAt,
				}
			}
			setter(items[key], s.Value)
		}
	}

	// Aggregate pod phases per (region, cluster) within the workspace.
	phaseExpr := fmt.Sprintf("sum by (region, zone, cluster, phase) (global_pod_phase%s)", matchers(m))
	if phaseSamples, err := h.instant(ctx, phaseExpr); err != nil {
		lastErr = err
	} else {
		for _, s := range phaseSamples {
			regionName := s.Metric["region"]
			cluster := s.Metric["cluster"]
			if cluster == "" {
				cluster = "unknown"
			}
			if regionName == "" {
				regionName = "unknown"
			}
			if user != nil && !user.Admin && !user.CanSeeRegion(regionName) {
				continue
			}

			key := regionName + "/" + cluster
			if items[key] == nil {
				items[key] = &WorkspaceClusterItem{
					Region:    regionName,
					Zone:      s.Metric["zone"],
					Cluster:   cluster,
					PodPhases: make(map[string]float64),
					UpdatedAt: base.UpdatedAt,
				}
			}
			if phase := s.Metric["phase"]; phase != "" {
				items[key].PodPhases[phase] += s.Value
			}
		}
	}

	result := make([]WorkspaceClusterItem, 0, len(items))
	for _, item := range items {
		result = append(result, *item)
	}

	if lastErr != nil {
		base.Status = response.StatusAdapterFailure
		base.Message = lastErr.Error()
	}

	response.JSON(w, http.StatusOK, WorkspaceClusterUsageResponse{
		Base:      base,
		Workspace: workspace,
		Items:     result,
	})
}
