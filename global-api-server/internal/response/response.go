// Package response provides shared API response models and helpers.
package response

import (
	"encoding/json"
	"net/http"
	"time"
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

// OKBase returns a healthy Base populated with the current timestamp.
func OKBase() Base {
	return Base{Status: StatusHealthy, UpdatedAt: time.Now().Unix()}
}

// ErrorBase returns a Base with the given status and message.
func ErrorBase(status Status, message string) Base {
	return Base{Status: status, Message: message, UpdatedAt: time.Now().Unix()}
}

// JSON writes v as JSON with the given HTTP status.
func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	payload, err := json.Marshal(v)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"status":"adapter_failure","message":"failed to encode response"}` + "\n"))
		return
	}
	w.WriteHeader(status)
	_, _ = w.Write(append(payload, '\n'))
}

// NotImplemented returns a placeholder response.
func NotImplemented(w http.ResponseWriter, endpoint string) {
	JSON(w, http.StatusNotImplemented, Base{
		Status:  StatusHealthy,
		Message: "placeholder: " + endpoint,
	})
}
