package handlers

import (
	"fmt"
	"net/http"
	"sort"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/response"
)

// RankingItem describes a single ranked entry.
type RankingItem struct {
	Name  string  `json:"name"`
	Fleet string  `json:"fleet"`
	Value float64 `json:"value"`
	Unit  string  `json:"unit"`
}

// RankingsResponse is the response for Rankings.
type RankingsResponse struct {
	response.Base
	Scope  string        `json:"scope"`
	Metric string        `json:"metric"`
	Items  []RankingItem `json:"items"`
}

// Rankings returns CPU or memory top-N across clusters, workspaces, or namespaces.
func (h *Handlers) Rankings(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	metric := r.URL.Query().Get("metric")
	scope := r.URL.Query().Get("scope")
	params := parseParams(r)
	limit := params.limit

	if metric == "" || scope == "" {
		errorResponse(w, http.StatusBadRequest, response.StatusHealthy, "metric and scope query parameters are required")
		return
	}

	var expr string
	var nameKey string
	var unit string
	var groupLabels string

	switch scope {
	case "cluster":
		groupLabels = "fleet,cluster"
		nameKey = "cluster"
		switch metric {
		case "cpu":
			expr = rankedSumExpr(groupLabels, "global_cluster_cpu_usage_cores", params)
			unit = "cores"
		case "memory":
			expr = rankedSumExpr(groupLabels, "global_cluster_memory_usage_bytes", params)
			unit = "bytes"
		case "cpu_usage_percent":
			expr = rankedPercentExpr(groupLabels, "global_cluster_cpu_usage_cores", "global_cluster_cpu_capacity_cores", params)
			unit = "%"
		case "memory_usage_percent":
			expr = rankedPercentExpr(groupLabels, "global_cluster_memory_usage_bytes", "global_cluster_memory_capacity_bytes", params)
			unit = "%"
		default:
			errorResponse(w, http.StatusBadRequest, response.StatusHealthy, "unsupported metric for cluster scope")
			return
		}
	case "workspace":
		groupLabels = "fleet,workspace"
		nameKey = "workspace"
		switch metric {
		case "cpu":
			expr = rankedSumExpr(groupLabels, "global_workspace_cpu_used_cores", params)
			unit = "cores"
		case "memory":
			expr = rankedSumExpr(groupLabels, "global_workspace_memory_used_bytes", params)
			unit = "bytes"
		case "cpu_usage_percent", "cpu_requests_usage_percent":
			expr = rankedPercentExpr(groupLabels, "global_workspace_cpu_used_cores", "global_workspace_cpu_requests_cores", params)
			unit = "%"
		case "cpu_limits_usage_percent":
			expr = rankedPercentExpr(groupLabels, "global_workspace_cpu_used_cores", "global_workspace_cpu_limits_cores", params)
			unit = "%"
		case "memory_usage_percent", "memory_requests_usage_percent":
			expr = rankedPercentExpr(groupLabels, "global_workspace_memory_used_bytes", "global_workspace_memory_requests_bytes", params)
			unit = "%"
		case "memory_limits_usage_percent":
			expr = rankedPercentExpr(groupLabels, "global_workspace_memory_used_bytes", "global_workspace_memory_limits_bytes", params)
			unit = "%"
		default:
			errorResponse(w, http.StatusBadRequest, response.StatusHealthy, "unsupported metric for workspace scope")
			return
		}
	case "namespace":
		groupLabels = "fleet,workspace,namespace"
		nameKey = "namespace"
		switch metric {
		case "cpu":
			expr = rankedSumExpr(groupLabels, "global_namespace_cpu_used_cores", params)
			unit = "cores"
		case "memory":
			expr = rankedSumExpr(groupLabels, "global_namespace_memory_used_bytes", params)
			unit = "bytes"
		case "cpu_usage_percent", "cpu_requests_usage_percent":
			expr = rankedPercentExpr(groupLabels, "global_namespace_cpu_used_cores", "global_namespace_cpu_requests_cores", params)
			unit = "%"
		case "cpu_limits_usage_percent":
			expr = rankedPercentExpr(groupLabels, "global_namespace_cpu_used_cores", "global_namespace_cpu_limits_cores", params)
			unit = "%"
		case "memory_usage_percent", "memory_requests_usage_percent":
			expr = rankedPercentExpr(groupLabels, "global_namespace_memory_used_bytes", "global_namespace_memory_requests_bytes", params)
			unit = "%"
		case "memory_limits_usage_percent":
			expr = rankedPercentExpr(groupLabels, "global_namespace_memory_used_bytes", "global_namespace_memory_limits_bytes", params)
			unit = "%"
		default:
			errorResponse(w, http.StatusBadRequest, response.StatusHealthy, "unsupported metric for namespace scope")
			return
		}
	default:
		errorResponse(w, http.StatusBadRequest, response.StatusHealthy, "unsupported scope, use cluster, workspace, or namespace")
		return
	}

	samples, err := h.instant(ctx, expr)
	if err != nil {
		errorResponse(w, http.StatusBadGateway, response.StatusAdapterFailure, err.Error())
		return
	}

	items := make([]RankingItem, 0, len(samples))
	for _, s := range samples {
		item := RankingItem{
			Name:  s.Metric[nameKey],
			Fleet: s.Metric["fleet"],
			Value: s.Value,
			Unit:  unit,
		}
		if item.Name == "" {
			continue
		}
		items = append(items, item)
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].Value > items[j].Value
	})
	if limit > 0 && len(items) > limit {
		items = items[:limit]
	}

	response.JSON(w, http.StatusOK, RankingsResponse{
		Base:   response.OKBase(),
		Scope:  scope,
		Metric: metric,
		Items:  items,
	})
}

func rankedSumExpr(groupLabels, metric string, params queryParams) string {
	return fmt.Sprintf("sum by (%s) (%s%s)", groupLabels, metric, matchersForMetric(metric, selectorFromParams(params)))
}

func rankedPercentExpr(groupLabels, numerator, denominator string, params queryParams) string {
	selector := selectorFromParams(params)
	return fmt.Sprintf("(sum by (%s) (%s%s) / sum by (%s) (%s%s))", groupLabels, numerator, matchersForMetric(numerator, selector), groupLabels, denominator, matchersForMetric(denominator, selector))
}
