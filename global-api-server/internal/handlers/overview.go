package handlers

import (
	"net/http"

	"github.com/Gentleelephant/global-support/global-api-server/internal/response"
)

// RegionOverview returns summary metrics for a Region.
func (h *Handlers) RegionOverview(w http.ResponseWriter, r *http.Request) {
	response.NotImplemented(w, "RegionOverview")
}
