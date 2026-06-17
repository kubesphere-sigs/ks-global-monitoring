package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/Gentleelephant/global-support/global-api-server/internal/response"
)

// RegionStatus describes the health of a single Region.
type RegionStatus struct {
	Name              string          `json:"name"`
	Connected         bool            `json:"connected"`
	MonitoringEnabled bool            `json:"monitoringEnabled"`
	AdapterUp         bool            `json:"adapterUp"`
	LastDataTimestamp int64           `json:"lastDataTimestamp"`
	FreshnessSeconds  float64         `json:"freshnessSeconds"`
	Status            response.Status `json:"status"`
}

// MonitoringStatusResponse is the response for MonitoringStatus.
type MonitoringStatusResponse struct {
	response.Base
	GlobalPrometheusReady bool           `json:"globalPrometheusReady"`
	Regions               []RegionStatus `json:"regions"`
	StaleRegions          int            `json:"staleRegions"`
	FailingRegions        int            `json:"failingRegions"`
	Timestamp             int64          `json:"timestamp"`
}

// MonitoringStatus returns global dependency health across all Regions.
func (h *Handlers) MonitoringStatus(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	base := response.OKBase()
	resp := MonitoringStatusResponse{
		Timestamp: time.Now().Unix(),
	}

	// Check Global Prometheus health.
	_, err := h.instant(ctx, "prometheus_build_info")
	if err != nil {
		resp.GlobalPrometheusReady = false
		base.Status = response.StatusDisconnected
		base.Message = "prometheus unreachable: " + err.Error()
	} else {
		resp.GlobalPrometheusReady = true
	}

	// Discover all regions from data.
	regionSamples, err := h.instant(ctx, "count by (region) (global_region_cluster_total)")
	if err != nil || len(regionSamples) == 0 {
		resp.Regions = []RegionStatus{}
		resp.Base = base
		response.JSON(w, http.StatusOK, resp)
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
	freshnessIndex := make(map[string]float64)
	freshSamples, _ := h.instant(ctx, "global_region_adapter_last_successful_collect_timestamp_seconds")
	for _, s := range freshSamples {
		if name := s.Metric["region"]; name != "" {
			freshnessIndex[name] = s.Value
		}
	}

	// Build region status list.
	now := time.Now().Unix()
	nowf := float64(now)
	user := userFromRequest(r)
	regions := make([]RegionStatus, 0, len(regionSamples))
	for _, s := range regionSamples {
		name := s.Metric["region"]
		if name == "" {
			continue
		}
		if user != nil && !user.Admin && !user.CanSeeRegion(name) {
			continue
		}

		rs := RegionStatus{
			Name:              name,
			MonitoringEnabled: true,
		}

		if upIndex[name] {
			rs.AdapterUp = true
			rs.Connected = true
			rs.Status = response.StatusHealthy
		} else {
			rs.Status = response.StatusAdapterFailure
			resp.FailingRegions++
		}

		if ts, ok := freshnessIndex[name]; ok {
			rs.LastDataTimestamp = int64(ts)
			rs.FreshnessSeconds = nowf - ts
			if rs.FreshnessSeconds > 300 {
				rs.Status = response.StatusDataDelayed
				resp.StaleRegions++
			}
		} else {
			resp.StaleRegions++
		}

		regions = append(regions, rs)
	}

	resp.Regions = regions
	resp.Base = base

	response.JSON(w, http.StatusOK, resp)
}
