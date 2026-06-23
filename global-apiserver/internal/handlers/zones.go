package handlers

import (
	"fmt"
	"net/http"
	"sort"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/response"
)

// ZoneItem describes a Zone in the ListZones response.
type ZoneItem struct {
	Fleet                string  `json:"fleet"`
	Zone                 string  `json:"zone"`
	CPUUsageCores        float64 `json:"cpuUsageCores"`
	CPUCapacityCores     float64 `json:"cpuCapacityCores"`
	MemoryUsageBytes     float64 `json:"memoryUsageBytes"`
	MemoryCapacityBytes  float64 `json:"memoryCapacityBytes"`
	StorageUsageBytes    float64 `json:"storageUsageBytes"`
	StorageCapacityBytes float64 `json:"storageCapacityBytes"`
	NodeTotal            float64 `json:"nodeTotal"`
	NodeReadyTotal       float64 `json:"nodeReadyTotal"`
	ClusterTotal         float64 `json:"clusterTotal"`
	UpdatedAt            int64   `json:"updatedAt"`
}

// ListZonesResponse is the response for ListZones.
type ListZonesResponse struct {
	response.Base
	Items []ZoneItem `json:"items"`
}

// ListZones returns Zone summaries filtered by query parameters.
func (h *Handlers) ListZones(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	base := response.OKBase()
	selector := selectorFromParams(parseParams(r))

	metricMap := map[string]func(item *ZoneItem, v float64){
		"global_zone_cpu_usage_cores":        func(item *ZoneItem, v float64) { item.CPUUsageCores = v },
		"global_zone_cpu_capacity_cores":     func(item *ZoneItem, v float64) { item.CPUCapacityCores = v },
		"global_zone_memory_usage_bytes":     func(item *ZoneItem, v float64) { item.MemoryUsageBytes = v },
		"global_zone_memory_capacity_bytes":  func(item *ZoneItem, v float64) { item.MemoryCapacityBytes = v },
		"global_zone_storage_usage_bytes":    func(item *ZoneItem, v float64) { item.StorageUsageBytes = v },
		"global_zone_storage_capacity_bytes": func(item *ZoneItem, v float64) { item.StorageCapacityBytes = v },
		"global_zone_node_total":             func(item *ZoneItem, v float64) { item.NodeTotal = v },
		"global_zone_node_ready_total":       func(item *ZoneItem, v float64) { item.NodeReadyTotal = v },
		"global_zone_cluster_total":          func(item *ZoneItem, v float64) { item.ClusterTotal = v },
	}

	items := make(map[string]*ZoneItem)
	var lastErr error
	for metric, setter := range metricMap {
		expr := fmt.Sprintf("sum by (fleet, zone) (%s%s)", metric, matchers(selector))
		samples, err := h.instant(ctx, expr)
		if err != nil {
			lastErr = err
			continue
		}
		for _, s := range samples {
			fleet := s.Metric["fleet"]
			zone := s.Metric["zone"]
			if zone == "" {
				zone = "unknown"
			}
			if fleet == "" {
				fleet = "unknown"
			}
			key := fleet + "/" + zone
			if items[key] == nil {
				items[key] = &ZoneItem{Fleet: fleet, Zone: zone, UpdatedAt: base.UpdatedAt}
			}
			setter(items[key], s.Value)
		}
	}

	result := make([]ZoneItem, 0, len(items))
	for _, item := range items {
		result = append(result, *item)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Zone < result[j].Zone
	})

	if lastErr != nil {
		base.Status = response.StatusAdapterFailure
		base.Message = lastErr.Error()
	}

	response.JSON(w, http.StatusOK, ListZonesResponse{Base: base, Items: result})
}
