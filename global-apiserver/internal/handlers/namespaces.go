package handlers

import (
	"fmt"
	"net/http"
	"sort"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/response"
)

// NamespaceItem summarizes namespace usage grouped by fleet/workspace/namespace.
type NamespaceItem struct {
	Fleet            string             `json:"fleet"`
	Workspace        string             `json:"workspace"`
	Namespace        string             `json:"namespace"`
	Cluster          string             `json:"cluster"`
	Zone             string             `json:"zone"`
	CPUUsedCores     float64            `json:"cpuUsedCores"`
	MemoryUsedBytes  float64            `json:"memoryUsedBytes"`
	StorageUsedBytes float64            `json:"storageUsedBytes"`
	PodTotal         float64            `json:"podTotal"`
	RunningPodTotal  float64            `json:"runningPodTotal"`
	PodPhases        map[string]float64 `json:"podPhases"`
	WorkloadTotal    float64            `json:"workloadTotal"`
	UpdatedAt        int64              `json:"updatedAt"`
}

// ListNamespacesResponse is the response for /namespaces.
type ListNamespacesResponse struct {
	response.Base
	Items []NamespaceItem `json:"items"`
	Total int             `json:"total"`
}

// ListNamespaces returns namespace summaries grouped by fleet/workspace/namespace.
func (h *Handlers) ListNamespaces(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	base := response.OKBase()
	params := parseParams(r)
	selector := selectorFromParams(params)

	items := make(map[string]*NamespaceItem)
	var lastErr error

	infoExpr := fmt.Sprintf("global_namespace_info%s", matchers(selector))
	if samples, err := h.instant(ctx, infoExpr); err != nil {
		lastErr = err
	} else {
		for _, s := range samples {
			key := namespaceKey(s.Metric)
			if key == "" {
				continue
			}
			if items[key] == nil {
				items[key] = &NamespaceItem{
					Fleet:     fallbackLabel(s.Metric["fleet"]),
					Workspace: fallbackLabel(s.Metric["workspace"]),
					Namespace: fallbackLabel(s.Metric["namespace"]),
					Cluster:   fallbackLabel(s.Metric["cluster"]),
					Zone:      fallbackLabel(s.Metric["zone"]),
					PodPhases: make(map[string]float64),
					UpdatedAt: base.UpdatedAt,
				}
			}
		}
	}

	metricMap := map[string]func(item *NamespaceItem, v float64){
		"global_namespace_cpu_used_cores":     func(item *NamespaceItem, v float64) { item.CPUUsedCores = v },
		"global_namespace_memory_used_bytes":  func(item *NamespaceItem, v float64) { item.MemoryUsedBytes = v },
		"global_namespace_storage_used_bytes": func(item *NamespaceItem, v float64) { item.StorageUsedBytes = v },
		"global_namespace_pod_total":          func(item *NamespaceItem, v float64) { item.PodTotal = v },
		"global_namespace_running_pod_total":  func(item *NamespaceItem, v float64) { item.RunningPodTotal = v },
		"global_namespace_workload_total":     func(item *NamespaceItem, v float64) { item.WorkloadTotal = v },
	}

	for metric, setter := range metricMap {
		expr := fmt.Sprintf("sum by (fleet, workspace, namespace) (%s%s)", metric, matchers(selector))
		samples, err := h.instant(ctx, expr)
		if err != nil {
			lastErr = err
			continue
		}
		for _, s := range samples {
			key := namespaceKey(s.Metric)
			if key == "" {
				continue
			}
			if items[key] == nil {
				items[key] = &NamespaceItem{
					Fleet:     fallbackLabel(s.Metric["fleet"]),
					Workspace: fallbackLabel(s.Metric["workspace"]),
					Namespace: fallbackLabel(s.Metric["namespace"]),
					PodPhases: make(map[string]float64),
					UpdatedAt: base.UpdatedAt,
				}
			}
			setter(items[key], s.Value)
		}
	}

	phaseExpr := fmt.Sprintf("sum by (fleet, workspace, namespace, phase) (global_pod_phase%s)", matchers(selector))
	if phaseSamples, err := h.instant(ctx, phaseExpr); err != nil {
		lastErr = err
	} else {
		for _, s := range phaseSamples {
			key := namespaceKey(s.Metric)
			if key == "" {
				continue
			}
			if items[key] == nil {
				items[key] = &NamespaceItem{
					Fleet:     fallbackLabel(s.Metric["fleet"]),
					Workspace: fallbackLabel(s.Metric["workspace"]),
					Namespace: fallbackLabel(s.Metric["namespace"]),
					PodPhases: make(map[string]float64),
					UpdatedAt: base.UpdatedAt,
				}
			}
			if phase := s.Metric["phase"]; phase != "" {
				items[key].PodPhases[phase] += s.Value
			}
		}
	}

	result := make([]NamespaceItem, 0, len(items))
	for _, item := range items {
		result = append(result, *item)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Fleet != result[j].Fleet {
			return result[i].Fleet < result[j].Fleet
		}
		if result[i].Workspace != result[j].Workspace {
			return result[i].Workspace < result[j].Workspace
		}
		return result[i].Namespace < result[j].Namespace
	})
	if params.limit > 0 && len(result) > params.limit {
		result = result[:params.limit]
	}

	if lastErr != nil {
		base.Status = response.StatusAdapterFailure
		base.Message = lastErr.Error()
	}

	response.JSON(w, http.StatusOK, ListNamespacesResponse{
		Base:  base,
		Items: result,
		Total: len(items),
	})
}

func namespaceKey(labels map[string]string) string {
	fleet := labels["fleet"]
	workspace := labels["workspace"]
	namespace := labels["namespace"]
	if fleet == "" || workspace == "" || namespace == "" {
		return ""
	}
	return fleet + "/" + workspace + "/" + namespace
}

func fallbackLabel(v string) string {
	if v == "" {
		return "unknown"
	}
	return v
}
