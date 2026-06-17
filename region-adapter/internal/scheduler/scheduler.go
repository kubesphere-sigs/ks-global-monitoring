// Package scheduler runs periodic, single-flight collection cycles with a
// per-cycle timeout. It follows region-adapter-spec.md §7.6 and §8.
//
// Single-flight guarantee: a new cycle cannot start while a previous cycle is
// still running. This prevents overlapping queries against the Region unified
// monitoring query layer.
//
// Jitter: a random initial delay up to jitterMax is applied on Run to avoid
// synchronized bursts across Regions (spec §7.6).
package scheduler

import (
	"context"
	"math/rand"
	"sync"
	"time"
)

// Collector is the cycle body. The real implementation is task B10 (blocked on
// B1/B8); tests use stubs. Collect must honor ctx for cancellation/timeout.
type Collector interface {
	Collect(ctx context.Context) error
}

// Scheduler triggers Collector.Collect at every interval.
type Scheduler struct {
	collector Collector
	interval  time.Duration
	timeout   time.Duration
	jitterMax time.Duration
}

// New returns a Scheduler that runs collector every interval, with each cycle
// bounded by timeout. Jitter is set to 10% of the interval by default to
// avoid synchronized bursts across Regions (spec §7.6).
func New(collector Collector, interval, timeout time.Duration) *Scheduler {
	jitter := interval / 10
	if jitter <= 0 {
		jitter = 0
	}
	return &Scheduler{
		collector: collector,
		interval:  interval,
		timeout:   timeout,
		jitterMax: jitter,
	}
}

// NewWithJitter returns a Scheduler with a custom jitter max.
// Pass 0 to disable jitter entirely.
func NewWithJitter(collector Collector, interval, timeout, jitterMax time.Duration) *Scheduler {
	if jitterMax < 0 {
		jitterMax = 0
	}
	return &Scheduler{
		collector: collector,
		interval:  interval,
		timeout:   timeout,
		jitterMax: jitterMax,
	}
}

// Run blocks until ctx is canceled, invoking Collect once per interval. A run is
// skipped if the previous cycle is still in progress (single-flight). Each cycle
// gets its own context bounded by timeout, derived from ctx.
//
// On start, a random jitter delay (up to jitterMax) is applied so that
// co-deployed adapters in different Regions do not synchronize their collection
// windows.
func (s *Scheduler) Run(ctx context.Context) {
	var mu sync.Mutex
	running := false

	// Apply jitter before first tick to avoid synchronized bursts.
	if s.jitterMax > 0 {
		jitter := time.Duration(rand.Int63n(int64(s.jitterMax)))
		select {
		case <-ctx.Done():
			return
		case <-time.After(jitter):
		}
	}

	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			mu.Lock()
			if running {
				// Non-overlapping protection: skip this tick.
				mu.Unlock()
				continue
			}
			running = true
			mu.Unlock()

			go func() {
				defer func() {
					mu.Lock()
					running = false
					mu.Unlock()
				}()

				cycleCtx := ctx
				var cancel context.CancelFunc
				if s.timeout > 0 {
					cycleCtx, cancel = context.WithTimeout(ctx, s.timeout)
					defer cancel()
				}
				// Cycle errors are reported via self metrics in task A5; the
				// scheduler itself only guarantees ordering and timeout.
				_ = s.collector.Collect(cycleCtx)
			}()
		}
	}
}
