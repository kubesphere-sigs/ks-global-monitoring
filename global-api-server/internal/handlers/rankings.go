package handlers

import (
	"net/http"

	"github.com/Gentleelephant/global-support/global-api-server/internal/response"
)

// Rankings returns CPU or memory top-N across Regions.
func (h *Handlers) Rankings(w http.ResponseWriter, r *http.Request) {
	response.NotImplemented(w, "Rankings")
}
