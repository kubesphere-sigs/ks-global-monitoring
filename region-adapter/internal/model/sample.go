// Package model holds neutral data types shared by the collector,
// transformer, and exporter.
package model

// MetricSample is one summary metric value produced by the collector and
// exposed by the exporter. For the skeleton all samples are treated as gauges.
type MetricSample struct {
	Name   string
	Labels map[string]string
	Value  float64
}
