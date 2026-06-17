// Package selfmetrics exposes adapter operational metrics and holds the
// runtime state derived from collection cycles.
package selfmetrics

import (
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// SelfMetrics owns all adapter self metrics and the latest collection state.
type SelfMetrics struct {
	region string

	up                      *prometheus.GaugeVec
	lastCollectTimestamp    *prometheus.GaugeVec
	lastSuccessfulTimestamp *prometheus.GaugeVec
	collectionDuration      *prometheus.HistogramVec
	queryFailures           *prometheus.CounterVec
	exportedSeries          *prometheus.GaugeVec

	mu          sync.RWMutex
	lastAttempt time.Time
	lastSuccess time.Time
	lastCycleOK bool
	seriesCount int
}

// New registers the adapter self metrics in registry.
func New(registry *prometheus.Registry, region string) *SelfMetrics {
	s := &SelfMetrics{
		region: region,
		up: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "global_region_adapter_up",
			Help: "Whether the region adapter process is up (1) or not (0).",
		}, []string{"region"}),
		lastCollectTimestamp: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "global_region_adapter_last_collect_timestamp_seconds",
			Help: "Unix timestamp of the last collection attempt.",
		}, []string{"region"}),
		lastSuccessfulTimestamp: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "global_region_adapter_last_successful_collect_timestamp_seconds",
			Help: "Unix timestamp of the last successful collection.",
		}, []string{"region"}),
		collectionDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "global_region_adapter_collection_duration_seconds",
			Help:    "Duration of collection cycles in seconds.",
			Buckets: prometheus.DefBuckets,
		}, []string{"region"}),
		queryFailures: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "global_region_adapter_query_failure_total",
			Help: "Total number of query failures across collection cycles.",
		}, []string{"region"}),
		exportedSeries: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "global_region_adapter_exported_series_total",
			Help: "Number of summary series currently exposed by the adapter.",
		}, []string{"region"}),
	}

	registry.MustRegister(
		s.up,
		s.lastCollectTimestamp,
		s.lastSuccessfulTimestamp,
		s.collectionDuration,
		s.queryFailures,
		s.exportedSeries,
	)

	s.up.WithLabelValues(region).Set(1)
	s.lastCollectTimestamp.WithLabelValues(region).Set(0)
	s.lastSuccessfulTimestamp.WithLabelValues(region).Set(0)
	s.exportedSeries.WithLabelValues(region).Set(0)
	s.queryFailures.WithLabelValues(region).Add(0)
	s.collectionDuration.WithLabelValues(region).Observe(0)
	return s
}

// SetUp sets the adapter up metric.
func (s *SelfMetrics) SetUp(v float64) {
	s.up.WithLabelValues(s.region).Set(v)
}

// RecordCollection updates the self metrics and internal state for one cycle.
func (s *SelfMetrics) RecordCollection(region string, start time.Time, cycleErr error, seriesCount int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.lastAttempt = start
	s.lastCollectTimestamp.WithLabelValues(region).Set(float64(start.Unix()))
	s.collectionDuration.WithLabelValues(region).Observe(time.Since(start).Seconds())

	// If we emitted a partial snapshot, record the success timestamp and series
	// count so that /readyz sees fresh data, but keep lastCycleOK false when any
	// group failed.
	if seriesCount > 0 {
		s.lastSuccess = start
		s.lastSuccessfulTimestamp.WithLabelValues(region).Set(float64(start.Unix()))
		s.seriesCount = seriesCount
		s.exportedSeries.WithLabelValues(region).Set(float64(seriesCount))
	}
	if cycleErr != nil {
		s.lastCycleOK = false
		s.queryFailures.WithLabelValues(region).Inc()
	} else {
		s.lastCycleOK = true
	}
}

// ConfigLoaded reports whether configuration was successfully loaded.
// SelfMetrics is only constructed after config load, so this always returns true.
func (s *SelfMetrics) ConfigLoaded() bool { return true }

// LastAttempt returns the time of the most recent collection attempt.
func (s *SelfMetrics) LastAttempt() time.Time {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lastAttempt
}

// LastSuccess returns the time of the most recent successful collection.
func (s *SelfMetrics) LastSuccess() time.Time {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lastSuccess
}

// LastCycleOK reports whether the most recent collection cycle succeeded.
func (s *SelfMetrics) LastCycleOK() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lastCycleOK
}

// ExportedSeries returns the number of series in the last successful snapshot.
func (s *SelfMetrics) ExportedSeries() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.seriesCount
}
