// Package exporter holds the in-memory snapshot of collected summary metrics
// and exposes them via prometheus.Collector.
package exporter

import (
	"sync"
	"time"

	"github.com/Gentleelephant/global-support/region-adapter/internal/model"
	"github.com/Gentleelephant/global-support/region-adapter/internal/selfmetrics"
	"github.com/prometheus/client_golang/prometheus"
)

// Snapshot is the latest successfully collected set of summary metrics.
type Snapshot struct {
	CollectedAt time.Time
	Samples     []model.MetricSample
}

// Exporter exposes the current summary snapshot to Prometheus scrapes.
type Exporter struct {
	region string
	self   *selfmetrics.SelfMetrics
	mu     sync.RWMutex
	snap   *Snapshot
}

// New creates an Exporter and registers it with registry.
func New(registry *prometheus.Registry, self *selfmetrics.SelfMetrics, region string) *Exporter {
	e := &Exporter{region: region, self: self}
	registry.MustRegister(e)
	return e
}

// Update replaces the in-memory snapshot with samples.
func (e *Exporter) Update(samples []model.MetricSample) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.snap = &Snapshot{CollectedAt: time.Now(), Samples: samples}
}

// Snapshot returns a shallow copy of the current snapshot.
func (e *Exporter) Snapshot() *Snapshot {
	e.mu.RLock()
	defer e.mu.RUnlock()
	if e.snap == nil {
		return nil
	}
	return &Snapshot{CollectedAt: e.snap.CollectedAt, Samples: e.snap.Samples}
}

// Describe implements prometheus.Collector.
func (e *Exporter) Describe(ch chan<- *prometheus.Desc) {
	// Untyped descriptors are emitted per sample in Collect.
}

// Collect implements prometheus.Collector.
func (e *Exporter) Collect(ch chan<- prometheus.Metric) {
	e.mu.RLock()
	snap := e.snap
	e.mu.RUnlock()

	if snap == nil {
		return
	}

	for _, s := range snap.Samples {
		labels := make([]string, 0, len(s.Labels)+1)
		values := make([]string, 0, len(s.Labels)+1)

		// Ensure region label is present.
		if _, ok := s.Labels["region"]; !ok {
			labels = append(labels, "region")
			values = append(values, e.region)
		}
		for k, v := range s.Labels {
			labels = append(labels, k)
			values = append(values, v)
		}

		desc := prometheus.NewDesc(s.Name, "Global summary metric "+s.Name, labels, nil)
		m, err := prometheus.NewConstMetric(desc, prometheus.GaugeValue, s.Value, values...)
		if err != nil {
			// Drop malformed samples; the transformer (B9) will later enforce validation.
			continue
		}
		ch <- m
	}
}
