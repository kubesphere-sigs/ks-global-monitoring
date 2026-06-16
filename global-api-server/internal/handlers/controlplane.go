package handlers

import (
	"net/http"

	"github.com/Gentleelephant/global-support/global-api-server/internal/response"
)

// ControlPlaneOverview returns etcd, API server, and scheduler summaries.
func (h *Handlers) ControlPlaneOverview(w http.ResponseWriter, r *http.Request) {
	response.NotImplemented(w, "ControlPlaneOverview")
}
