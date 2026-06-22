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

// FleetOverview returns summary metrics for a Fleet.
func (h *Handlers) FleetOverview(w http.ResponseWriter, r *http.Request) {
	fleet := h.fleetFromRequest(r)
	if !requireFleetAccess(w, r, fleet) {
		return
	}
	ctx := r.Context()
	base := response.OKBase()

	overview := FleetOverviewResponse{PodPhases: make(map[string]float64)}
	m := map[string]string{"fleet": fleet}
	queries := map[string]*float64{
		fmt.Sprintf("sum(global_fleet_cpu_usage_cores%s)", matchers(m)):        &overview.CPUUsageCores,
		fmt.Sprintf("sum(global_fleet_cpu_capacity_cores%s)", matchers(m)):     &overview.CPUCapacityCores,
		fmt.Sprintf("sum(global_fleet_memory_usage_bytes%s)", matchers(m)):     &overview.MemoryUsageBytes,
		fmt.Sprintf("sum(global_fleet_memory_capacity_bytes%s)", matchers(m)):  &overview.MemoryCapacityBytes,
		fmt.Sprintf("sum(global_fleet_storage_usage_bytes%s)", matchers(m)):    &overview.StorageUsageBytes,
		fmt.Sprintf("sum(global_fleet_storage_capacity_bytes%s)", matchers(m)): &overview.StorageCapacityBytes,
		fmt.Sprintf("sum(global_fleet_node_total%s)", matchers(m)):             &overview.NodeTotal,
		fmt.Sprintf("sum(global_fleet_node_ready_total%s)", matchers(m)):       &overview.NodeReadyTotal,
		fmt.Sprintf("sum(global_fleet_cluster_total%s)", matchers(m)):          &overview.ClusterTotal,
		fmt.Sprintf("count(global_namespace_info%s)", matchers(m)):             &overview.NamespaceTotal,
		fmt.Sprintf("sum(global_cluster_pod_total%s)", matchers(m)):            &overview.PodTotal,
		fmt.Sprintf("sum(global_cluster_running_pod_total%s)", matchers(m)):    &overview.RunningPodTotal,
		fmt.Sprintf("count(global_deployment_info%s)", matchers(m)):            &overview.DeploymentTotal,
		fmt.Sprintf("count(global_statefulset_info%s)", matchers(m)):           &overview.StatefulSetTotal,
		fmt.Sprintf("count(global_daemonset_info%s)", matchers(m)):             &overview.DaemonSetTotal,
		fmt.Sprintf("count(global_job_info%s)", matchers(m)):                   &overview.JobTotal,
		fmt.Sprintf("count(global_cronjob_info%s)", matchers(m)):               &overview.CronJobTotal,
		fmt.Sprintf("count(global_pvc_info%s)", matchers(m)):                   &overview.PVCTotal,
		fmt.Sprintf("count(global_service_info%s)", matchers(m)):               &overview.ServiceTotal,
		fmt.Sprintf("count(global_ingress_info%s)", matchers(m)):               &overview.RouteTotal,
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

// GlobalOverview returns summary metrics aggregated across all Fleets.
func (h *Handlers) GlobalOverview(w http.ResponseWriter, r *http.Request) {
	if !requireAnyFleet(w, r) {
		return
	}
	ctx := r.Context()
	base := response.OKBase()

	overview := FleetOverviewResponse{PodPhases: make(map[string]float64)}
	queries := map[string]*float64{
		"sum(global_fleet_cpu_usage_cores)":        &overview.CPUUsageCores,
		"sum(global_fleet_cpu_capacity_cores)":     &overview.CPUCapacityCores,
		"sum(global_fleet_memory_usage_bytes)":     &overview.MemoryUsageBytes,
		"sum(global_fleet_memory_capacity_bytes)":  &overview.MemoryCapacityBytes,
		"sum(global_fleet_storage_usage_bytes)":    &overview.StorageUsageBytes,
		"sum(global_fleet_storage_capacity_bytes)": &overview.StorageCapacityBytes,
		"sum(global_fleet_node_total)":             &overview.NodeTotal,
		"sum(global_fleet_node_ready_total)":       &overview.NodeReadyTotal,
		"sum(global_fleet_cluster_total)":          &overview.ClusterTotal,
		"count(global_namespace_info)":             &overview.NamespaceTotal,
		"sum(global_cluster_pod_total)":            &overview.PodTotal,
		"sum(global_cluster_running_pod_total)":    &overview.RunningPodTotal,
		"count(global_deployment_info)":            &overview.DeploymentTotal,
		"count(global_statefulset_info)":           &overview.StatefulSetTotal,
		"count(global_daemonset_info)":             &overview.DaemonSetTotal,
		"count(global_job_info)":                   &overview.JobTotal,
		"count(global_cronjob_info)":               &overview.CronJobTotal,
		"count(global_pvc_info)":                   &overview.PVCTotal,
		"count(global_service_info)":               &overview.ServiceTotal,
		"count(global_ingress_info)":               &overview.RouteTotal,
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
	if phaseSamples, err := h.instant(ctx, "sum(global_pod_phase) by (phase)"); err != nil {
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
