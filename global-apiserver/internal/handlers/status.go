package handlers

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/response"
)

// FleetStatus describes the health of a single fleet.
type FleetStatus struct {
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
	GlobalPrometheusReady bool          `json:"globalPrometheusReady"`
	Fleets                []FleetStatus `json:"fleets"`
	StaleFleets           int           `json:"staleFleets"`
	FailingFleets         int           `json:"failingFleets"`
	Timestamp             int64         `json:"timestamp"`
}

// MonitoringStatus returns global dependency health across all Fleets.
func (h *Handlers) MonitoringStatus(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	params := parseParams(r)
	selector := selectorFromParams(params)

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

	// Discover all fleets from data.
	fleetSamples, err := h.instant(ctx, fmt.Sprintf("count by (fleet) (global_fleet_cluster_total%s)", matchers(selector)))
	if err != nil || len(fleetSamples) == 0 {
		resp.Fleets = []FleetStatus{}
		resp.Base = base
		response.JSON(w, http.StatusOK, resp)
		return
	}

	// Query adapter health across all fleets.
	upIndex := make(map[string]bool)
	upSamples, _ := h.instant(ctx, fmt.Sprintf("global_fleet_adapter_up%s", matchers(selector)))
	for _, s := range upSamples {
		if name := s.Metric["fleet"]; name != "" && s.Value > 0 {
			upIndex[name] = true
		}
	}

	// Query data freshness across all fleets.
	freshnessIndex := make(map[string]float64)
	freshSamples, _ := h.instant(ctx, fmt.Sprintf("global_fleet_adapter_last_successful_collect_timestamp_seconds%s", matchers(selector)))
	for _, s := range freshSamples {
		if name := s.Metric["fleet"]; name != "" {
			freshnessIndex[name] = s.Value
		}
	}

	// Build fleet status list.
	now := time.Now().Unix()
	nowf := float64(now)
	fleets := make([]FleetStatus, 0, len(fleetSamples))
	for _, s := range fleetSamples {
		name := s.Metric["fleet"]
		if name == "" {
			continue
		}

		rs := FleetStatus{
			Name:              name,
			MonitoringEnabled: true,
		}

		if upIndex[name] {
			rs.AdapterUp = true
			rs.Connected = true
			rs.Status = response.StatusHealthy
		} else {
			rs.Status = response.StatusAdapterFailure
			resp.FailingFleets++
		}

		if ts, ok := freshnessIndex[name]; ok {
			rs.LastDataTimestamp = int64(ts)
			rs.FreshnessSeconds = nowf - ts
			if rs.FreshnessSeconds > freshnessThreshold.Seconds() {
				rs.Status = response.StatusDataDelayed
				resp.StaleFleets++
			}
		} else {
			resp.StaleFleets++
		}

		fleets = append(fleets, rs)
	}

	resp.Fleets = fleets
	resp.Base = base

	response.JSON(w, http.StatusOK, resp)
}
