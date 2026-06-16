package handlers

import (
	"net/http"

	"github.com/Gentleelephant/global-support/global-api-server/internal/response"
)

// NodeSummary returns a compute or cluster node summary.
func (h *Handlers) NodeSummary(w http.ResponseWriter, r *http.Request) {
	response.NotImplemented(w, "NodeSummary")
}
