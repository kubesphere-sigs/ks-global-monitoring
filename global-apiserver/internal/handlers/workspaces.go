package handlers

import (
	"fmt"
	"net/http"
	"sort"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/response"
)

// WorkspaceItem is the response item for /workspaces.
type WorkspaceItem struct {
	Fleet            string             `json:"fleet"`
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
		"global_workspace_cpu_used_cores":     func(item *WorkspaceItem, v float64) { item.CPUUsedCores = v },
		"global_workspace_memory_used_bytes":  func(item *WorkspaceItem, v float64) { item.MemoryUsedBytes = v },
		"global_workspace_storage_used_bytes": func(item *WorkspaceItem, v float64) { item.StorageUsedBytes = v },
		"global_workspace_pod_total":          func(item *WorkspaceItem, v float64) { item.PodTotal = v },
		"global_workspace_running_pod_total":  func(item *WorkspaceItem, v float64) { item.RunningPodTotal = v },
		"global_workspace_workload_total":     func(item *WorkspaceItem, v float64) { item.WorkloadTotal = v },
		"global_workspace_namespace_total":    func(item *WorkspaceItem, v float64) { item.NamespaceTotal = v },
	}

	items := make(map[string]*WorkspaceItem)
	var lastErr error

	for metric, setter := range metricMap {
		expr := fmt.Sprintf("sum by (fleet, workspace) (%s%s)", metric, matchers(selector))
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

	phaseExpr := fmt.Sprintf("sum by (fleet, workspace, phase) (global_pod_phase%s)", matchers(selector))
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

	result := make([]WorkspaceItem, 0, len(items))
	for _, item := range items {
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
