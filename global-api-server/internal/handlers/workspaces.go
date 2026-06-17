package handlers

import (
	"fmt"
	"net/http"

	"github.com/Gentleelephant/global-support/global-api-server/internal/response"
)

// WorkspaceUsageResponse is the response for WorkspaceUsage.
type WorkspaceUsageResponse struct {
	response.Base
	Workspace        string  `json:"workspace"`
	CPUUsedCores     float64 `json:"cpuUsedCores"`
	MemoryUsedBytes  float64 `json:"memoryUsedBytes"`
	StorageUsedBytes float64 `json:"storageUsedBytes"`
	PodTotal         float64 `json:"podTotal"`
	RunningPodTotal  float64 `json:"runningPodTotal"`
	WorkloadTotal    float64 `json:"workloadTotal"`
	NamespaceTotal   float64 `json:"namespaceTotal"`
	UpdatedAt        int64   `json:"updatedAt"`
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

	usage := WorkspaceUsageResponse{Workspace: workspace}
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
	if lastErr != nil {
		base.Status = response.StatusAdapterFailure
		base.Message = lastErr.Error()
	}
	usage.Base = base
	usage.UpdatedAt = base.UpdatedAt

	response.JSON(w, http.StatusOK, usage)
}
