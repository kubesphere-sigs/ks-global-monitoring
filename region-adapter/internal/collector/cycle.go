package collector

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Gentleelephant/global-support/region-adapter/internal/exporter"
	"github.com/Gentleelephant/global-support/region-adapter/internal/model"
	"github.com/Gentleelephant/global-support/region-adapter/internal/selfmetrics"
)

// QueryFunc performs the actual metric query for one collection cycle.
// It returns collected samples, any group names that failed, and an error if
// the whole cycle is non-recoverable. Per-group failures do not stop the cycle;
// they are reported as failedGroups and the partial snapshot is still published.
type QueryFunc func(ctx context.Context) ([]model.MetricSample, []string, error)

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
	samples, failedGroups, err := c.query(ctx)
	if err != nil {
		c.self.RecordCollection(c.region, start, err, 0)
		return err
	}
	if len(failedGroups) > 0 {
		err = fmt.Errorf("partial failure in groups: %s", strings.Join(failedGroups, ", "))
		if c.exporter.Snapshot() != nil {
			c.self.RecordCollection(c.region, start, err, 0)
			return nil
		}
	}
	c.exporter.Update(samples)
	c.self.RecordCollection(c.region, start, err, len(samples))
	return nil
}
