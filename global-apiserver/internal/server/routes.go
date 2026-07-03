package server

import (
	"context"
	"net/http"
	"strings"
	"time"
)

func (s *Server) registerRoutes() {
	h := s.handlers

	healthz := func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}

	readyz := func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		// Use prometheus_build_info instead of up: up is empty when there are no
		// scrape targets, which is the normal state for a receiver-only Prometheus.
		if _, err := s.client.InstantQuery(ctx, "prometheus_build_info"); err != nil {
			http.Error(w, "not ready: prometheus unreachable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}

	routes := []struct {
		path    string
		handler http.HandlerFunc
	}{
		{"/healthz", healthz},
		{"/readyz", readyz},
		{"/overview", h.GlobalOverview},
		{"/overview/timeseries", h.OverviewTimeseries},
		{"/platform-overview", h.PlatformOverview},
		{"/platform_metrics", h.PlatformMetrics},
		{"/region_metrics", h.RegionMetrics},
		{"/cluster_metrics", h.ClusterMetrics},
		{"/node_metrics", h.NodeMetrics},
		{"/workspace_metrics", h.WorkspaceMetrics},
		{"/namespace_metrics", h.NamespaceMetrics},
		{"/workload_metrics", h.WorkloadMetrics},
		{"/component_metrics", h.ComponentMetrics},
		{"/alert_metrics", h.AlertMetrics},
		{"/targets/metadata", h.TargetMetadata},
		{"/targets/labelvalues", h.TargetLabelValues},
		{"/targets/labelsets", h.TargetLabelSets},
		{"/fleets", h.ListFleets},
		{"/clusters", h.ListClusters},
		{"/nodes", h.ListNodes},
		{"/control-plane", h.ControlPlaneOverview},
		{"/rankings", h.Rankings},
		{"/workspace-overview", h.WorkspaceOverview},
		{"/workspaces", h.ListWorkspaces},
		{"/namespaces", h.ListNamespaces},
		{"/pods", h.ListPods},
		{"/deployments", h.ListDeployments},
		{"/statefulsets", h.ListStatefulSets},
		{"/daemonsets", h.ListDaemonSets},
		{"/workloads", h.ListWorkloads},
		{"/status", h.MonitoringStatus},
	}

	for _, prefix := range routePrefixes(s.cfg.APIPrefix) {
		for _, route := range routes {
			s.mux.HandleFunc("GET "+prefix+route.path, route.handler)
		}
	}
}

func routePrefixes(apiPrefix string) []string {
	prefix := strings.TrimRight(apiPrefix, "/")
	if prefix == "" {
		return []string{""}
	}
	return []string{prefix, ""}
}
