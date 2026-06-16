// Package response provides shared API response models and helpers.
package response

import (
	"encoding/json"
	"net/http"
)

// Status is the logical monitoring state of a resource.
type Status string

const (
	StatusHealthy            Status = "healthy"
	StatusDisconnected       Status = "disconnected"
	StatusMonitoringDisabled Status = "monitoring_not_enabled"
	StatusAdapterFailure     Status = "adapter_failure"
	StatusDataDelayed        Status = "data_delayed"
	StatusNoPermission       Status = "no_permission"
)

// Base is included in most API responses.
type Base struct {
	Status    Status `json:"status"`
	Message   string `json:"message,omitempty"`
	UpdatedAt int64  `json:"updatedAt,omitempty"`
}

// JSON writes v as JSON with the given HTTP status.
func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// NotImplemented returns a placeholder response.
func NotImplemented(w http.ResponseWriter, endpoint string) {
	JSON(w, http.StatusNotImplemented, Base{
		Status:  StatusHealthy,
		Message: "placeholder: " + endpoint,
	})
}
