// Package health exposes /healthz and /readyz based on config load state and
// the freshness of the last successful collection.
package health

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/Gentleelephant/global-support/region-adapter/internal/config"
)

// Status is the logical adapter health state.
type Status string

const (
	StatusHealthy   Status = "healthy"
	StatusDegraded  Status = "degraded"
	StatusUnhealthy Status = "unhealthy"
)

// StateReader provides the runtime state needed for health decisions.
type StateReader interface {
	ConfigLoaded() bool
	LastAttempt() time.Time
	LastSuccess() time.Time
	LastCycleOK() bool
}

// Health computes health/readiness from configuration and self metrics.
type Health struct {
	cfg       *config.Config
	state     StateReader
	startedAt time.Time
}

// New returns a Health checker for cfg and state.
func New(cfg *config.Config, state StateReader) *Health {
	return &Health{cfg: cfg, state: state, startedAt: time.Now()}
}

// Live reports whether the process has loaded configuration.
func (h *Health) Live() bool {
	return h.state.ConfigLoaded()
}

// Ready reports whether the last successful collection is within the
// freshness threshold. A single failed cycle does not make the adapter
// unready as long as a previous valid snapshot is still fresh.
func (h *Health) Ready() bool {
	if !h.Live() {
		return false
	}
	last := h.state.LastSuccess()
	if last.IsZero() {
		return false
	}
	return time.Since(last) <= h.cfg.FreshnessThreshold
}

// Status returns the logical status.
func (h *Health) Status() Status {
	if !h.Live() {
		return StatusUnhealthy
	}
	if !h.Ready() {
		return StatusUnhealthy
	}
	if !h.state.LastCycleOK() {
		return StatusDegraded
	}
	return StatusHealthy
}

// RegisterOn registers /healthz and /readyz on mux.
func (h *Health) RegisterOn(mux *http.ServeMux) {
	mux.HandleFunc("/healthz", h.handleHealthz)
	mux.HandleFunc("/readyz", h.handleReadyz)
}

func (h *Health) handleHealthz(w http.ResponseWriter, r *http.Request) {
	status := http.StatusOK
	if !h.Live() {
		status = http.StatusServiceUnavailable
	}
	h.writeJSON(w, status, map[string]interface{}{
		"status": h.Status(),
		"live":   h.Live(),
	})
}

func (h *Health) handleReadyz(w http.ResponseWriter, r *http.Request) {
	status := http.StatusOK
	if !h.Ready() {
		status = http.StatusServiceUnavailable
	}
	h.writeJSON(w, status, map[string]interface{}{
		"status": h.Status(),
		"ready":  h.Ready(),
	})
}

func (h *Health) writeJSON(w http.ResponseWriter, status int, body map[string]interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
