package handlers

import (
	"fmt"
	"net/http"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/response"
)

// FleetOverviewResponse is the response for FleetOverview.
type FleetOverviewResponse struct {
	response.Base
	CPUUsageCores        float64            `json:"cpuUsageCores"`
	CPUCapacityCores     float64            `json:"cpuCapacityCores"`
	MemoryUsageBytes     float64            `json:"memoryUsageBytes"`
	MemoryCapacityBytes  float64            `json:"memoryCapacityBytes"`
	StorageUsageBytes    float64            `json:"storageUsageBytes"`
	StorageCapacityBytes float64            `json:"storageCapacityBytes"`
	NodeTotal            float64            `json:"nodeTotal"`
	NodeReadyTotal       float64            `json:"nodeReadyTotal"`
	ClusterTotal         float64            `json:"clusterTotal"`
	NamespaceTotal       float64            `json:"namespaceTotal"`
	PodTotal             float64            `json:"podTotal"`
	RunningPodTotal      float64            `json:"runningPodTotal"`
	DeploymentTotal      float64            `json:"deploymentTotal"`
	StatefulSetTotal     float64            `json:"statefulSetTotal"`
	DaemonSetTotal       float64            `json:"daemonSetTotal"`
	JobTotal             float64            `json:"jobTotal"`
	CronJobTotal         float64            `json:"cronJobTotal"`
	PVCTotal             float64            `json:"pvcTotal"`
	ServiceTotal         float64            `json:"serviceTotal"`
	RouteTotal           float64            `json:"routeTotal"`
	PodPhases            map[string]float64 `json:"podPhases"`
	UpdatedAt            int64              `json:"updatedAt"`
}

func (h *Handlers) GlobalOverview(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	base := response.OKBase()
	params := parseParams(r)
	selector := selectorFromParams(params)

	overview := FleetOverviewResponse{PodPhases: make(map[string]float64)}
	queries := map[string]*float64{
		fmt.Sprintf("sum(global_fleet_cpu_usage_cores%s)", matchers(selector)):        &overview.CPUUsageCores,
		fmt.Sprintf("sum(global_fleet_cpu_capacity_cores%s)", matchers(selector)):     &overview.CPUCapacityCores,
		fmt.Sprintf("sum(global_fleet_memory_usage_bytes%s)", matchers(selector)):     &overview.MemoryUsageBytes,
		fmt.Sprintf("sum(global_fleet_memory_capacity_bytes%s)", matchers(selector)):  &overview.MemoryCapacityBytes,
		fmt.Sprintf("sum(global_fleet_storage_usage_bytes%s)", matchers(selector)):    &overview.StorageUsageBytes,
		fmt.Sprintf("sum(global_fleet_storage_capacity_bytes%s)", matchers(selector)): &overview.StorageCapacityBytes,
		fmt.Sprintf("sum(global_fleet_node_total%s)", matchers(selector)):             &overview.NodeTotal,
		fmt.Sprintf("sum(global_fleet_node_ready_total%s)", matchers(selector)):       &overview.NodeReadyTotal,
		fmt.Sprintf("sum(global_fleet_cluster_total%s)", matchers(selector)):          &overview.ClusterTotal,
		fmt.Sprintf("count(global_namespace_info%s)", matchers(selector)):             &overview.NamespaceTotal,
		fmt.Sprintf("sum(global_cluster_pod_total%s)", matchers(selector)):            &overview.PodTotal,
		fmt.Sprintf("sum(global_cluster_running_pod_total%s)", matchers(selector)):    &overview.RunningPodTotal,
		fmt.Sprintf("count(global_deployment_info%s)", matchers(selector)):            &overview.DeploymentTotal,
		fmt.Sprintf("count(global_statefulset_info%s)", matchers(selector)):           &overview.StatefulSetTotal,
		fmt.Sprintf("count(global_daemonset_info%s)", matchers(selector)):             &overview.DaemonSetTotal,
		fmt.Sprintf("count(global_job_info%s)", matchers(selector)):                   &overview.JobTotal,
		fmt.Sprintf("count(global_cronjob_info%s)", matchers(selector)):               &overview.CronJobTotal,
		fmt.Sprintf("count(global_pvc_info%s)", matchers(selector)):                   &overview.PVCTotal,
		fmt.Sprintf("count(global_service_info%s)", matchers(selector)):               &overview.ServiceTotal,
		fmt.Sprintf("count(global_ingress_info%s)", matchers(selector)):               &overview.RouteTotal,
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
	if phaseSamples, err := h.instant(ctx, fmt.Sprintf("sum(global_pod_phase%s) by (phase)", matchers(selector))); err != nil {
		lastErr = err
	} else {
		overview.PodPhases = aggregatePodPhases(phaseSamples)
	}
	if lastErr != nil {
		base.Status = response.StatusAdapterFailure
		base.Message = lastErr.Error()
	}
	overview.Base = base
	overview.UpdatedAt = base.UpdatedAt

	response.JSON(w, http.StatusOK, overview)
}
