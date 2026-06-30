package server

import (
	"context"
	"net/http"
	"time"
)

func (s *Server) registerRoutes() {
	prefix := s.cfg.APIPrefix
	h := s.handlers

	s.mux.HandleFunc("GET "+prefix+"/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	s.mux.HandleFunc("GET "+prefix+"/readyz", func(w http.ResponseWriter, r *http.Request) {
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
	})

	s.mux.HandleFunc("GET "+prefix+"/overview", h.GlobalOverview)
	s.mux.HandleFunc("GET "+prefix+"/overview/timeseries", h.OverviewTimeseries)
	s.mux.HandleFunc("GET "+prefix+"/platform-overview", h.PlatformOverview)
	s.mux.HandleFunc("GET "+prefix+"/fleets", h.ListFleets)
	s.mux.HandleFunc("GET "+prefix+"/clusters", h.ListClusters)
	s.mux.HandleFunc("GET "+prefix+"/nodes", h.ListNodes)
	s.mux.HandleFunc("GET "+prefix+"/control-plane", h.ControlPlaneOverview)
	s.mux.HandleFunc("GET "+prefix+"/rankings", h.Rankings)
	s.mux.HandleFunc("GET "+prefix+"/workspace-overview", h.WorkspaceOverview)
	s.mux.HandleFunc("GET "+prefix+"/workspaces", h.ListWorkspaces)
	s.mux.HandleFunc("GET "+prefix+"/namespaces", h.ListNamespaces)
	s.mux.HandleFunc("GET "+prefix+"/pods", h.ListPods)
	s.mux.HandleFunc("GET "+prefix+"/deployments", h.ListDeployments)
	s.mux.HandleFunc("GET "+prefix+"/statefulsets", h.ListStatefulSets)
	s.mux.HandleFunc("GET "+prefix+"/daemonsets", h.ListDaemonSets)
	s.mux.HandleFunc("GET "+prefix+"/workloads", h.ListWorkloads)
	s.mux.HandleFunc("GET "+prefix+"/status", h.MonitoringStatus)
}
