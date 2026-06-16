package handlers

import (
	"net/http"

	"github.com/Gentleelephant/global-support/global-api-server/internal/response"
)

// WorkspaceUsage returns aggregated resource usage for a workspace.
func (h *Handlers) WorkspaceUsage(w http.ResponseWriter, r *http.Request) {
	response.NotImplemented(w, "WorkspaceUsage")
}
