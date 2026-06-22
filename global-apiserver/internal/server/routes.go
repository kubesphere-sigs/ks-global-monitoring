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

	s.mux.HandleFunc("GET "+prefix+"/overview", s.withAuth(h.GlobalOverview))
	s.mux.HandleFunc("GET "+prefix+"/fleets", s.withAuth(h.ListFleets))
	s.mux.HandleFunc("GET "+prefix+"/fleets/{fleet}/overview", s.withAuth(h.FleetOverview))
	s.mux.HandleFunc("GET "+prefix+"/fleets/{fleet}/zones", s.withAuth(h.ListZones))
	s.mux.HandleFunc("GET "+prefix+"/fleets/{fleet}/clusters", s.withAuth(h.ListClusters))
	s.mux.HandleFunc("GET "+prefix+"/fleets/{fleet}/clusters/{cluster}/nodes", s.withAuth(h.ListClusterNodes))
	s.mux.HandleFunc("GET "+prefix+"/fleets/{fleet}/nodes/{node}", s.withAuth(h.NodeSummary))
	s.mux.HandleFunc("GET "+prefix+"/fleets/{fleet}/control-plane", s.withAuth(h.ControlPlaneOverview))
	s.mux.HandleFunc("GET "+prefix+"/rankings", s.withAuth(h.Rankings))
	s.mux.HandleFunc("GET "+prefix+"/workspaces/{workspace}/usage", s.withAuth(h.WorkspaceUsage))
	s.mux.HandleFunc("GET "+prefix+"/workspaces/{workspace}/clusters", s.withAuth(h.WorkspaceClusterUsage))
	s.mux.HandleFunc("GET "+prefix+"/namespaces/{namespace}/usage", s.withAuth(h.NamespaceUsage))
	s.mux.HandleFunc("GET "+prefix+"/fleets/{fleet}/namespaces", s.withAuth(h.ListNamespaces))
	s.mux.HandleFunc("GET "+prefix+"/fleets/{fleet}/namespaces/{namespace}/pods", s.withAuth(h.ListPods))
	s.mux.HandleFunc("GET "+prefix+"/fleets/{fleet}/namespaces/{namespace}/deployments", s.withAuth(h.ListDeployments))
	s.mux.HandleFunc("GET "+prefix+"/fleets/{fleet}/namespaces/{namespace}/statefulsets", s.withAuth(h.ListStatefulSets))
	s.mux.HandleFunc("GET "+prefix+"/fleets/{fleet}/namespaces/{namespace}/daemonsets", s.withAuth(h.ListDaemonSets))
	s.mux.HandleFunc("GET "+prefix+"/fleets/{fleet}/namespaces/{namespace}/workloads", s.withAuth(h.ListWorkloads))
	s.mux.HandleFunc("GET "+prefix+"/status", s.withAuth(h.MonitoringStatus))
}
