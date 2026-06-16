package handlers

import (
	"net/http"

	"github.com/Gentleelephant/global-support/global-api-server/internal/response"
)

// MonitoringStatus returns global dependency health.
func (h *Handlers) MonitoringStatus(w http.ResponseWriter, r *http.Request) {
	response.NotImplemented(w, "MonitoringStatus")
}
