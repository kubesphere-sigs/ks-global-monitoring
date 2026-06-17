package handlers

import (
	"net/http"
	"time"

	"github.com/Gentleelephant/global-support/global-api-server/internal/response"
)

// RegionItem describes a Region in the ListRegions response.
type RegionItem struct {
	Name              string          `json:"name"`
	DisplayName       string          `json:"displayName"`
	Connected         bool            `json:"connected"`
	MonitoringEnabled bool            `json:"monitoringEnabled"`
	AdapterUp         bool            `json:"adapterUp"`
	LastDataTimestamp int64           `json:"lastDataTimestamp"`
	FreshnessSeconds  int64           `json:"freshnessSeconds"`
	Status            response.Status `json:"status"`
}

// ListRegionsResponse is the response for ListRegions.
type ListRegionsResponse struct {
	response.Base
	Items []RegionItem `json:"items"`
}

// ListRegions returns visible Regions with monitoring status.
// Regions are discovered from the data in Global Prometheus.
func (h *Handlers) ListRegions(w http.ResponseWriter, r *http.Request) {
	if !requireAnyRegion(w, r) {
		return
	}
	ctx := r.Context()
	base := response.OKBase()

	// Discover all regions that have data in Global Prometheus.
	regionSamples, err := h.instant(ctx, "count by (region) (global_region_cluster_total)")
	if err != nil || len(regionSamples) == 0 {
		response.JSON(w, http.StatusOK, ListRegionsResponse{
			Base:  base,
			Items: []RegionItem{},
		})
		return
	}

	// Build a set of active regions.
	regionNames := make([]string, 0, len(regionSamples))
	for _, s := range regionSamples {
		if name := s.Metric["region"]; name != "" {
			regionNames = append(regionNames, name)
		}
	}
	if len(regionNames) == 0 {
		response.JSON(w, http.StatusOK, ListRegionsResponse{
			Base:  base,
			Items: []RegionItem{},
		})
		return
	}

	// Query adapter health across all regions.
	upIndex := make(map[string]bool)
	upSamples, _ := h.instant(ctx, "global_region_adapter_up")
	for _, s := range upSamples {
		if name := s.Metric["region"]; name != "" && s.Value > 0 {
			upIndex[name] = true
		}
	}

	// Query data freshness across all regions.
	freshnessIndex := make(map[string]int64)
	freshSamples, _ := h.instant(ctx, "global_region_adapter_last_successful_collect_timestamp_seconds")
	for _, s := range freshSamples {
		if name := s.Metric["region"]; name != "" {
			freshnessIndex[name] = int64(s.Value)
		}
	}

	// Build region list.
	now := time.Now().Unix()
	items := make([]RegionItem, 0, len(regionNames))
	user := userFromRequest(r)
	for _, name := range regionNames {
		if user != nil && !user.Admin && !user.CanSeeRegion(name) {
			continue
		}
		item := RegionItem{
			Name:              name,
			DisplayName:       name,
			MonitoringEnabled: true,
		}

		if upIndex[name] {
			item.AdapterUp = true
			item.Connected = true
			item.Status = response.StatusHealthy
		} else {
			item.Status = response.StatusAdapterFailure
		}

		if ts, ok := freshnessIndex[name]; ok {
			item.LastDataTimestamp = ts
			item.FreshnessSeconds = now - ts
			if item.FreshnessSeconds > 300 {
				item.Status = response.StatusDataDelayed
			}
		}

		items = append(items, item)
	}

	response.JSON(w, http.StatusOK, ListRegionsResponse{Base: base, Items: items})
}
