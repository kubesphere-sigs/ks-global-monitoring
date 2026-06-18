package handlers

import (
	"fmt"
	"net/http"
	"sort"

	"github.com/Gentleelephant/global-support/global-api-server/internal/response"
)

// RankingItem describes a single ranked entry.
type RankingItem struct {
	Name   string  `json:"name"`
	Region string  `json:"region"`
	Zone   string  `json:"zone"`
	Value  float64 `json:"value"`
	Unit   string  `json:"unit"`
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
	region := r.URL.Query().Get("region")
	limit := parseParams(r).limit

	if metric == "" || scope == "" {
		errorResponse(w, http.StatusBadRequest, response.StatusHealthy, "metric and scope query parameters are required")
		return
	}
	if region != "" && !requireRegionAccess(w, r, region) {
		return
	}
	if region == "" && !requireAnyRegion(w, r) {
		return
	}

	var promExpr string
	var nameKey string
	var unit string
	var groupLabels string

	switch scope {
	case "cluster":
		groupLabels = "region,zone,cluster"
		switch metric {
		case "cpu":
			promExpr = "global_cluster_cpu_usage_cores"
			nameKey = "cluster"
			unit = "cores"
		case "memory":
			promExpr = "global_cluster_memory_usage_bytes"
			nameKey = "cluster"
			unit = "bytes"
		default:
			errorResponse(w, http.StatusBadRequest, response.StatusHealthy, "unsupported metric for cluster scope, use cpu or memory")
			return
		}
	case "workspace":
		groupLabels = "region,workspace"
		switch metric {
		case "cpu":
			promExpr = "global_workspace_cpu_used_cores"
			nameKey = "workspace"
			unit = "cores"
		case "memory":
			promExpr = "global_workspace_memory_used_bytes"
			nameKey = "workspace"
			unit = "bytes"
		default:
			errorResponse(w, http.StatusBadRequest, response.StatusHealthy, "unsupported metric for workspace scope, use cpu or memory")
			return
		}
	case "namespace":
		groupLabels = "region,workspace,namespace"
		switch metric {
		case "cpu":
			promExpr = "global_namespace_cpu_used_cores"
			nameKey = "namespace"
			unit = "cores"
		case "memory":
			promExpr = "global_namespace_memory_used_bytes"
			nameKey = "namespace"
			unit = "bytes"
		default:
			errorResponse(w, http.StatusBadRequest, response.StatusHealthy, "unsupported metric for namespace scope, use cpu or memory")
			return
		}
	default:
		errorResponse(w, http.StatusBadRequest, response.StatusHealthy, "unsupported scope, use cluster, workspace, or namespace")
		return
	}

	m := make(map[string]string)
	if region != "" {
		m["region"] = region
	}
	expr := fmt.Sprintf("sum by (%s) (%s%s)", groupLabels, promExpr, matchers(m))

	samples, err := h.instant(ctx, expr)
	if err != nil {
		errorResponse(w, http.StatusBadGateway, response.StatusAdapterFailure, err.Error())
		return
	}

	items := make([]RankingItem, 0, len(samples))
	user := userFromRequest(r)
	for _, s := range samples {
		item := RankingItem{
			Name:   s.Metric[nameKey],
			Region: s.Metric["region"],
			Zone:   s.Metric["zone"],
			Value:  s.Value,
			Unit:   unit,
		}
		if item.Name == "" {
			continue
		}
		if user != nil && !user.Admin && !user.CanSeeRegion(item.Region) {
			continue
		}
		if scope == "workspace" && user != nil && !user.Admin && !user.CanSeeWorkspace(item.Name) {
			continue
		}
		if scope == "namespace" && user != nil && !user.Admin {
			ws := s.Metric["workspace"]
			if !user.CanSeeNamespace(ws, item.Name) {
				continue
			}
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
