// Package prometheus defines the Global Prometheus query client contract.
package prometheus

import (
	"context"
	"time"
)

// Sample is a single instant-query result.
type Sample struct {
	Metric    map[string]string
	Timestamp time.Time
	Value     float64
}

// Point is a single range-query point.
type Point struct {
	Timestamp time.Time
	Value     float64
}

// Series is a single range-query time series.
type Series struct {
	Metric map[string]string
	Points []Point
}

// Metadata describes a metric name in metadata-style API responses.
type Metadata struct {
	Metric string `json:"metric,omitempty"`
	Type   string `json:"type,omitempty"`
	Help   string `json:"help,omitempty"`
}

// Client queries Global Prometheus.
type Client interface {
	InstantQuery(ctx context.Context, expr string) ([]Sample, error)
	InstantQueryAt(ctx context.Context, expr string, ts time.Time) ([]Sample, error)
	RangeQuery(ctx context.Context, expr string, start, end time.Time, step time.Duration) ([]Series, error)
	LabelValues(ctx context.Context, label string, matches []string, start, end time.Time) ([]string, error)
	Series(ctx context.Context, matches []string, start, end time.Time) ([]map[string]string, error)
}
