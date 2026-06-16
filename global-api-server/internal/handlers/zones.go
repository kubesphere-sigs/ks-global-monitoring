package handlers

import (
	"net/http"

	"github.com/Gentleelephant/global-support/global-api-server/internal/response"
)

// ListZones returns Zone summaries for a Region.
func (h *Handlers) ListZones(w http.ResponseWriter, r *http.Request) {
	response.NotImplemented(w, "ListZones")
}
