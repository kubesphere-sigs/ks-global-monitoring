package handlers

import (
	"net/http"

	"github.com/Gentleelephant/global-support/global-api-server/internal/response"
)

// NamespaceUsage returns aggregated resource usage for a namespace.
func (h *Handlers) NamespaceUsage(w http.ResponseWriter, r *http.Request) {
	response.NotImplemented(w, "NamespaceUsage")
}
