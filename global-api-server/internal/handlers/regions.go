package handlers

import (
	"net/http"

	"github.com/Gentleelephant/global-support/global-api-server/internal/response"
)

// ListRegions returns visible Regions with monitoring status.
func (h *Handlers) ListRegions(w http.ResponseWriter, r *http.Request) {
	response.NotImplemented(w, "ListRegions")
}
