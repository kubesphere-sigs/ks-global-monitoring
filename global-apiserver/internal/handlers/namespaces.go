package handlers

import (
	"fmt"
	"net/http"
	"sort"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/response"
)

// NamespaceItem summarizes namespace usage grouped by fleet/workspace/namespace.
type NamespaceItem struct {
	Fleet               string             `json:"fleet"`
	Workspace           string             `json:"workspace"`
	Namespace           string             `json:"namespace"`
	Cluster             string             `json:"cluster"`
	CPUUsedCores        float64            `json:"cpuUsedCores"`
	CPURequestsCores    float64            `json:"cpuRequestsCores"`
	CPULimitsCores      float64            `json:"cpuLimitsCores"`
	MemoryUsedBytes     float64            `json:"memoryUsedBytes"`
	MemoryRequestsBytes float64            `json:"memoryRequestsBytes"`
	MemoryLimitsBytes   float64            `json:"memoryLimitsBytes"`
	StorageUsedBytes    float64            `json:"storageUsedBytes"`
	PVCRequestedBytes   float64            `json:"pvcRequestedBytes"`
	PVCUsedBytes        float64            `json:"pvcUsedBytes"`
	PodTotal            float64            `json:"podTotal"`
	RunningPodTotal     float64            `json:"runningPodTotal"`
	PodPhases           map[string]float64 `json:"podPhases"`
	WorkloadTotal       float64            `json:"workloadTotal"`
	UpdatedAt           int64              `json:"updatedAt"`
}

// ListNamespacesResponse is the response for /namespaces.
type ListNamespacesResponse struct {
	response.Base
	Items      []NamespaceItem `json:"items"`
	Total      int             `json:"total"`
	Page       int             `json:"page,omitempty"`
	TotalPages int             `json:"total_page,omitempty"`
}

// ListNamespaces returns namespace summaries grouped by fleet/workspace/namespace.
func (h *Handlers) ListNamespaces(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	base := response.OKBase()
	params := parseParams(r)
	selector := selectorFromParams(params)
	page := parseLimit(r.URL.Query().Get("page"), 1)
	sortMetric := r.URL.Query().Get("sort_metric")
	sortType := r.URL.Query().Get("sort_type")
	if sortType != "asc" {
		sortType = "desc"
	}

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
					PodPhases: make(map[string]float64),
					UpdatedAt: base.UpdatedAt,
				}
			}
		}
	}

	metricMap := map[string]func(item *NamespaceItem, v float64){
		"global_namespace_cpu_used_cores":        func(item *NamespaceItem, v float64) { item.CPUUsedCores = v },
		"global_namespace_cpu_requests_cores":    func(item *NamespaceItem, v float64) { item.CPURequestsCores = v },
		"global_namespace_cpu_limits_cores":      func(item *NamespaceItem, v float64) { item.CPULimitsCores = v },
		"global_namespace_memory_used_bytes":     func(item *NamespaceItem, v float64) { item.MemoryUsedBytes = v },
		"global_namespace_memory_requests_bytes": func(item *NamespaceItem, v float64) { item.MemoryRequestsBytes = v },
		"global_namespace_memory_limits_bytes":   func(item *NamespaceItem, v float64) { item.MemoryLimitsBytes = v },
		"global_namespace_storage_used_bytes":    func(item *NamespaceItem, v float64) { item.StorageUsedBytes = v },
		"global_namespace_pvc_requested_bytes":   func(item *NamespaceItem, v float64) { item.PVCRequestedBytes = v },
		"global_namespace_pvc_used_bytes":        func(item *NamespaceItem, v float64) { item.PVCUsedBytes = v },
		"global_namespace_pod_total":             func(item *NamespaceItem, v float64) { item.PodTotal = v },
		"global_namespace_running_pod_total":     func(item *NamespaceItem, v float64) { item.RunningPodTotal = v },
		"global_namespace_workload_total":        func(item *NamespaceItem, v float64) { item.WorkloadTotal = v },
	}

	for metric, setter := range metricMap {
		expr := fmt.Sprintf("sum by (fleet, cluster, workspace, namespace) (%s%s)", metric, matchers(selector))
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
					Cluster:   fallbackLabel(s.Metric["cluster"]),
					PodPhases: make(map[string]float64),
					UpdatedAt: base.UpdatedAt,
				}
			}
			setter(items[key], s.Value)
		}
	}

	phaseExpr := fmt.Sprintf("sum by (fleet, cluster, workspace, namespace, phase) (global_pod_phase%s)", matchers(selector))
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
					Cluster:   fallbackLabel(s.Metric["cluster"]),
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
	sortNamespaceItems(result, sortMetric, sortType)
	total := len(result)
	if params.limit > 0 {
		start := (page - 1) * params.limit
		if start > len(result) {
			start = len(result)
		}
		end := start + params.limit
		if end > len(result) {
			end = len(result)
		}
		result = result[start:end]
	}

	if lastErr != nil {
		base.Status = response.StatusAdapterFailure
		base.Message = lastErr.Error()
	}

	response.JSON(w, http.StatusOK, ListNamespacesResponse{
		Base:       base,
		Items:      result,
		Total:      total,
		Page:       page,
		TotalPages: pageCount(total, params.limit),
	})
}

func sortNamespaceItems(items []NamespaceItem, sortMetric, sortType string) {
	value := func(item NamespaceItem) float64 {
		switch sortMetric {
		case "namespace_cpu_used_cores":
			return item.CPUUsedCores
		case "namespace_cpu_requests_cores":
			return item.CPURequestsCores
		case "namespace_cpu_limits_cores":
			return item.CPULimitsCores
		case "namespace_cpu_requests_usage_percent":
			return percent(item.CPUUsedCores, item.CPURequestsCores)
		case "namespace_cpu_limits_usage_percent":
			return percent(item.CPUUsedCores, item.CPULimitsCores)
		case "namespace_memory_used_bytes":
			return item.MemoryUsedBytes
		case "namespace_memory_requests_bytes":
			return item.MemoryRequestsBytes
		case "namespace_memory_limits_bytes":
			return item.MemoryLimitsBytes
		case "namespace_memory_requests_usage_percent":
			return percent(item.MemoryUsedBytes, item.MemoryRequestsBytes)
		case "namespace_memory_limits_usage_percent":
			return percent(item.MemoryUsedBytes, item.MemoryLimitsBytes)
		case "namespace_storage_used_bytes":
			return item.StorageUsedBytes
		case "namespace_pvc_requested_bytes":
			return item.PVCRequestedBytes
		case "namespace_pvc_used_bytes":
			return item.PVCUsedBytes
		case "namespace_pvc_requested_usage_percent":
			return percent(item.PVCUsedBytes, item.PVCRequestedBytes)
		case "namespace_pod_total":
			return item.PodTotal
		case "namespace_running_pod_total":
			return item.RunningPodTotal
		case "namespace_workload_total":
			return item.WorkloadTotal
		default:
			return 0
		}
	}

	lessByName := func(i, j int) bool {
		if items[i].Fleet != items[j].Fleet {
			return items[i].Fleet < items[j].Fleet
		}
		if items[i].Workspace != items[j].Workspace {
			return items[i].Workspace < items[j].Workspace
		}
		if items[i].Cluster != items[j].Cluster {
			return items[i].Cluster < items[j].Cluster
		}
		return items[i].Namespace < items[j].Namespace
	}

	sort.SliceStable(items, func(i, j int) bool {
		if sortMetric == "" {
			return lessByName(i, j)
		}
		iv := value(items[i])
		jv := value(items[j])
		if iv == jv {
			return lessByName(i, j)
		}
		if sortType == "asc" {
			return iv < jv
		}
		return iv > jv
	})
}

func namespaceKey(labels map[string]string) string {
	fleet := labels["fleet"]
	workspace := labels["workspace"]
	cluster := labels["cluster"]
	namespace := labels["namespace"]
	if fleet == "" || workspace == "" || cluster == "" || namespace == "" {
		return ""
	}
	return fleet + "/" + workspace + "/" + cluster + "/" + namespace
}

func fallbackLabel(v string) string {
	if v == "" {
		return "unknown"
	}
	return v
}
