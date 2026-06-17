package server

import (
	"net/http"
)

func (s *Server) registerRoutes() {
	prefix := s.cfg.APIPrefix
	h := s.handlers

	s.mux.HandleFunc("GET "+prefix+"/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	s.mux.HandleFunc("GET "+prefix+"/overview", h.GlobalOverview)
	s.mux.HandleFunc("GET "+prefix+"/regions", h.ListRegions)
	s.mux.HandleFunc("GET "+prefix+"/regions/{region}/overview", h.RegionOverview)
	s.mux.HandleFunc("GET "+prefix+"/regions/{region}/zones", h.ListZones)
	s.mux.HandleFunc("GET "+prefix+"/regions/{region}/clusters", h.ListClusters)
	s.mux.HandleFunc("GET "+prefix+"/regions/{region}/clusters/{cluster}/nodes", h.ListClusterNodes)
	s.mux.HandleFunc("GET "+prefix+"/regions/{region}/nodes/{node}", h.NodeSummary)
	s.mux.HandleFunc("GET "+prefix+"/regions/{region}/control-plane", h.ControlPlaneOverview)
	s.mux.HandleFunc("GET "+prefix+"/rankings", h.Rankings)
	s.mux.HandleFunc("GET "+prefix+"/workspaces/{workspace}/usage", h.WorkspaceUsage)
	s.mux.HandleFunc("GET "+prefix+"/namespaces/{namespace}/usage", h.NamespaceUsage)
	s.mux.HandleFunc("GET "+prefix+"/status", h.MonitoringStatus)
}
