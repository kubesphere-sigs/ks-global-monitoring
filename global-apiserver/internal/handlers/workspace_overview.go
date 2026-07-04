package handlers

import (
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/prometheus"
	"github.com/Gentleelephant/global-support/global-apiserver/internal/response"
)

// WorkspaceTopology summarizes where a workspace has namespaces.
type WorkspaceTopology struct {
	FleetTotal     int                        `json:"fleetTotal"`
	ClusterTotal   int                        `json:"clusterTotal"`
	NamespaceTotal float64                    `json:"namespaceTotal"`
	Clusters       []WorkspaceTopologyCluster `json:"clusters"`
}

// WorkspaceTopologyCluster identifies a workspace's footprint in one cluster.
type WorkspaceTopologyCluster struct {
	Fleet          string  `json:"fleet"`
	Cluster        string  `json:"cluster"`
	NamespaceTotal float64 `json:"namespaceTotal"`
}

// WorkspaceResourceStats is the object-count block for a workspace overview page.
type WorkspaceResourceStats struct {
	ClusterTotal     int     `json:"clusterTotal"`
	NamespaceTotal   float64 `json:"namespaceTotal"`
	DeploymentTotal  float64 `json:"deploymentTotal"`
	StatefulSetTotal float64 `json:"statefulSetTotal"`
	DaemonSetTotal   float64 `json:"daemonSetTotal"`
	JobTotal         float64 `json:"jobTotal"`
	CronJobTotal     float64 `json:"cronJobTotal"`
	ServiceTotal     float64 `json:"serviceTotal"`
	RouteTotal       float64 `json:"routeTotal"`
	PVCTotal         float64 `json:"pvcTotal"`
	PodTotal         float64 `json:"podTotal"`
	WorkloadTotal    float64 `json:"workloadTotal"`
}

// WorkspaceResourceUsage is the resource-usage block for a workspace overview page.
type WorkspaceResourceUsage struct {
	CPU     WorkspaceCPUUsage     `json:"cpu"`
	Memory  WorkspaceMemoryUsage  `json:"memory"`
	Storage WorkspaceStorageUsage `json:"storage"`
}

// WorkspaceCPUUsage summarizes workspace CPU usage.
type WorkspaceCPUUsage struct {
	UsedCores     float64 `json:"usedCores"`
	RequestsCores float64 `json:"requestsCores"`
	LimitsCores   float64 `json:"limitsCores"`
}

// WorkspaceMemoryUsage summarizes workspace memory usage.
type WorkspaceMemoryUsage struct {
	UsedBytes     float64 `json:"usedBytes"`
	RequestsBytes float64 `json:"requestsBytes"`
	LimitsBytes   float64 `json:"limitsBytes"`
}

// WorkspaceStorageUsage summarizes workspace PVC storage usage.
type WorkspaceStorageUsage struct {
	UsedBytes      float64 `json:"usedBytes"`
	RequestedBytes float64 `json:"requestedBytes"`
}

// WorkspacePodStatus summarizes pod phase distribution.
type WorkspacePodStatus struct {
	Total  float64            `json:"total"`
	Phases map[string]float64 `json:"phases"`
}

// WorkspaceClusterOverview is one fleet/cluster contribution to a workspace overview.
type WorkspaceClusterOverview struct {
	Fleet           string             `json:"fleet"`
	Cluster         string             `json:"cluster"`
	NamespaceTotal  float64            `json:"namespaceTotal"`
	CPUUsedCores    float64            `json:"cpuUsedCores"`
	MemoryUsedBytes float64            `json:"memoryUsedBytes"`
	PVCUsedBytes    float64            `json:"pvcUsedBytes"`
	PodTotal        float64            `json:"podTotal"`
	PodQOS          map[string]float64 `json:"podQOS"`
}

// WorkspaceOverviewResponse is the one-call response for a workspace overview page.
type WorkspaceOverviewResponse struct {
	response.Base
	Workspace     string                     `json:"workspace"`
	Topology      WorkspaceTopology          `json:"topology"`
	ResourceStats WorkspaceResourceStats     `json:"resourceStats"`
	ResourceUsage WorkspaceResourceUsage     `json:"resourceUsage"`
	PodStatus     WorkspacePodStatus         `json:"podStatus"`
	PodQOS        map[string]float64         `json:"podQOS"`
	Clusters      []WorkspaceClusterOverview `json:"clusters"`
	Quota         map[string]QuotaValue      `json:"quota"`
}

// WorkspaceOverview returns all data needed by the workspace overview page.
func (h *Handlers) WorkspaceOverview(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	base := response.OKBase()
	params := parseParams(r)
	workspace := strings.TrimSpace(r.URL.Query().Get("workspace"))
	if workspace == "" {
		if len(params.workspaces) == 1 {
			workspace = params.workspaces[0]
		} else {
			errorResponse(w, http.StatusBadRequest, response.StatusAdapterFailure, "workspace query parameter is required")
			return
		}
	}
	selector := selectorFromParams(params)
	selector["workspace"] = []string{workspace}
	m := matchersForMetric("global_namespace_info", selector)

	resp := WorkspaceOverviewResponse{
		Base:      base,
		Workspace: workspace,
		PodStatus: WorkspacePodStatus{
			Phases: make(map[string]float64),
		},
		PodQOS: make(map[string]float64),
		Quota:  make(map[string]QuotaValue),
	}

	clusters := make(map[string]*WorkspaceClusterOverview)
	var lastErr error

	topologyExpr := fmt.Sprintf("count by (fleet, cluster) (global_namespace_info%s)", m)
	if samples, err := h.instant(ctx, topologyExpr); err != nil {
		lastErr = err
	} else {
		resp.Topology = workspaceTopology(samples)
		resp.ResourceStats.ClusterTotal = resp.Topology.ClusterTotal
		resp.ResourceStats.NamespaceTotal = resp.Topology.NamespaceTotal
		for _, c := range resp.Topology.Clusters {
			item := ensureWorkspaceCluster(clusters, c.Fleet, c.Cluster)
			item.NamespaceTotal = c.NamespaceTotal
		}
	}

	scalars := map[string]*float64{
		"global_workspace_deployment_total":      &resp.ResourceStats.DeploymentTotal,
		"global_workspace_statefulset_total":     &resp.ResourceStats.StatefulSetTotal,
		"global_workspace_daemonset_total":       &resp.ResourceStats.DaemonSetTotal,
		"global_workspace_job_total":             &resp.ResourceStats.JobTotal,
		"global_workspace_cronjob_total":         &resp.ResourceStats.CronJobTotal,
		"global_workspace_service_total":         &resp.ResourceStats.ServiceTotal,
		"global_workspace_ingress_total":         &resp.ResourceStats.RouteTotal,
		"global_workspace_pvc_total":             &resp.ResourceStats.PVCTotal,
		"global_workspace_pod_total":             &resp.ResourceStats.PodTotal,
		"global_workspace_workload_total":        &resp.ResourceStats.WorkloadTotal,
		"global_workspace_cpu_used_cores":        &resp.ResourceUsage.CPU.UsedCores,
		"global_workspace_cpu_requests_cores":    &resp.ResourceUsage.CPU.RequestsCores,
		"global_workspace_cpu_limits_cores":      &resp.ResourceUsage.CPU.LimitsCores,
		"global_workspace_memory_used_bytes":     &resp.ResourceUsage.Memory.UsedBytes,
		"global_workspace_memory_requests_bytes": &resp.ResourceUsage.Memory.RequestsBytes,
		"global_workspace_memory_limits_bytes":   &resp.ResourceUsage.Memory.LimitsBytes,
		"global_workspace_pvc_used_bytes":        &resp.ResourceUsage.Storage.UsedBytes,
		"global_workspace_pvc_requested_bytes":   &resp.ResourceUsage.Storage.RequestedBytes,
	}
	for metric, target := range scalars {
		expr := fmt.Sprintf("sum(%s%s)", metric, matchersForMetric(metric, selector))
		samples, err := h.instant(ctx, expr)
		if err != nil {
			lastErr = err
			continue
		}
		*target = sumSamples(samples)
	}
	resp.PodStatus.Total = resp.ResourceStats.PodTotal

	if samples, err := h.instant(ctx, fmt.Sprintf("sum by (phase) (global_pod_phase%s)", matchersForMetric("global_pod_phase", selector))); err != nil {
		lastErr = err
	} else {
		resp.PodStatus.Phases = aggregatePodPhases(samples)
	}

	if samples, err := h.instant(ctx, fmt.Sprintf("sum by (qos_class) (global_pod_qos_class%s)", matchersForMetric("global_pod_qos_class", selector))); err != nil {
		lastErr = err
	} else {
		resp.PodQOS = aggregateLabel(samples, "qos_class")
	}

	clusterMetrics := map[string]func(item *WorkspaceClusterOverview, v float64){
		"global_workspace_cpu_used_cores":    func(item *WorkspaceClusterOverview, v float64) { item.CPUUsedCores = v },
		"global_workspace_memory_used_bytes": func(item *WorkspaceClusterOverview, v float64) { item.MemoryUsedBytes = v },
		"global_workspace_pvc_used_bytes":    func(item *WorkspaceClusterOverview, v float64) { item.PVCUsedBytes = v },
		"global_workspace_pod_total":         func(item *WorkspaceClusterOverview, v float64) { item.PodTotal = v },
	}
	for metric, setter := range clusterMetrics {
		expr := fmt.Sprintf("sum by (fleet, cluster) (%s%s)", metric, matchersForMetric(metric, selector))
		samples, err := h.instant(ctx, expr)
		if err != nil {
			lastErr = err
			continue
		}
		for _, s := range samples {
			item := ensureWorkspaceCluster(clusters, fallbackLabel(s.Metric["fleet"]), fallbackLabel(s.Metric["cluster"]))
			setter(item, s.Value)
		}
	}

	if samples, err := h.instant(ctx, fmt.Sprintf("sum by (fleet, cluster, qos_class) (global_pod_qos_class%s)", matchersForMetric("global_pod_qos_class", selector))); err != nil {
		lastErr = err
	} else {
		for _, s := range samples {
			qos := s.Metric["qos_class"]
			if qos == "" {
				continue
			}
			item := ensureWorkspaceCluster(clusters, fallbackLabel(s.Metric["fleet"]), fallbackLabel(s.Metric["cluster"]))
			item.PodQOS[qos] += s.Value
		}
	}

	if quota, err := h.workspaceQuotaTotal(ctx, selector); err != nil {
		resp.Quota = quota
		lastErr = err
	} else {
		resp.Quota = quota
	}

	resp.Clusters = sortedWorkspaceClusters(clusters)
	if lastErr != nil {
		resp.Base.Status = response.StatusAdapterFailure
		resp.Base.Message = lastErr.Error()
	}

	response.JSON(w, http.StatusOK, resp)
}

func workspaceTopology(samples []prometheus.Sample) WorkspaceTopology {
	fleets := make(map[string]struct{})
	clusters := make([]WorkspaceTopologyCluster, 0, len(samples))
	var namespaceTotal float64
	for _, s := range samples {
		fleet := fallbackLabel(s.Metric["fleet"])
		cluster := fallbackLabel(s.Metric["cluster"])
		fleets[fleet] = struct{}{}
		namespaceTotal += s.Value
		clusters = append(clusters, WorkspaceTopologyCluster{
			Fleet:          fleet,
			Cluster:        cluster,
			NamespaceTotal: s.Value,
		})
	}
	sort.Slice(clusters, func(i, j int) bool {
		if clusters[i].Fleet != clusters[j].Fleet {
			return clusters[i].Fleet < clusters[j].Fleet
		}
		return clusters[i].Cluster < clusters[j].Cluster
	})
	return WorkspaceTopology{
		FleetTotal:     len(fleets),
		ClusterTotal:   len(clusters),
		NamespaceTotal: namespaceTotal,
		Clusters:       clusters,
	}
}

func aggregateLabel(samples []prometheus.Sample, label string) map[string]float64 {
	out := make(map[string]float64)
	for _, s := range samples {
		value := s.Metric[label]
		if value == "" {
			continue
		}
		out[value] += s.Value
	}
	return out
}

func ensureWorkspaceCluster(items map[string]*WorkspaceClusterOverview, fleet, cluster string) *WorkspaceClusterOverview {
	key := fleet + "/" + cluster
	if items[key] == nil {
		items[key] = &WorkspaceClusterOverview{
			Fleet:   fleet,
			Cluster: cluster,
			PodQOS:  make(map[string]float64),
		}
	}
	return items[key]
}

func sortedWorkspaceClusters(items map[string]*WorkspaceClusterOverview) []WorkspaceClusterOverview {
	out := make([]WorkspaceClusterOverview, 0, len(items))
	for _, item := range items {
		out = append(out, *item)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Fleet != out[j].Fleet {
			return out[i].Fleet < out[j].Fleet
		}
		return out[i].Cluster < out[j].Cluster
	})
	return out
}
