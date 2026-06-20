package handlers

import (
	"fmt"
	"net/http"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/response"
)

// NamespaceUsageResponse is the response for NamespaceUsage.
type NamespaceUsageResponse struct {
	response.Base
	Namespace        string             `json:"namespace"`
	Workspace        string             `json:"workspace"`
	Region           string             `json:"region"`
	CPUUsedCores     float64            `json:"cpuUsedCores"`
	MemoryUsedBytes  float64            `json:"memoryUsedBytes"`
	StorageUsedBytes float64            `json:"storageUsedBytes"`
	PodTotal         float64            `json:"podTotal"`
	RunningPodTotal  float64            `json:"runningPodTotal"`
	PodPhases        map[string]float64 `json:"podPhases"`
	WorkloadTotal    float64            `json:"workloadTotal"`
	UpdatedAt        int64              `json:"updatedAt"`
}

// NamespaceUsage returns aggregated resource usage for a namespace.
func (h *Handlers) NamespaceUsage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	namespace := r.PathValue("namespace")
	workspace := r.URL.Query().Get("workspace")
	region := h.regionFromRequest(r)

	if workspace == "" {
		errorResponse(w, http.StatusBadRequest, response.StatusHealthy, "workspace query parameter is required")
		return
	}
	if region == "" {
		errorResponse(w, http.StatusBadRequest, response.StatusHealthy, "region query parameter is required")
		return
	}
	if !requireRegionAccess(w, r, region) || !requireNamespaceAccess(w, r, workspace, namespace) {
		return
	}

	base := response.OKBase()
	usage := NamespaceUsageResponse{
		Namespace: namespace,
		Workspace: workspace,
		Region:    region,
		PodPhases: make(map[string]float64),
	}

	m := map[string]string{"workspace": workspace, "namespace": namespace}
	if region != "" {
		m["region"] = region
	}
	queries := map[string]*float64{
		fmt.Sprintf("sum(global_namespace_cpu_used_cores%s)", matchers(m)):     &usage.CPUUsedCores,
		fmt.Sprintf("sum(global_namespace_memory_used_bytes%s)", matchers(m)):  &usage.MemoryUsedBytes,
		fmt.Sprintf("sum(global_namespace_storage_used_bytes%s)", matchers(m)): &usage.StorageUsedBytes,
		fmt.Sprintf("sum(global_namespace_pod_total%s)", matchers(m)):          &usage.PodTotal,
		fmt.Sprintf("sum(global_namespace_running_pod_total%s)", matchers(m)):  &usage.RunningPodTotal,
		fmt.Sprintf("sum(global_namespace_workload_total%s)", matchers(m)):     &usage.WorkloadTotal,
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
