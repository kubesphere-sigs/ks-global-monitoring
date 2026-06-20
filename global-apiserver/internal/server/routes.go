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
	s.mux.HandleFunc("GET "+prefix+"/regions", s.withAuth(h.ListRegions))
	s.mux.HandleFunc("GET "+prefix+"/regions/{region}/overview", s.withAuth(h.RegionOverview))
	s.mux.HandleFunc("GET "+prefix+"/regions/{region}/zones", s.withAuth(h.ListZones))
	s.mux.HandleFunc("GET "+prefix+"/regions/{region}/clusters", s.withAuth(h.ListClusters))
	s.mux.HandleFunc("GET "+prefix+"/regions/{region}/clusters/{cluster}/nodes", s.withAuth(h.ListClusterNodes))
	s.mux.HandleFunc("GET "+prefix+"/regions/{region}/nodes/{node}", s.withAuth(h.NodeSummary))
	s.mux.HandleFunc("GET "+prefix+"/regions/{region}/control-plane", s.withAuth(h.ControlPlaneOverview))
	s.mux.HandleFunc("GET "+prefix+"/rankings", s.withAuth(h.Rankings))
	s.mux.HandleFunc("GET "+prefix+"/workspaces/{workspace}/usage", s.withAuth(h.WorkspaceUsage))
	s.mux.HandleFunc("GET "+prefix+"/workspaces/{workspace}/clusters", s.withAuth(h.WorkspaceClusterUsage))
	s.mux.HandleFunc("GET "+prefix+"/namespaces/{namespace}/usage", s.withAuth(h.NamespaceUsage))
	s.mux.HandleFunc("GET "+prefix+"/regions/{region}/namespaces", s.withAuth(h.ListNamespaces))
	s.mux.HandleFunc("GET "+prefix+"/regions/{region}/namespaces/{namespace}/pods", s.withAuth(h.ListPods))
	s.mux.HandleFunc("GET "+prefix+"/regions/{region}/namespaces/{namespace}/deployments", s.withAuth(h.ListDeployments))
	s.mux.HandleFunc("GET "+prefix+"/regions/{region}/namespaces/{namespace}/statefulsets", s.withAuth(h.ListStatefulSets))
	s.mux.HandleFunc("GET "+prefix+"/regions/{region}/namespaces/{namespace}/daemonsets", s.withAuth(h.ListDaemonSets))
	s.mux.HandleFunc("GET "+prefix+"/regions/{region}/namespaces/{namespace}/workloads", s.withAuth(h.ListWorkloads))
	s.mux.HandleFunc("GET "+prefix+"/status", s.withAuth(h.MonitoringStatus))
}
