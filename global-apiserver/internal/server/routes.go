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
	s.mux.HandleFunc("GET "+prefix+"/fleets", h.ListFleets)
	s.mux.HandleFunc("GET "+prefix+"/fleets/{fleet}/overview", h.FleetOverview)
	s.mux.HandleFunc("GET "+prefix+"/fleets/{fleet}/zones", h.ListZones)
	s.mux.HandleFunc("GET "+prefix+"/fleets/{fleet}/clusters", h.ListClusters)
	s.mux.HandleFunc("GET "+prefix+"/fleets/{fleet}/clusters/{cluster}/nodes", h.ListClusterNodes)
	s.mux.HandleFunc("GET "+prefix+"/fleets/{fleet}/nodes/{node}", h.NodeSummary)
	s.mux.HandleFunc("GET "+prefix+"/fleets/{fleet}/control-plane", h.ControlPlaneOverview)
	s.mux.HandleFunc("GET "+prefix+"/rankings", h.Rankings)
	s.mux.HandleFunc("GET "+prefix+"/workspaces/{workspace}/usage", h.WorkspaceUsage)
	s.mux.HandleFunc("GET "+prefix+"/workspaces/{workspace}/clusters", h.WorkspaceClusterUsage)
	s.mux.HandleFunc("GET "+prefix+"/namespaces/{namespace}/usage", h.NamespaceUsage)
	s.mux.HandleFunc("GET "+prefix+"/fleets/{fleet}/namespaces", h.ListNamespaces)
	s.mux.HandleFunc("GET "+prefix+"/fleets/{fleet}/namespaces/{namespace}/pods", h.ListPods)
	s.mux.HandleFunc("GET "+prefix+"/fleets/{fleet}/namespaces/{namespace}/deployments", h.ListDeployments)
	s.mux.HandleFunc("GET "+prefix+"/fleets/{fleet}/namespaces/{namespace}/statefulsets", h.ListStatefulSets)
	s.mux.HandleFunc("GET "+prefix+"/fleets/{fleet}/namespaces/{namespace}/daemonsets", h.ListDaemonSets)
	s.mux.HandleFunc("GET "+prefix+"/fleets/{fleet}/namespaces/{namespace}/workloads", h.ListWorkloads)
	s.mux.HandleFunc("GET "+prefix+"/status", h.MonitoringStatus)
}
