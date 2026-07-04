package handlers

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"time"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/response"
)

// FleetItem describes a fleet in the ListFleets response.
type FleetItem struct {
	Name              string          `json:"name"`
	DisplayName       string          `json:"displayName"`
	ClusterTotal      float64         `json:"clusterTotal"`
	NamespaceTotal    float64         `json:"namespaceTotal"`
	WorkspaceTotal    float64         `json:"workspaceTotal"`
	Connected         bool            `json:"connected"`
	MonitoringEnabled bool            `json:"monitoringEnabled"`
	AdapterUp         bool            `json:"adapterUp"`
	LastDataTimestamp int64           `json:"lastDataTimestamp"`
	FreshnessSeconds  int64           `json:"freshnessSeconds"`
	Status            response.Status `json:"status"`
}

// ListFleetsResponse is the response for ListFleets.
type ListFleetsResponse struct {
	response.Base
	Items      []FleetItem `json:"items"`
	Total      int         `json:"total"`
	Page       int         `json:"page,omitempty"`
	TotalPages int         `json:"total_page,omitempty"`
}

// ListFleets returns visible fleets with monitoring status.
// Fleets are discovered from the data in Global Prometheus.
func (h *Handlers) ListFleets(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	base := response.OKBase()
	params := parseParams(r)
	selector := selectorFromParams(params)
	page := parseLimit(r.URL.Query().Get("page"), 1)

	// Discover all fleets that have data in Global Prometheus.
	fleetSamples, err := h.instant(ctx, fmt.Sprintf("count by (fleet) (global_fleet_cluster_total%s)", matchers(selector)))
	if err != nil {
		response.JSON(w, http.StatusOK, ListFleetsResponse{
			Base:       response.ErrorBase(response.StatusAdapterFailure, err.Error()),
			Items:      []FleetItem{},
			Total:      0,
			Page:       page,
			TotalPages: 0,
		})
		return
	}
	if len(fleetSamples) == 0 {
		response.JSON(w, http.StatusOK, ListFleetsResponse{
			Base:       base,
			Items:      []FleetItem{},
			Total:      0,
			Page:       page,
			TotalPages: 0,
		})
		return
	}

	// Build a set of active fleets.
	fleetNames := make([]string, 0, len(fleetSamples))
	for _, s := range fleetSamples {
		if name := s.Metric["fleet"]; name != "" {
			fleetNames = append(fleetNames, name)
		}
	}
	if len(fleetNames) == 0 {
		response.JSON(w, http.StatusOK, ListFleetsResponse{
			Base:       base,
			Items:      []FleetItem{},
			Total:      0,
			Page:       page,
			TotalPages: 0,
		})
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
	freshnessIndex := make(map[string]int64)
	freshSamples, _ := h.instant(ctx, fmt.Sprintf("global_fleet_adapter_last_successful_collect_timestamp_seconds%s", matchers(selector)))
	for _, s := range freshSamples {
		if name := s.Metric["fleet"]; name != "" {
			freshnessIndex[name] = int64(s.Value)
		}
	}

	clusterTotals := h.fleetValueIndex(ctx, fmt.Sprintf("sum by (fleet) (global_fleet_cluster_total%s)", matchers(selector)))
	namespaceTotals := h.fleetValueIndex(ctx, fmt.Sprintf("count by (fleet) (global_namespace_info%s)", matchers(selector)))
	workspaceTotals := h.fleetValueIndex(ctx, fmt.Sprintf("count by (fleet) (count by (fleet, workspace) (global_workspace_namespace_total%s))", matchers(selector)))

	// Build fleet list.
	now := time.Now().Unix()
	items := make([]FleetItem, 0, len(fleetNames))
	for _, name := range fleetNames {
		item := FleetItem{
			Name:              name,
			DisplayName:       name,
			ClusterTotal:      clusterTotals[name],
			NamespaceTotal:    namespaceTotals[name],
			WorkspaceTotal:    workspaceTotals[name],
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

	// Sort by fleet name for a stable, deterministic page order.
	sort.Slice(items, func(i, j int) bool {
		return items[i].Name < items[j].Name
	})

	total := len(items)
	if params.limit > 0 {
		start := (page - 1) * params.limit
		if start < 0 {
			start = 0
		}
		if start > len(items) {
			start = len(items)
		}
		end := start + params.limit
		if end > len(items) {
			end = len(items)
		}
		items = items[start:end]
	}

	response.JSON(w, http.StatusOK, ListFleetsResponse{
		Base:       base,
		Items:      items,
		Total:      total,
		Page:       page,
		TotalPages: pageCount(total, params.limit),
	})
}

func (h *Handlers) fleetValueIndex(ctx context.Context, expr string) map[string]float64 {
	index := make(map[string]float64)
	samples, err := h.instant(ctx, expr)
	if err != nil {
		return index
	}
	for _, s := range samples {
		if name := s.Metric["fleet"]; name != "" {
			index[name] += s.Value
		}
	}
	return index
}
