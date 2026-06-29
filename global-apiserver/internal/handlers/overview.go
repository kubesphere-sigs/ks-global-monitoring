package handlers

import (
	"context"
	"fmt"
	"net/http"
	"sort"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/response"
)

// TimeseriesPoint is a single timestamp/value pair in a time-series response.
type TimeseriesPoint struct {
	Timestamp int64   `json:"timestamp"`
	Value     float64 `json:"value"`
}

// Timeseries is a single time-series with optional labels and data points.
type Timeseries struct {
	Metric map[string]string `json:"metric"`
	Points []TimeseriesPoint `json:"points"`
}

// OverviewTimeseriesResponse is the response for OverviewTimeseries.
type OverviewTimeseriesResponse struct {
	response.Base
	Metric string     `json:"metric"`
	Unit   string     `json:"unit"`
	Series Timeseries `json:"series"`
}

// FleetStats holds resource statistics for a single fleet.
type FleetStats struct {
	Name                 string  `json:"name"`
	CPUUsageCores        float64 `json:"cpuUsageCores"`
	CPUCapacityCores     float64 `json:"cpuCapacityCores"`
	MemoryUsageBytes     float64 `json:"memoryUsageBytes"`
	MemoryCapacityBytes  float64 `json:"memoryCapacityBytes"`
	StorageUsageBytes    float64 `json:"storageUsageBytes"`
	StorageCapacityBytes float64 `json:"storageCapacityBytes"`
	NodeTotal            float64 `json:"nodeTotal"`
	NodeReadyTotal       float64 `json:"nodeReadyTotal"`
	ClusterTotal         float64 `json:"clusterTotal"`
	NamespaceTotal       float64 `json:"namespaceTotal"`
	PodTotal             float64 `json:"podTotal"`
	RunningPodTotal      float64 `json:"runningPodTotal"`
}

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
	Fleets               []FleetStats       `json:"fleets"`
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

	// Per-fleet resource statistics.
	overview.Fleets = h.fleetStats(ctx, selector, &lastErr)

	if lastErr != nil {
		base.Status = response.StatusAdapterFailure
		base.Message = lastErr.Error()
	}
	overview.Base = base
	overview.UpdatedAt = base.UpdatedAt

	response.JSON(w, http.StatusOK, overview)
}

// fleetStats queries per-fleet resource metrics and returns a sorted slice of
// FleetStats. Errors are recorded through lastErr.
func (h *Handlers) fleetStats(ctx context.Context, selector map[string][]string, lastErr *error) []FleetStats {
	items := make(map[string]*FleetStats)
	ensureFleet := func(name string) *FleetStats {
		if name == "" {
			name = "unknown"
		}
		if items[name] == nil {
			items[name] = &FleetStats{Name: name}
		}
		return items[name]
	}

	metricMap := map[string]func(item *FleetStats, v float64){
		"global_fleet_cpu_usage_cores":        func(item *FleetStats, v float64) { item.CPUUsageCores = v },
		"global_fleet_cpu_capacity_cores":     func(item *FleetStats, v float64) { item.CPUCapacityCores = v },
		"global_fleet_memory_usage_bytes":     func(item *FleetStats, v float64) { item.MemoryUsageBytes = v },
		"global_fleet_memory_capacity_bytes":  func(item *FleetStats, v float64) { item.MemoryCapacityBytes = v },
		"global_fleet_storage_usage_bytes":    func(item *FleetStats, v float64) { item.StorageUsageBytes = v },
		"global_fleet_storage_capacity_bytes": func(item *FleetStats, v float64) { item.StorageCapacityBytes = v },
		"global_fleet_node_total":             func(item *FleetStats, v float64) { item.NodeTotal = v },
		"global_fleet_node_ready_total":       func(item *FleetStats, v float64) { item.NodeReadyTotal = v },
		"global_fleet_cluster_total":          func(item *FleetStats, v float64) { item.ClusterTotal = v },
		"global_namespace_info":               func(item *FleetStats, v float64) { item.NamespaceTotal = v },
		"global_cluster_pod_total":            func(item *FleetStats, v float64) { item.PodTotal = v },
		"global_cluster_running_pod_total":    func(item *FleetStats, v float64) { item.RunningPodTotal = v },
	}

	for metric, setter := range metricMap {
		var expr string
		switch metric {
		case "global_namespace_info":
			expr = fmt.Sprintf("count by (fleet) (%s%s)", metric, matchers(selector))
		default:
			expr = fmt.Sprintf("sum by (fleet) (%s%s)", metric, matchers(selector))
		}
		samples, err := h.instant(ctx, expr)
		if err != nil {
			*lastErr = err
			continue
		}
		for _, s := range samples {
			setter(ensureFleet(s.Metric["fleet"]), s.Value)
		}
	}

	result := make([]FleetStats, 0, len(items))
	for _, item := range items {
		result = append(result, *item)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})
	return result
}

// OverviewTimeseries returns a single aggregate time-series for the requested
// overview metric. Currently only "cpu_usage_rate" is supported and represents
// overall CPU usage percentage across all selected fleets.
func (h *Handlers) OverviewTimeseries(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	base := response.OKBase()
	params := parseParams(r)
	selector := selectorFromParams(params)

	metric := r.URL.Query().Get("metric")
	if metric == "" {
		metric = "cpu_usage_rate"
	}

	var expr string
	switch metric {
	case "cpu_usage_rate":
		m := matchers(selector)
		expr = fmt.Sprintf("sum(global_fleet_cpu_usage_cores%s) / sum(global_fleet_cpu_capacity_cores%s) * 100", m, m)
	default:
		errorResponse(w, http.StatusBadRequest, response.StatusAdapterFailure, fmt.Sprintf("unsupported metric: %s", metric))
		return
	}

	seriesList, err := h.rangeQuery(ctx, expr, params.start, params.end, params.step)
	if err != nil {
		base.Status = response.StatusAdapterFailure
		base.Message = err.Error()
		response.JSON(w, http.StatusOK, OverviewTimeseriesResponse{Base: base})
		return
	}

	resp := OverviewTimeseriesResponse{
		Base:   base,
		Metric: metric,
		Unit:   "%",
	}

	if len(seriesList) > 0 {
		src := seriesList[0]
		points := make([]TimeseriesPoint, 0, len(src.Points))
		for _, p := range src.Points {
			points = append(points, TimeseriesPoint{
				Timestamp: p.Timestamp.Unix(),
				Value:     p.Value,
			})
		}
		resp.Series = Timeseries{
			Metric: src.Metric,
			Points: points,
		}
	}

	response.JSON(w, http.StatusOK, resp)
}
