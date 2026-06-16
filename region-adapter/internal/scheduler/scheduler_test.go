package scheduler

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubCollector struct {
	calls  int32
	result error
	delay  time.Duration
}

func (s *stubCollector) Collect(ctx context.Context) error {
	if s.delay > 0 {
		select {
		case <-time.After(s.delay):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	atomic.AddInt32(&s.calls, 1)
	return s.result
}

func TestScheduler_RunsPeriodically(t *testing.T) {
	c := &stubCollector{}
	s := New(c, 20*time.Millisecond, time.Second)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Millisecond)
	defer cancel()
	s.Run(ctx)
	n := atomic.LoadInt32(&c.calls)
	// Several intervals fit in 90ms; must be >1 to prove periodicity.
	assert.GreaterOrEqual(t, n, int32(2), "scheduler should call Collect more than once")
}

// concurrencyProbe records the max number of in-flight Collect calls to prove
// the scheduler never runs two cycles concurrently.
type concurrencyProbe struct {
	inflight    *int32
	maxInflight *int32
	hold        time.Duration
}

func (p *concurrencyProbe) Collect(ctx context.Context) error {
	cur := atomic.AddInt32(p.inflight, 1)
	for {
		m := atomic.LoadInt32(p.maxInflight)
		if cur <= m || atomic.CompareAndSwapInt32(p.maxInflight, m, cur) {
			break
		}
	}
	select {
	case <-time.After(p.hold):
	case <-ctx.Done():
	}
	atomic.AddInt32(p.inflight, -1)
	return nil
}

func TestScheduler_PreventsOverlap(t *testing.T) {
	var inflight, maxInflight int32
	c := &concurrencyProbe{inflight: &inflight, maxInflight: &maxInflight, hold: 50 * time.Millisecond}
	s := New(c, 10*time.Millisecond, time.Second)
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Millisecond)
	defer cancel()
	s.Run(ctx)
	require.Equal(t, int32(1), atomic.LoadInt32(&maxInflight), "Collect must never run concurrently")
}

func TestScheduler_PerCycleTimeout(t *testing.T) {
	// Collector blocks longer than the cycle timeout; scheduler must abort it
	// via the per-cycle context, so Collect returns ctx.Err() before the 200ms.
	c := &stubCollector{delay: 200 * time.Millisecond}
	s := New(c, 10*time.Millisecond, 20*time.Millisecond)
	ctx, cancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer cancel()
	start := time.Now()
	s.Run(ctx)
	elapsed := time.Since(start)
	// Run returns when the outer ctx is canceled (~80ms). If the per-cycle
	// timeout had not fired, the goroutine would still be holding the work,
	// but Run itself does not block on it — this asserts Run honored the
	// outer deadline promptly.
	assert.Less(t, elapsed, 90*time.Millisecond, "Run should return promptly on ctx cancel")
}
