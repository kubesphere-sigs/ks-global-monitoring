package handlers

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/prometheus"
	"github.com/Gentleelephant/global-support/global-apiserver/internal/response"
)

const freshnessThreshold = 5 * time.Minute

// queryParams holds commonly parsed request parameters.
type queryParams struct {
	fleets       []string
	clusters     []string
	workspaces   []string
	namespaces   []string
	nodes        []string
	storageTypes []string
	limit        int
	start        time.Time
	end          time.Time
	step         time.Duration
}

// parseParams extracts common query parameters with sensible defaults.
func parseParams(r *http.Request) queryParams {
	q := r.URL.Query()
	p := queryParams{
		fleets:       parseFleetSelector(q.Get("fleets"), q.Get("regions")),
		clusters:     parseCSV(q.Get("clusters")),
		workspaces:   parseCSV(q.Get("workspaces")),
		namespaces:   parseCSV(q.Get("namespaces")),
		nodes:        parseCSV(q.Get("nodes")),
		storageTypes: parseCSV(q.Get("storage_types") + "," + q.Get("storage_type")),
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

	p.limit = parseLimit(q.Get("limit"), 10)

	return p
}

func parseFleetSelector(fleets, regions string) []string {
	return parseCSV(fleets + "," + regions)
}

func parseLimit(raw string, defaultLimit int) int {
	if raw == "" {
		return defaultLimit
	}
	limit, err := strconv.Atoi(raw)
	if err != nil || limit <= 0 {
		return defaultLimit
	}
	return limit
}

func parseCSV(raw string) []string {
	if raw == "" {
		return nil
	}
	seen := make(map[string]struct{})
	items := make([]string, 0)
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if _, ok := seen[part]; ok {
			continue
		}
		seen[part] = struct{}{}
		items = append(items, part)
	}
	sort.Strings(items)
	return items
}

func regexAlternation(values []string) string {
	escaped := make([]string, 0, len(values))
	for _, value := range values {
		escaped = append(escaped, regexp.QuoteMeta(value))
	}
	sort.Strings(escaped)
	return strings.Join(escaped, "|")
}

func selectorFromParams(p queryParams) map[string][]string {
	m := make(map[string][]string)
	if len(p.fleets) > 0 {
		m["fleet"] = p.fleets
	}
	if len(p.clusters) > 0 {
		m["cluster"] = p.clusters
	}
	if len(p.workspaces) > 0 {
		m["workspace"] = p.workspaces
	}
	if len(p.namespaces) > 0 {
		m["namespace"] = p.namespaces
	}
	if len(p.nodes) > 0 {
		m["node"] = p.nodes
	}
	if len(p.storageTypes) > 0 {
		m["storage_type"] = p.storageTypes
	}
	return m
}

// matchers builds a PromQL label matcher string from the supplied label/value sets.
func matchers(m map[string][]string) string {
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
		values := m[k]
		switch len(values) {
		case 0:
			continue
		case 1:
			parts = append(parts, fmt.Sprintf("%s=%q", k, values[0]))
		default:
			parts = append(parts, fmt.Sprintf("%s=~%q", k, regexAlternation(values)))
		}
	}
	return "{" + strings.Join(parts, ",") + "}"
}

func matchersForMetric(metric string, selector map[string][]string) string {
	if len(selector["storage_type"]) == 0 || strings.Contains(metric, "_pvc_") || strings.Contains(metric, "storage_type") {
		return matchers(selector)
	}
	return matchers(selectorWithoutLabels(selector, "storage_type"))
}

func appendSelector(base map[string][]string, key string, values []string) map[string][]string {
	out := make(map[string][]string, len(base)+1)
	for k, v := range base {
		out[k] = append([]string(nil), v...)
	}
	if len(values) > 0 {
		out[key] = append([]string(nil), values...)
	}
	return out
}

func sampleMatches(sample map[string]string, selector map[string][]string) bool {
	for key, values := range selector {
		if len(values) == 0 {
			continue
		}
		value := sample[key]
		matched := false
		for _, candidate := range values {
			if value == candidate {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	return true
}

// instant runs an instant query through the Prometheus client.
func (h *Handlers) instant(ctx context.Context, expr string) ([]prometheus.Sample, error) {
	return h.client.InstantQuery(ctx, expr)
}

// rangeQuery runs a range query through the Prometheus client.
func (h *Handlers) rangeQuery(ctx context.Context, expr string, start, end time.Time, step time.Duration) ([]prometheus.Series, error) {
	return h.client.RangeQuery(ctx, expr, start, end, step)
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

func percent(numerator, denominator float64) float64 {
	if denominator == 0 {
		return 0
	}
	return numerator / denominator
}

// errorResponse writes a JSON error response with the given HTTP status.
func errorResponse(w http.ResponseWriter, status int, statusField response.Status, message string) {
	response.JSON(w, status, response.Base{Status: statusField, Message: message, UpdatedAt: time.Now().Unix()})
}
