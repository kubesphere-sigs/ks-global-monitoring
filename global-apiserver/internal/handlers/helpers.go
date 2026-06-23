package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/prometheus"
	"github.com/Gentleelephant/global-support/global-apiserver/internal/response"
)

// queryParams holds commonly parsed request parameters.
type queryParams struct {
	fleet     string
	zone      string
	cluster   string
	workspace string
	namespace string
	limit     int
	start     time.Time
	end       time.Time
	step      time.Duration
}

// parseParams extracts common query parameters with sensible defaults.
func parseParams(r *http.Request) queryParams {
	q := r.URL.Query()
	p := queryParams{
		fleet:     q.Get("fleet"),
		zone:      q.Get("zone"),
		cluster:   q.Get("cluster"),
		workspace: q.Get("workspace"),
		namespace: q.Get("namespace"),
	}

	tr := q.Get("time_range")
	if tr == "" {
		tr = "1h"
	}
	dur, err := time.ParseDuration(tr)
	if err != nil {
		dur = time.Hour
	}

	step := q.Get("step")
	if step == "" {
		step = "5m"
	}
	p.step, _ = time.ParseDuration(step)
	if p.step <= 0 {
		p.step = 5 * time.Minute
	}

	p.end = time.Now()
	p.start = p.end.Add(-dur)

	limit := q.Get("limit")
	if limit == "" {
		p.limit = 10
	} else {
		p.limit, _ = strconv.Atoi(limit)
		if p.limit <= 0 {
			p.limit = 10
		}
	}

	return p
}

// fleetFromRequest returns the fleet path value or query parameter.
// Returns empty string if neither is provided (cross-fleet query).
func (h *Handlers) fleetFromRequest(r *http.Request) string {
	if v := r.PathValue("fleet"); v != "" {
		return v
	}
	return r.URL.Query().Get("fleet")
}

// requireFleet returns the fleet from the path value, or an error if missing.
// Use for endpoints that always need a specific fleet (/fleets/{fleet}/...).
func requireFleet(r *http.Request) (string, error) {
	fleet := r.PathValue("fleet")
	if fleet == "" {
		return "", errors.New("fleet path parameter is required")
	}
	return fleet, nil
}

// matchers builds a PromQL label matcher string from the supplied key/value pairs.
func matchers(m map[string]string) string {
	if len(m) == 0 {
		return ""
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		v := m[k]
		parts = append(parts, fmt.Sprintf("%s=%q", k, v))
	}
	return "{" + strings.Join(parts, ",") + "}"
}

// instant runs an instant query through the Prometheus client.
func (h *Handlers) instant(ctx context.Context, expr string) ([]prometheus.Sample, error) {
	return h.client.InstantQuery(ctx, expr)
}

// sumSamples returns the sum of all sample values.
func sumSamples(samples []prometheus.Sample) float64 {
	var total float64
	for _, s := range samples {
		total += s.Value
	}
	return total
}

// aggregatePodPhases sums sample values by the "phase" label.
// It is used with global_pod_phase series to produce a status distribution
// such as {"Running": 10, "Pending": 2, "Failed": 1}.
func aggregatePodPhases(samples []prometheus.Sample) map[string]float64 {
	phases := make(map[string]float64)
	for _, s := range samples {
		phase := s.Metric["phase"]
		if phase == "" {
			continue
		}
		phases[phase] += s.Value
	}
	return phases
}

// firstValue returns the value of the first sample, or 0 if empty.
func firstValue(samples []prometheus.Sample) float64 {
	if len(samples) == 0 {
		return 0
	}
	return samples[0].Value
}

// errorResponse writes a JSON error response with the given HTTP status.
func errorResponse(w http.ResponseWriter, status int, statusField response.Status, message string) {
	response.JSON(w, status, response.Base{Status: statusField, Message: message, UpdatedAt: time.Now().Unix()})
}
