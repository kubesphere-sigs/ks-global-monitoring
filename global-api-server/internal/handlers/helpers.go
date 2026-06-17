package handlers

import (
	"errors"
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Gentleelephant/global-support/global-api-server/internal/prometheus"
	"github.com/Gentleelephant/global-support/global-api-server/internal/response"
)

// queryParams holds commonly parsed request parameters.
type queryParams struct {
	region    string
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
		region:    q.Get("region"),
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

// regionFromRequest returns the region path value or query parameter.
// Returns empty string if neither is provided (cross-region query).
func (h *Handlers) regionFromRequest(r *http.Request) string {
	if v := r.PathValue("region"); v != "" {
		return v
	}
	return r.URL.Query().Get("region")
}
// requireRegion returns the region from the path value, or an error if missing.
// Use for endpoints that always need a specific region (/regions/{region}/...).
func requireRegion(r *http.Request) (string, error) {
	region := r.PathValue("region")
	if region == "" {
		return "", errors.New("region path parameter is required")
	}
	return region, nil
}


// matchers builds a PromQL label matcher string from the supplied key/value pairs.
func matchers(m map[string]string) string {
	if len(m) == 0 {
		return ""
	}
	var parts []string
	for k, v := range m {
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
