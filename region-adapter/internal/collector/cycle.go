package collector

import (
	"context"
	"time"

	"github.com/Gentleelephant/global-support/region-adapter/internal/exporter"
	"github.com/Gentleelephant/global-support/region-adapter/internal/model"
	"github.com/Gentleelephant/global-support/region-adapter/internal/selfmetrics"
)

// QueryFunc performs the actual metric query for one collection cycle.
// The real implementation is blocked on B1/B8/B10; skeleton callers supply a stub.
type QueryFunc func(ctx context.Context) ([]model.MetricSample, error)

// Cycle implements scheduler.Collector. It runs query, updates the exporter
// snapshot, and records self metrics for the cycle.
type Cycle struct {
	query    QueryFunc
	exporter *exporter.Exporter
	self     *selfmetrics.SelfMetrics
	region   string
}

// NewCycle returns a Cycle bound to query, exporter, and self metrics.
func NewCycle(query QueryFunc, exp *exporter.Exporter, self *selfmetrics.SelfMetrics, region string) *Cycle {
	return &Cycle{query: query, exporter: exp, self: self, region: region}
}

// Collect implements scheduler.Collector.
func (c *Cycle) Collect(ctx context.Context) error {
	start := time.Now()
	samples, err := c.query(ctx)
	if err != nil {
		c.self.RecordCollection(c.region, start, err, 0)
		return err
	}
	c.exporter.Update(samples)
	c.self.RecordCollection(c.region, start, nil, len(samples))
	return nil
}
