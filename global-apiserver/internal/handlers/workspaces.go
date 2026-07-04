package handlers

import (
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/response"
)

// WorkspaceItem is the response item for /workspaces.
type WorkspaceItem struct {
	Fleet               string                `json:"fleet"`
	Workspace           string                `json:"workspace"`
	CPUUsedCores        float64               `json:"cpuUsedCores"`
	CPURequestsCores    float64               `json:"cpuRequestsCores"`
	CPULimitsCores      float64               `json:"cpuLimitsCores"`
	MemoryUsedBytes     float64               `json:"memoryUsedBytes"`
	MemoryRequestsBytes float64               `json:"memoryRequestsBytes"`
	MemoryLimitsBytes   float64               `json:"memoryLimitsBytes"`
	StorageUsedBytes    float64               `json:"storageUsedBytes"`
	PVCRequestedBytes   float64               `json:"pvcRequestedBytes"`
	PVCUsedBytes        float64               `json:"pvcUsedBytes"`
	PodTotal            float64               `json:"podTotal"`
	RunningPodTotal     float64               `json:"runningPodTotal"`
	PodPhases           map[string]float64    `json:"podPhases"`
	WorkloadTotal       float64               `json:"workloadTotal"`
	NamespaceTotal      float64               `json:"namespaceTotal"`
	DeploymentTotal     float64               `json:"deploymentTotal"`
	StatefulSetTotal    float64               `json:"statefulSetTotal"`
	DaemonSetTotal      float64               `json:"daemonSetTotal"`
	JobTotal            float64               `json:"jobTotal"`
	CronJobTotal        float64               `json:"cronJobTotal"`
	ServiceTotal        float64               `json:"serviceTotal"`
	RouteTotal          float64               `json:"routeTotal"`
	Quota               map[string]QuotaValue `json:"quota"`
	UpdatedAt           int64                 `json:"updatedAt"`
}

// ListWorkspacesResponse is the response for /workspaces.
type ListWorkspacesResponse struct {
	response.Base
	Items []WorkspaceItem `json:"items"`
	Total int             `json:"total"`
}

// ListWorkspaces returns workspace summaries grouped by fleet and workspace.
func (h *Handlers) ListWorkspaces(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	base := response.OKBase()
	selector := selectorFromParams(parseParams(r))

	metricMap := map[string]func(item *WorkspaceItem, v float64){
		"global_workspace_cpu_used_cores":        func(item *WorkspaceItem, v float64) { item.CPUUsedCores = v },
		"global_workspace_cpu_requests_cores":    func(item *WorkspaceItem, v float64) { item.CPURequestsCores = v },
		"global_workspace_cpu_limits_cores":      func(item *WorkspaceItem, v float64) { item.CPULimitsCores = v },
		"global_workspace_memory_used_bytes":     func(item *WorkspaceItem, v float64) { item.MemoryUsedBytes = v },
		"global_workspace_memory_requests_bytes": func(item *WorkspaceItem, v float64) { item.MemoryRequestsBytes = v },
		"global_workspace_memory_limits_bytes":   func(item *WorkspaceItem, v float64) { item.MemoryLimitsBytes = v },
		"global_workspace_pvc_requested_bytes":   func(item *WorkspaceItem, v float64) { item.PVCRequestedBytes = v },
		"global_workspace_pvc_used_bytes":        func(item *WorkspaceItem, v float64) { item.PVCUsedBytes = v; item.StorageUsedBytes = v },
		"global_workspace_pod_total":             func(item *WorkspaceItem, v float64) { item.PodTotal = v },
		"global_workspace_running_pod_total":     func(item *WorkspaceItem, v float64) { item.RunningPodTotal = v },
		"global_workspace_workload_total":        func(item *WorkspaceItem, v float64) { item.WorkloadTotal = v },
		"global_workspace_namespace_total":       func(item *WorkspaceItem, v float64) { item.NamespaceTotal = v },
		"global_workspace_deployment_total":      func(item *WorkspaceItem, v float64) { item.DeploymentTotal = v },
		"global_workspace_statefulset_total":     func(item *WorkspaceItem, v float64) { item.StatefulSetTotal = v },
		"global_workspace_daemonset_total":       func(item *WorkspaceItem, v float64) { item.DaemonSetTotal = v },
		"global_workspace_job_total":             func(item *WorkspaceItem, v float64) { item.JobTotal = v },
		"global_workspace_cronjob_total":         func(item *WorkspaceItem, v float64) { item.CronJobTotal = v },
		"global_workspace_service_total":         func(item *WorkspaceItem, v float64) { item.ServiceTotal = v },
		"global_workspace_ingress_total":         func(item *WorkspaceItem, v float64) { item.RouteTotal = v },
	}

	items := make(map[string]*WorkspaceItem)
	var lastErr error

	for metric, setter := range metricMap {
		expr := fmt.Sprintf("sum by (fleet, workspace) (%s%s)", metric, matchersForMetric(metric, selector))
		samples, err := h.instant(ctx, expr)
		if err != nil {
			lastErr = err
			continue
		}
		for _, s := range samples {
			fleet := s.Metric["fleet"]
			workspace := s.Metric["workspace"]
			if fleet == "" {
				fleet = "unknown"
			}
			if workspace == "" {
				workspace = "unknown"
			}
			key := fleet + "/" + workspace
			if items[key] == nil {
				items[key] = &WorkspaceItem{
					Fleet:     fleet,
					Workspace: workspace,
					PodPhases: make(map[string]float64),
					UpdatedAt: base.UpdatedAt,
				}
			}
			setter(items[key], s.Value)
		}
	}

	phaseExpr := fmt.Sprintf("sum by (fleet, workspace, phase) (global_pod_phase%s)", matchersForMetric("global_pod_phase", selector))
	if phaseSamples, err := h.instant(ctx, phaseExpr); err != nil {
		lastErr = err
	} else {
		for _, s := range phaseSamples {
			fleet := s.Metric["fleet"]
			workspace := s.Metric["workspace"]
			phase := s.Metric["phase"]
			if fleet == "" {
				fleet = "unknown"
			}
			if workspace == "" {
				workspace = "unknown"
			}
			key := fleet + "/" + workspace
			if items[key] == nil {
				items[key] = &WorkspaceItem{
					Fleet:     fleet,
					Workspace: workspace,
					PodPhases: make(map[string]float64),
					UpdatedAt: base.UpdatedAt,
				}
			}
			if phase != "" {
				items[key].PodPhases[phase] += s.Value
			}
		}
	}

	quota, err := h.workspaceQuotaByWorkspace(ctx, selector)
	if err != nil {
		lastErr = err
	}
	for key, values := range quota {
		parts := strings.SplitN(key, "/", 2)
		if len(parts) != 2 {
			continue
		}
		fleet := parts[0]
		workspace := parts[1]
		if fleet == "" {
			fleet = "unknown"
		}
		if workspace == "" {
			workspace = "unknown"
		}
		if items[key] == nil {
			items[key] = &WorkspaceItem{
				Fleet:     fleet,
				Workspace: workspace,
				PodPhases: make(map[string]float64),
				UpdatedAt: base.UpdatedAt,
			}
		}
		items[key].Quota = values
	}

	result := make([]WorkspaceItem, 0, len(items))
	for _, item := range items {
		if item.Quota == nil {
			item.Quota = map[string]QuotaValue{}
		}
		result = append(result, *item)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Fleet != result[j].Fleet {
			return result[i].Fleet < result[j].Fleet
		}
		return result[i].Workspace < result[j].Workspace
	})

	if lastErr != nil {
		base.Status = response.StatusAdapterFailure
		base.Message = lastErr.Error()
	}

	response.JSON(w, http.StatusOK, ListWorkspacesResponse{
		Base:  base,
		Items: result,
		Total: len(result),
	})
}
