// Package prometheus defines the Global Prometheus query client contract.
package prometheus

import (
	"context"
	"time"
)

// Sample is a single instant-query result.
type Sample struct {
	Metric map[string]string
	Value  float64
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

// Client queries Global Prometheus.
type Client interface {
	InstantQuery(ctx context.Context, expr string) ([]Sample, error)
	RangeQuery(ctx context.Context, expr string, start, end time.Time, step time.Duration) ([]Series, error)
}
