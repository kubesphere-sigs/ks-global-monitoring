package handlers

import (
	"net/http"

	"github.com/Gentleelephant/global-support/global-api-server/internal/response"
)

// ListClusters returns cluster summaries for a Region.
func (h *Handlers) ListClusters(w http.ResponseWriter, r *http.Request) {
	response.NotImplemented(w, "ListClusters")
}

// ListClusterNodes returns node summaries for a cluster.
func (h *Handlers) ListClusterNodes(w http.ResponseWriter, r *http.Request) {
	response.NotImplemented(w, "ListClusterNodes")
}
