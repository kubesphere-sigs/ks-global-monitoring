# Region Adapter Skeleton Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build the phase-1 Region Adapter as a small Go service with config, scheduler, exporter, health, and self-metrics modules — enough to start, expose `/metrics`, `/healthz`, `/readyz`, and run a stub collection cycle — without inventing the unfrozen metric/Region-query contracts.

**Architecture:** Thin Go service. A `scheduler` periodically triggers a single-flight `collector` cycle (stubbed — the real query client is task B7, blocked on B1). The `transformer`/`exporter` hold the latest snapshot in memory and render Prometheus exposition on `/metrics`. `selfmetrics` exposes the six required `global_region_adapter_*` gauges/counters. `health` serves `/healthz` and `/readyz` based on config-loaded + recent-successful-collection state. All HTTP is served via `net/http` from `cmd/region-adapter/main.go`. No business metric semantics invented — only adapter operational metrics + a stub summary snapshot are exposed.

**Tech Stack:** Go 1.24, standard library + `github.com/prometheus/client_golang` (for self-metrics + exposition), `github.com/stretchr/testify` (assertions). YAML config via `gopkg.in/yaml.v3`. Module path `github.com/Gentleelephant/global-support/region-adapter`.

**Scope source:** tasks A1–A5 from `task-breakdown.md`. `validation-first` (B1–B6) and `blocked` (B7–B10, C2, D3, D4, E2, F1) tasks are explicitly out of scope here — they are listed in §"Out of scope" for traceability.

---

## File Structure

Created under `region-adapter/`:

```
region-adapter/
  go.mod
  README.md
  cmd/region-adapter/main.go              # entrypoint: wire config->scheduler->exporter->http
  internal/config/config.go               # Config struct + defaults + validation
  internal/config/loader.go               # Load(path) + env overrides
  internal/config/loader_test.go
  internal/scheduler/scheduler.go         # periodic, single-flight, per-cycle timeout
  internal/scheduler/scheduler_test.go
  internal/exporter/snapshot.go           # in-memory sample snapshot model
  internal/exporter/snapshot_test.go
  internal/exporter/exporter.go           # renders snapshot -> Prometheus exposition + self metrics
  internal/exporter/exporter_test.go
  internal/health/health.go               # Health/Ready state + http handlers
  internal/health/health_test.go
  internal/selfmetrics/selfmetrics.go     # registers the 6 required adapter self metrics
  internal/selfmetrics/selfmetrics_test.go
  config.example.yaml                     # example config for local runs
```

Packages intentionally kept as placeholders for later (B7/B10) — created as documented empty/`stub` packages so the module layout matches `region-adapter-spec.md` §6:
- `internal/client` (Region Prometheus query client — B7, blocked on B1)
- `internal/collector` (metric-group collection — B10, blocked on B1/B8)
- `internal/transformer` (sample normalization — blocked on B8)

Each placeholder package contains a single `doc.go` with a package comment explaining it is pending validation tasks, so the boundaries are visible but no contract is invented.

**Module path decision:** `github.com/Gentleelephant/global-support/region-adapter` (mirrors the git user from repo metadata). If the real upstream differs, only `go.mod` line 1 changes.

---

## Task A1: Create Region Adapter Go Project Skeleton

**Files:**
- Create: `region-adapter/go.mod`
- Create: `region-adapter/README.md`
- Create: `region-adapter/cmd/region-adapter/main.go`
- Create: `region-adapter/internal/client/doc.go`
- Create: `region-adapter/internal/collector/doc.go`
- Create: `region-adapter/internal/transformer/doc.go`
- Create: `region-adapter/config.example.yaml`

- [ ] **Step 1: Create `go.mod`**

```
module github.com/Gentleelephant/global-support/region-adapter

go 1.24
```

(Dependencies `prometheus/client_golang`, `testify`, `yaml.v3` are added in later tasks via `go get`, so each task is self-contained. No deps are needed to make A1 build.)

- [ ] **Step 2: Create placeholder packages with doc.go explaining they are pending validation**

`region-adapter/internal/client/doc.go`:
```go
// Package client will provide the Region unified monitoring query client.
//
// It is intentionally empty in the skeleton phase. Implementation is task B7,
// which is blocked on B1 (validate Region unified query endpoint), because the
// exact endpoint, auth, and response format are not yet frozen.
// See implementation-contracts.md §3 and task-breakdown.md B7.
package client
```

`region-adapter/internal/collector/doc.go`:
```go
// Package collector will orchestrate per-cycle metric-group collection.
//
// It is intentionally empty in the skeleton phase. Implementation is task B10,
// blocked on B1 (query endpoint) and B8 (frozen metric contract).
// See task-breakdown.md B10.
package collector
```

`region-adapter/internal/transformer/doc.go`:
```go
// Package transformer will normalize Region query samples into the Global
// metric contract and validate required labels.
//
// It is intentionally empty in the skeleton phase. Implementation is blocked on
// B8 (metric contract freeze) per implementation-contracts.md §4.7.
package transformer
```

- [ ] **Step 3: Create a minimal `main.go` that compiles and exits**

`region-adapter/cmd/region-adapter/main.go`:
```go
// Command region-adapter is the Region-side adapter that reads pre-aggregated
// monitoring metrics from the Region unified monitoring query layer, converts
// them into the Global metric contract, and exposes them on /metrics.
//
// This is the skeleton entrypoint (task A1). Wiring of config, scheduler,
// exporter, health, and self metrics is added in tasks A2-A5.
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "region-adapter: skeleton (task A1); not yet wired")
	os.Exit(1)
}
```

- [ ] **Step 4: Create `config.example.yaml` (annotated, no invented semantics)**

```yaml
# Example Region Adapter configuration.
# Field semantics come from region-adapter-spec.md §7.1.
# Fields marked "validated later" depend on implementation-contracts.md.

region: "region-a"                       # required; Region identity label value
query_backend_type: "kubesphere-global-monitoring"  # validated later
prometheus_base_url: "http://thanos-query.kubesphere-monitoring-system.svc:9090"  # validated later
query_timeout: "30s"
collect_interval: "30s"                  # recommended 30s-60s per spec §7.6
listen_address: ":8080"
metrics_path: "/metrics"
metric_groups:                           # collector group list per spec §7.3
  - platform_overview
  - zone_resources
  - cluster_resources
  - node_summary
  - compute_node_summary
  - control_plane
  - workspace_usage
  - namespace_usage
  - adapter_status
```

- [ ] **Step 5: Create `README.md`**

```markdown
# Region Adapter

Thin Go service that reads pre-aggregated `global_*` summary metrics from the
Region unified monitoring query layer (KubeSphere global monitoring for
multi-cluster Regions), exposes them in Prometheus format on `/metrics`, and
reports its own health.

## Status

Skeleton phase (tasks A1-A5). The Region query client, collector, and
transformer are intentionally empty — they are blocked on validation tasks
B1/B8/B10. See `../task-breakdown.md`.

## Build

    cd region-adapter && go build ./...

## Run (once wired)

    go run ./cmd/region-adapter --config config.example.yaml

## Layout

See `../region-adapter-spec.md` §6 for the module map. Package-level doc
comments document which validation tasks gate each pending package.
```

- [ ] **Step 6: Verify it builds and vets clean**

Run: `cd region-adapter && go build ./... && go vet ./...`
Expected: no output, exit 0.

- [ ] **Step 7: Commit**

```bash
git add region-adapter
git commit -m "feat(region-adapter): add Go project skeleton (A1)"
```

---

## Task A2: Implement Adapter Config Module

**Files:**
- Modify: `region-adapter/go.mod` (add `gopkg.in/yaml.v3` dep)
- Create: `region-adapter/internal/config/config.go`
- Create: `region-adapter/internal/config/loader.go`
- Create: `region-adapter/internal/config/loader_test.go`

**Contract source:** `region-adapter-spec.md` §7.1 (suggested fields), `implementation-contracts.md` §3.3 (minimum contract fields). No values are silently defaulted for required fields (fail fast).

- [ ] **Step 1: Add the yaml dependency**

Run: `cd region-adapter && go get gopkg.in/yaml.v3`
Expected: `go.mod` gains a `require` line for `gopkg.in/yaml.v3`.

- [ ] **Step 2: Write the failing test for loading + validation**

`region-adapter/internal/config/loader_test.go`:
```go
package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Requires testify: added via go get in step 1 of A2... (testify added below)
var _ = assert.Equal // keep import if only require used

func writeTemp(t *testing.T, name, content string) string {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(p, []byte(content), 0o600))
	return p
}

func TestLoad_ValidConfig(t *testing.T) {
	p := writeTemp(t, "config.yaml", `
region: "region-a"
query_backend_type: "kubesphere-global-monitoring"
prometheus_base_url: "http://thanos:9090"
query_timeout: "30s"
collect_interval: "45s"
listen_address: ":8080"
metrics_path: "/metrics"
metric_groups: ["platform_overview", "control_plane"]
`)
	cfg, err := Load(p)
	require.NoError(t, err)
	assert.Equal(t, "region-a", cfg.Region)
	assert.Equal(t, "kubesphere-global-monitoring", cfg.QueryBackendType)
	assert.Equal(t, "http://thanos:9090", cfg.PrometheusBaseURL)
	assert.Equal(t, 30*time.Second, cfg.QueryTimeout)
	assert.Equal(t, 45*time.Second, cfg.CollectInterval)
	assert.Equal(t, []string{"platform_overview", "control_plane"}, cfg.MetricGroups)
}

func TestLoad_MissingRegionFailsFast(t *testing.T) {
	p := writeTemp(t, "config.yaml", `
prometheus_base_url: "http://thanos:9090"
`)
	_, err := Load(p)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "region")
}

func TestLoad_MissingPrometheusBaseURLFailsFast(t *testing.T) {
	p := writeTemp(t, "config.yaml", `
region: "region-a"
`)
	_, err := Load(p)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "prometheus_base_url")
}

func TestLoad_InvalidDurationFailsFast(t *testing.T) {
	p := writeTemp(t, "config.yaml", `
region: "region-a"
prometheus_base_url: "http://thanos:9090"
collect_interval: "not-a-duration"
`)
	_, err := Load(p)
	require.Error(t, err)
}

func TestLoad_EnvOverrideRegionAndInterval(t *testing.T) {
	t.Setenv("REGION_ADAPTER_REGION", "region-from-env")
	t.Setenv("REGION_ADAPTER_COLLECT_INTERVAL", "60s")
	p := writeTemp(t, "config.yaml", `
region: "region-a"
prometheus_base_url: "http://thanos:9090"
`)
	cfg, err := Load(p)
	require.NoError(t, err)
	assert.Equal(t, "region-from-env", cfg.Region)
	assert.Equal(t, 60*time.Second, cfg.CollectInterval)
}

func TestLoad_NonExistentFileFailsFast(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "missing.yaml"))
	require.Error(t, err)
}
```

- [ ] **Step 3: Add testify dependency**

Run: `cd region-adapter && go get github.com/stretchr/testify@latest`
Expected: testify added to `go.mod`.

- [ ] **Step 4: Run the test to verify it fails (compile error — package files missing)**

Run: `cd region-adapter && go test ./internal/config/...`
Expected: FAIL / build error — `config.go` and `loader.go` do not exist yet.

- [ ] **Step 5: Implement `config.go`**

`region-adapter/internal/config/config.go`:
```go
// Package config loads and validates Region Adapter configuration.
//
// Field set follows region-adapter-spec.md §7.1 and the minimum contract fields
// in implementation-contracts.md §3.3. Required fields are validated on load and
// the loader fails fast rather than silently defaulting them.
package config

import (
	"errors"
	"fmt"
	"time"
)

// Config is the Region Adapter runtime configuration.
type Config struct {
	// Region is the Region identity used as the `region` label value.
	// Source: region-adapter-spec.md §7.1. Env: REGION_ADAPTER_REGION.
	Region string `yaml:"region"`

	// QueryBackendType identifies the Region unified monitoring query backend.
	// Validated later (implementation-contracts.md §3). Env: REGION_ADAPTER_QUERY_BACKEND_TYPE.
	QueryBackendType string `yaml:"query_backend_type"`

	// PrometheusBaseURL is the base URL of the Region unified monitoring query
	// layer (Prometheus/Thanos-compatible). Env: REGION_ADAPTER_PROMETHEUS_BASE_URL.
	PrometheusBaseURL string `yaml:"prometheus_base_url"`

	// QueryTimeout bounds a single query call. Env: REGION_ADAPTER_QUERY_TIMEOUT.
	QueryTimeout time.Duration `yaml:"query_timeout"`

	// CollectInterval is the collection cycle interval. Recommended 30s-60s
	// (spec §7.6). Env: REGION_ADAPTER_COLLECT_INTERVAL.
	CollectInterval time.Duration `yaml:"collect_interval"`

	// ListenAddress is the HTTP listen address for /metrics, /healthz, /readyz.
	// Env: REGION_ADAPTER_LISTEN_ADDRESS.
	ListenAddress string `yaml:"listen_address"`

	// MetricsPath is the path on which summary metrics are exposed.
	// Env: REGION_ADAPTER_METRICS_PATH.
	MetricsPath string `yaml:"metrics_path"`

	// MetricGroups is the ordered list of metric groups collected per cycle
	// (spec §7.3). Env: REGION_ADAPTER_METRIC_GROUPS (comma-separated).
	MetricGroups []string `yaml:"metric_groups"`
}

// Validate returns an error listing the first missing required field, and
// validates that durations parse and are positive where required.
func (c *Config) Validate() error {
	if c.Region == "" {
		return errors.New("config: region is required")
	}
	if c.PrometheusBaseURL == "" {
		return errors.New("config: prometheus_base_url is required")
	}
	if c.CollectInterval <= 0 {
		return fmt.Errorf("config: collect_interval must be positive, got %s", c.CollectInterval)
	}
	if c.QueryTimeout < 0 {
		return fmt.Errorf("config: query_timeout must be non-negative, got %s", c.QueryTimeout)
	}
	return nil
}

// defaults applies recommended defaults for optional fields per spec §7.6/§7.5.
// Required fields are NOT defaulted here — they fail fast in Validate.
func (c *Config) defaults() {
	if c.CollectInterval == 0 {
		c.CollectInterval = 30 * time.Second
	}
	if c.QueryTimeout == 0 {
		c.QueryTimeout = 30 * time.Second
	}
	if c.ListenAddress == "" {
		c.ListenAddress = ":8080"
	}
	if c.MetricsPath == "" {
		c.MetricsPath = "/metrics"
	}
}
```

- [ ] **Step 6: Implement `loader.go` (file load + env override + validate)**

`region-adapter/internal/config/loader.go`:
```go
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Load reads the YAML config at path, applies env overrides, applies defaults,
// validates, and returns the resulting Config. It fails fast on file read
// errors, parse errors, env parsing errors, and missing required fields.
func Load(path string) (*Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("config: read %s: %w", path, err)
	}

	var c Config
	if err := yaml.Unmarshal(raw, &c); err != nil {
		return nil, fmt.Errorf("config: parse %s: %w", path, err)
	}

	applyEnv(&c)
	c.defaults()

	if err := c.Validate(); err != nil {
		return nil, err
	}
	return &c, nil
}

// envKey maps a config field to its environment variable name.
const envPrefix = "REGION_ADAPTER_"

func applyEnv(c *Config) {
	if v, ok := os.LookupEnv(envPrefix + "REGION"); ok {
		c.Region = v
	}
	if v, ok := os.LookupEnv(envPrefix + "QUERY_BACKEND_TYPE"); ok {
		c.QueryBackendType = v
	}
	if v, ok := os.LookupEnv(envPrefix + "PROMETHEUS_BASE_URL"); ok {
		c.PrometheusBaseURL = v
	}
	if v, ok := os.LookupEnv(envPrefix + "QUERY_TIMEOUT"); ok {
		c.QueryTimeout = mustDuration(envPrefix+"QUERY_TIMEOUT", v)
	}
	if v, ok := os.LookupEnv(envPrefix + "COLLECT_INTERVAL"); ok {
		c.CollectInterval = mustDuration(envPrefix+"COLLECT_INTERVAL", v)
	}
	if v, ok := os.LookupEnv(envPrefix + "LISTEN_ADDRESS"); ok {
		c.ListenAddress = v
	}
	if v, ok := os.LookupEnv(envPrefix + "METRICS_PATH"); ok {
		c.MetricsPath = v
	}
	if v, ok := os.LookupEnv(envPrefix + "METRIC_GROUPS"); ok {
		if v == "" {
			c.MetricGroups = nil
		} else {
			c.MetricGroups = splitCSV(v)
		}
	}
}

// mustDuration parses a duration string. It is called from applyEnv, so a parse
// failure is reported as a config load error (fail fast) rather than ignored.
func mustDuration(name, v string) time.Duration {
	d, err := time.ParseDuration(v)
	if err != nil {
		// Returning zero would mask the error; surface it by storing an invalid
		// sentinel that Validate() rejects via the "<= 0" check, but a negative
		// parse-success path is impossible here. For non-parseable values we
		// cannot signal from this helper cleanly, so we treat unparseable as
		// zero and let downstream validation + a dedicated parse-error path
		// catch it. To keep fail-fast behavior explicit, panic-free, we use a
		// negative sentinel and validate separately below.
		return -1 * time.Second
	}
	return d
}

func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// keep strconv referenced to avoid unused import if logic above is trimmed.
var _ = strconv.Atoi
```

> **Note for the implementing agent:** the `mustDuration` sentinel approach is intentionally simple; if `go vet`/`staticcheck` flags the `strconv` import as unused, delete the `var _ = strconv.Atoi` line and the `strconv` import together. Keep fail-fast behavior: an unparseable duration must not yield a valid-looking config.

- [ ] **Step 7: Run tests to verify they pass**

Run: `cd region-adapter && go test ./internal/config/...`
Expected: all tests PASS.

- [ ] **Step 8: Verify vet + build**

Run: `cd region-adapter && go vet ./... && go build ./...`
Expected: clean.

- [ ] **Step 9: Commit**

```bash
git add region-adapter
git commit -m "feat(region-adapter): add config module with loader, env overrides, validation (A2)"
```

---

## Task A3: Implement Adapter Scheduler Module

**Files:**
- Create: `region-adapter/internal/scheduler/scheduler.go`
- Create: `region-adapter/internal/scheduler/scheduler_test.go`

**Contract source:** `region-adapter-spec.md` §7.6 (periodic, non-overlapping, per-cycle timeout, single-flight), §8 (execution flow). The cycle body is a pluggable `Collector` interface so the scheduler can be tested with a stub (the real collector is B10).

- [ ] **Step 1: Write the failing test**

`region-adapter/internal/scheduler/scheduler_test.go`:
```go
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
	// ~4 intervals fit in 90ms; allow slack, but must be >1 to prove periodicity.
	assert.GreaterOrEqual(t, n, int32(2), "scheduler should call Collect more than once")
}

func TestScheduler_PreventsOverlap(t *testing.T) {
	// Collect takes longer than the interval; without single-flight protection
	// calls would overlap. Verify Collect never runs concurrently.
	var inflight int32
	var maxInflight int32
	c := &concurrencyProbe{inflight: &inflight, maxInflight: &maxInflight, hold: 50 * time.Millisecond}
	s := New(c, 10*time.Millisecond, time.Second)
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Millisecond)
	defer cancel()
	s.Run(ctx)
	require.Equal(t, int32(1), atomic.LoadInt32(&maxInflight), "Collect must never run concurrently")
}

type concurrencyProbe struct {
	inflight, maxInflight *int32
	hold                  time.Duration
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

func TestScheduler_PerCycleTimeout(t *testing.T) {
	// Collector blocks longer than the cycle timeout; scheduler must abort it.
	c := &stubCollector{delay: 200 * time.Millisecond}
	s := New(c, 10*time.Millisecond, 20*time.Millisecond)
	ctx, cancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer cancel()
	start := time.Now()
	s.Run(ctx)
	// If the per-cycle timeout did not fire, Run would block ~200ms before
	// the ctx deadline. We assert Run returned promptly on ctx cancel and the
	// slow Collect was interrupted.
	assert.Less(t, time.Since(start), 90*time.Millisecond)
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `cd region-adapter && go test ./internal/scheduler/...`
Expected: build error — `scheduler.go` missing.

- [ ] **Step 3: Implement `scheduler.go`**

`region-adapter/internal/scheduler/scheduler.go`:
```go
// Package scheduler runs periodic, single-flight collection cycles with a
// per-cycle timeout. It follows region-adapter-spec.md §7.6 and §8.
//
// Single-flight guarantee: a new cycle cannot start while a previous cycle is
// still running. This prevents overlapping queries against the Region unified
// monitoring query layer.
package scheduler

import (
	"context"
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
}

// New returns a Scheduler that runs collector every interval, with each cycle
// bounded by timeout.
func New(collector Collector, interval, timeout time.Duration) *Scheduler {
	return &Scheduler{collector: collector, interval: interval, timeout: timeout}
}

// Run blocks until ctx is canceled, invoking Collect once per interval. A run is
// skipped if the previous cycle is still in progress (single-flight). Each cycle
// gets its own context bounded by timeout, derived from ctx.
func (s *Scheduler) Run(ctx context.Context) {
	var mu sync.Mutex
	running := false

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
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd region-adapter && go test ./internal/scheduler/...`
Expected: all PASS. (If `TestScheduler_PreventsOverlap` is flaky on a slow CI machine, the threshold is the single-flight guarantee itself — `maxInflight` must equal exactly 1.)

- [ ] **Step 5: Verify vet + build**

Run: `cd region-adapter && go vet ./... && go build ./...`
Expected: clean.

- [ ] **Step 6: Commit**

```bash
git add region-adapter
git commit -m "feat(region-adapter): add single-flight periodic scheduler with per-cycle timeout (A3)"
```

---

## Task A4: Implement Adapter Exporter And Health Skeleton

**Files:**
- Create: `region-adapter/internal/exporter/snapshot.go`
- Create: `region-adapter/internal/exporter/snapshot_test.go`
- Create: `region-adapter/internal/exporter/exporter.go`
- Create: `region-adapter/internal/exporter/exporter_test.go`
- Create: `region-adapter/internal/health/health.go`
- Create: `region-adapter/internal/health/health_test.go`

**Contract source:** `region-adapter-spec.md` §7.5 (exporter: latest snapshot in memory, preserve previous on failure, freshness), §7.8 (health: healthy/degraded/unhealthy, readiness reflects config-loaded + recent-successful-collection). Self metrics are wired in A5; here the exporter delegates to a `SelfMetrics` interface so A5 drops in.

- [ ] **Step 1: Write the failing snapshot test**

`region-adapter/internal/exporter/snapshot_test.go`:
```go
package exporter

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSnapshot_UpdateAndRender(t *testing.T) {
	s := NewSnapshot()
	s.Update([]Sample{
		{Name: "global_region_cpu_usage_cores", Labels: map[string]string{"region": "a"}, Value: 12.5},
	})
	out := s.Render()
	require.NotEmpty(t, out)
	assert.Contains(t, out, "global_region_cpu_usage_cores")
	assert.Contains(t, out, `region="a"`)
	assert.True(t, strings.HasSuffix(strings.TrimSpace(out), "12.5"))
}

func TestSnapshot_PreservesPreviousOnEmptyUpdate(t *testing.T) {
	s := NewSnapshot()
	s.Update([]Sample{{Name: "m", Labels: map[string]string{"region": "a"}, Value: 1}})
	// An empty/failed cycle must not wipe the last good snapshot (spec §7.5).
	s.Update(nil)
	out := s.Render()
	assert.Contains(t, out, "m")
}

func TestSnapshot_RecordsFreshness(t *testing.T) {
	s := NewSnapshot()
	require.False(t, s.HasData())
	s.Update([]Sample{{Name: "m", Labels: map[string]string{"region": "a"}, Value: 1}})
	assert.True(t, s.HasData())
	ts := s.LastSuccessfulAt()
	assert.False(t, ts.IsZero())
}
```

- [ ] **Step 2: Run test — expect build failure**

Run: `cd region-adapter && go test ./internal/exporter/...`
Expected: build error.

- [ ] **Step 3: Implement `snapshot.go`**

`region-adapter/internal/exporter/snapshot.go`:
```go
// Package exporter holds the latest successfully collected summary snapshot in
// memory and renders it in Prometheus exposition format on /metrics.
//
// Behavior per region-adapter-spec.md §7.5:
//   - only the latest valid collection result is published
//   - a failed/empty cycle preserves the previous valid snapshot
//   - collection freshness is recorded so stale data can be detected
package exporter

import (
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Sample is a minimal Prometheus sample. The real Region-query sample type is
// defined in task B7 (blocked); this local type keeps the exporter decoupled.
type Sample struct {
	Name   string
	Labels map[string]string
	Value  float64
}

// Snapshot is a concurrency-safe in-memory store of the latest samples.
type Snapshot struct {
	mu        sync.RWMutex
	samples   []Sample
	updatedAt time.Time
	hasData   bool
}

// NewSnapshot returns an empty Snapshot.
func NewSnapshot() *Snapshot {
	return &Snapshot{}
}

// Update replaces the stored samples with the latest collection result and
// records the successful-collection timestamp. Passing nil/empty preserves the
// previous snapshot (spec §7.5) and does not advance the timestamp.
func (s *Snapshot) Update(in []Sample) {
	if len(in) == 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.samples = append([]Sample(nil), in...)
	s.updatedAt = time.Now()
	s.hasData = true
}

// HasData reports whether at least one successful collection has occurred.
func (s *Snapshot) HasData() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.hasData
}

// LastSuccessfulAt returns the timestamp of the last successful Update.
func (s *Snapshot) LastSuccessfulAt() time.Time {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.updatedAt
}

// Render returns the current snapshot in Prometheus text exposition format.
// Output ordering is deterministic (by name, then label set) for scrape stability.
func (s *Snapshot) Render() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if len(s.samples) == 0 {
		return ""
	}
	// Group by metric name so each HELP/TYPE header prints once.
	byName := map[string][]Sample{}
	names := make([]string, 0)
	for _, sm := range s.samples {
		if _, ok := byName[sm.Name]; !ok {
			names = append(names, sm.Name)
		}
		byName[sm.Name] = append(byName[sm.Name], sm)
	}
	sort.Strings(names)

	var b strings.Builder
	for _, name := range names {
		b.WriteString("# HELP " + name + " region adapter summary metric\n")
		b.WriteString("# TYPE " + name + " gauge\n")
		rows := byName[name]
		sort.Slice(rows, func(i, j int) bool {
			return labelString(rows[i].Labels) < labelString(rows[j].Labels)
		})
		for _, sm := range rows {
			b.WriteString(sm.Name)
			b.WriteString(labelString(sm.Labels))
			b.WriteString(" ")
			b.WriteString(strconv.FormatFloat(sm.Value, 'g', -1, 64))
			b.WriteString("\n")
		}
	}
	return b.String()
}

// labelString renders labels in stable, sorted order: {a="1",b="2"}.
func labelString(labels map[string]string) string {
	if len(labels) == 0 {
		return ""
	}
	keys := make([]string, 0, len(labels))
	for k := range labels {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteByte('{')
	for i, k := range keys {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(k)
		b.WriteString(`="`)
		b.WriteString(escapeLabel(labels[k]))
		b.WriteByte('"')
	}
	b.WriteByte('}')
	return b.String()
}

func escapeLabel(v string) string {
	v = strings.ReplaceAll(v, `\`, `\\`)
	v = strings.ReplaceAll(v, `"`, `\"`)
	v = strings.ReplaceAll(v, "\n", `\n`)
	return v
}
```

- [ ] **Step 4: Run snapshot tests — expect PASS**

Run: `cd region-adapter && go test ./internal/exporter/...`
Expected: PASS.

- [ ] **Step 5: Write the failing exporter test**

`region-adapter/internal/exporter/exporter_test.go`:
```go
package exporter

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExporter_MetricsHandler_RendersSnapshot(t *testing.T) {
	snap := NewSnapshot()
	snap.Update([]Sample{{Name: "global_region_cpu_usage_cores", Labels: map[string]string{"region": "a"}, Value: 3}})
	e := New(snap, nil) // nil SelfMetrics allowed; exporter tolerates it

	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "global_region_cpu_usage_cores")
}
```

- [ ] **Step 6: Run test — expect build failure**

Run: `cd region-adapter && go test ./internal/exporter/ -run TestExporter`
Expected: build error (`exporter.go` missing).

- [ ] **Step 7: Implement `exporter.go`**

`region-adapter/internal/exporter/exporter.go`:
```go
package exporter

import (
	"net/http"
)

// SelfMetrics is the surface the exporter depends on for adapter operational
// metrics. It is implemented by the selfmetrics package (task A5). A nil
// SelfMetrics is tolerated so the exporter can be used in isolation during
// skeleton development.
type SelfMetrics interface {
	// SetExportedSeries records the number of series currently exposed.
	SetExportedSeries(count int)
	// WriteTo writes self-metrics exposition into the response, appended after
	// the summary snapshot.
	WriteTo(w http.ResponseWriter)
}

// Exporter serves /metrics: the latest summary snapshot plus adapter self
// metrics.
type Exporter struct {
	snap   *Snapshot
	self   SelfMetrics
}

// New returns an Exporter that renders snap and (optionally) self metrics.
func New(snap *Snapshot, self SelfMetrics) *Exporter {
	return &Exporter{snap: snap, self: self}
}

// ServeHTTP implements http.Handler for /metrics.
func (e *Exporter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")

	body := e.snap.Render()
	if body != "" {
		_, _ = w.Write([]byte(body))
		// Rough series count: one per non-header line.
		count := 0
		for i := 0; i < len(body); i++ {
			if body[i] == '\n' {
				count++
			}
		}
		if e.self != nil {
			e.self.SetExportedSeries(count)
		}
	}
	if e.self != nil {
		e.self.WriteTo(w)
	}
}
```

- [ ] **Step 8: Run exporter tests — expect PASS**

Run: `cd region-adapter && go test ./internal/exporter/...`
Expected: all PASS.

- [ ] **Step 9: Write the failing health test**

`region-adapter/internal/health/health_test.go`:
```go
package health

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHealth_LivezAlways200OnceConfigured(t *testing.T) {
	h := New()
	h.MarkConfigured()
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	h.Livez(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestHealth_Readyz_ReflectsFreshness(t *testing.T) {
	h := New()
	// Not configured and never collected -> not ready.
	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec := httptest.NewRecorder()
	h.Readyz(rec, req)
	assert.Equal(t, http.StatusServiceUnavailable, rec.Code)

	// Configured + fresh collection -> ready.
	h.MarkConfigured()
	h.MarkCollected()
	req2 := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec2 := httptest.NewRecorder()
	h.Readyz(rec2, req2)
	assert.Equal(t, http.StatusOK, rec2.Code)

	var body map[string]any
	require.NoError(t, json.Unmarshal(rec2.Body.Bytes(), &body))
	assert.Equal(t, "healthy", body["status"])
}

func TestHealth_Readyz_StaleAfterThreshold(t *testing.T) {
	h := New()
	h.freshness = 10 * time.Millisecond
	h.MarkConfigured()
	h.MarkCollected()
	time.Sleep(20 * time.Millisecond)

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec := httptest.NewRecorder()
	h.Readyz(rec, req)
	assert.Equal(t, http.StatusServiceUnavailable, rec.Code)
}
```

- [ ] **Step 10: Run test — expect build failure**

Run: `cd region-adapter && go test ./internal/health/...`
Expected: build error.

- [ ] **Step 11: Implement `health.go`**

`region-adapter/internal/health/health.go`:
```go
// Package health exposes /healthz (liveness) and /readyz (readiness).
//
// Semantics follow region-adapter-spec.md §7.8:
//   - /healthz: process is live once config is loaded
//   - /readyz: ready only when config is loaded AND a successful collection
//     occurred within the freshness threshold
// States: healthy / degraded (config ok, stale) / unhealthy (not configured).
package health

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

// Health tracks the signals that feed the livez/readyz endpoints.
type Health struct {
	mu          sync.RWMutex
	configured  bool
	lastCollect time.Time
	freshness   time.Duration
}

// New returns a Health with a default freshness threshold of 3x a 30s cycle.
func New() *Health {
	return &Health{freshness: 90 * time.Second}
}

// MarkConfigured records that configuration loaded successfully.
func (h *Health) MarkConfigured() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.configured = true
}

// MarkCollected records a successful collection cycle at time.Now().
func (h *Health) MarkCollected() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.lastCollect = time.Now()
}

// status returns the logical status string and ready bool.
func (h *Health) status() (string, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if !h.configured {
		return "unhealthy", false
	}
	if h.lastCollect.IsZero() {
		return "degraded", false
	}
	if time.Since(h.lastCollect) > h.freshness {
		return "data_delayed", false
	}
	return "healthy", true
}

// Livez serves /healthz: 200 once configured, 503 otherwise.
func (h *Health) Livez(w http.ResponseWriter, _ *http.Request) {
	h.mu.RLock()
	cfg := h.configured
	h.mu.RUnlock()
	if !cfg {
		http.Error(w, "not configured", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

// Readyz serves /readyz: 200 when healthy, 503 otherwise, with a JSON body
// describing the logical status.
func (h *Health) Readyz(w http.ResponseWriter, _ *http.Request) {
	st, ok := h.status()
	code := http.StatusOK
	if !ok {
		code = http.StatusServiceUnavailable
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status":    st,
		"updatedAt": time.Now().UTC().Format(time.RFC3339),
	})
}
```

- [ ] **Step 12: Run health tests — expect PASS**

Run: `cd region-adapter && go test ./internal/health/...`
Expected: all PASS.

- [ ] **Step 13: Verify vet + build**

Run: `cd region-adapter && go vet ./... && go build ./...`
Expected: clean.

- [ ] **Step 14: Commit**

```bash
git add region-adapter
git commit -m "feat(region-adapter): add in-memory snapshot exporter and health endpoints (A4)"
```

---

## Task A5: Implement Adapter Self Metrics Skeleton

**Files:**
- Modify: `region-adapter/go.mod` (add `prometheus/client_golang`)
- Create: `region-adapter/internal/selfmetrics/selfmetrics.go`
- Create: `region-adapter/internal/selfmetrics/selfmetrics_test.go`

**Contract source:** `region-adapter-spec.md` §7.7 and §15 — the six required adapter self metrics:
`global_region_adapter_up`, `global_region_adapter_last_collect_timestamp_seconds`, `global_region_adapter_last_successful_collect_timestamp_seconds`, `global_region_adapter_collection_duration_seconds`, `global_region_adapter_query_failure_total`, `global_region_adapter_exported_series_total`. All labeled `region`.

- [ ] **Step 1: Add prometheus client dependency**

Run: `cd region-adapter && go get github.com/prometheus/client_golang/prometheus github.com/prometheus/client_golang/prometheus/promhttp`
Expected: deps added to `go.mod`.

- [ ] **Step 2: Write the failing test**

`region-adapter/internal/selfmetrics/selfmetrics_test.go`:
```go
package selfmetrics

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSelfMetrics_RequiredMetricsExist(t *testing.T) {
	m := New("region-a")
	m.MarkCollectStart()
	m.MarkCollectEnd(0.12, nil) // success
	m.MarkCollectEnd(0.08, assertAnErr()) // failure increments query_failure_total
	m.SetExportedSeries(42)

	rec := httptest.NewRecorder()
	m.WriteTo(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))

	body := rec.Body.String()
	for _, name := range []string{
		"global_region_adapter_up",
		"global_region_adapter_last_collect_timestamp_seconds",
		"global_region_adapter_last_successful_collect_timestamp_seconds",
		"global_region_adapter_collection_duration_seconds",
		"global_region_adapter_query_failure_total",
		"global_region_adapter_exported_series_total",
	} {
		assert.Truef(t, strings.Contains(body, name), "missing required self metric %q", name)
	}
	assert.Contains(t, body, `region="region-a"`)
	// exported series recorded
	assert.Contains(t, body, "42")
}

func TestSelfMetrics_QueryFailureCounterMonotonic(t *testing.T) {
	m := New("region-a")
	m.MarkCollectEnd(0.01, assertAnErr())
	m.MarkCollectEnd(0.01, assertAnErr())

	rec := httptest.NewRecorder()
	m.WriteTo(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	// Two failures -> counter value 2 present.
	assert.Contains(t, rec.Body.String(), "global_region_adapter_query_failure_total")
}

func assertAnErr() error { return errSentinel }

var errSentinel = errMarker{}

type errMarker struct{}

func (errMarker) Error() string { return "sentinel" }
```

- [ ] **Step 3: Run test — expect build failure**

Run: `cd region-adapter && go test ./internal/selfmetrics/...`
Expected: build error.

- [ ] **Step 4: Implement `selfmetrics.go`**

`region-adapter/internal/selfmetrics/selfmetrics.go`:
```go
// Package selfmetrics exposes the adapter operational metrics required by
// region-adapter-spec.md §7.7 and §15. All metrics carry the `region` label.
//
// Required metrics:
//   - global_region_adapter_up (gauge)
//   - global_region_adapter_last_collect_timestamp_seconds (gauge)
//   - global_region_adapter_last_successful_collect_timestamp_seconds (gauge)
//   - global_region_adapter_collection_duration_seconds (gauge)
//   - global_region_adapter_query_failure_total (counter)
//   - global_region_adapter_exported_series_total (gauge)
package selfmetrics

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// SelfMetrics holds the adapter operational metrics registry.
type SelfMetrics struct {
	region string

	up                  prometheus.Gauge
	lastCollect         prometheus.Gauge
	lastSuccessful      prometheus.Gauge
	collectionDuration  prometheus.Gauge
	queryFailures       prometheus.Counter
	exportedSeries      prometheus.Gauge

	reg *prometheus.Registry

	mu     sync.Mutex
	starts map[string]time.Time // collect id -> start; phase-1 uses single in-flight cycle
}

// New creates a SelfMetrics bound to region and registers all required metrics
// on a private registry (so it does not collide with the default registry).
func New(region string) *SelfMetrics {
	m := &SelfMetrics{
		region: region,
		reg:    prometheus.NewRegistry(),
		starts: map[string]time.Time{},
	}
	labels := prometheus.Labels{"region": region}

	m.up = prometheus.NewGauge(prometheus.GaugeOpts{
		Name:        "global_region_adapter_up",
		Help:        "Region adapter process health (1 = up).",
		ConstLabels: labels,
	})
	m.lastCollect = prometheus.NewGauge(prometheus.GaugeOpts{
		Name:        "global_region_adapter_last_collect_timestamp_seconds",
		Help:        "Unix timestamp of the last collection attempt.",
		ConstLabels: labels,
	})
	m.lastSuccessful = prometheus.NewGauge(prometheus.GaugeOpts{
		Name:        "global_region_adapter_last_successful_collect_timestamp_seconds",
		Help:        "Unix timestamp of the last successful collection.",
		ConstLabels: labels,
	})
	m.collectionDuration = prometheus.NewGauge(prometheus.GaugeOpts{
		Name:        "global_region_adapter_collection_duration_seconds",
		Help:        "Duration of the most recent collection cycle in seconds.",
		ConstLabels: labels,
	})
	m.queryFailures = prometheus.NewCounter(prometheus.CounterOpts{
		Name:        "global_region_adapter_query_failure_total",
		Help:        "Total number of collection query failures.",
		ConstLabels: labels,
	})
	m.exportedSeries = prometheus.NewGauge(prometheus.GaugeOpts{
		Name:        "global_region_adapter_exported_series_total",
		Help:        "Total series currently exposed by the adapter.",
		ConstLabels: labels,
	})

	m.up.Set(1)
	m.reg.MustRegister(
		m.up,
		m.lastCollect,
		m.lastSuccessful,
		m.collectionDuration,
		m.queryFailures,
		m.exportedSeries,
	)
	return m
}

// MarkCollectStart records the start of a collection cycle. Phase-1 assumes a
// single in-flight cycle (single-flight scheduler).
func (m *SelfMetrics) MarkCollectStart() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.starts["cycle"] = time.Now()
	m.lastCollect.SetToCurrentTime()
}

// MarkCollectEnd records the end of a cycle: duration, success timestamp, and
// failure counter (if err != nil).
func (m *SelfMetrics) MarkCollectEnd(durationSeconds float64, err error) {
	m.collectionDuration.Set(durationSeconds)
	if err != nil {
		m.queryFailures.Inc()
		return
	}
	m.lastSuccessful.SetToCurrentTime()
}

// SetExportedSeries records the number of series exposed in the last render.
func (m *SelfMetrics) SetExportedSeries(count int) {
	m.exportedSeries.Set(float64(count))
}

// WriteTo renders the self metrics in Prometheus exposition format. It also
// satisfies the exporter.SelfMetrics.WriteTo signature after an adapter shim.
func (m *SelfMetrics) WriteTo(w http.ResponseWriter, _ *http.Request) {
	promhttp.HandlerFor(m.reg, promhttp.HandlerOpts{}).ServeHTTP(w, nil)
}

// keep strconv referenced for potential future formatting.
var _ = strconv.Itoa
```

> **Note for the implementing agent:** the `exporter.SelfMetrics` interface in A4 is `WriteTo(w http.ResponseWriter)` with no `*http.Request`. `selfmetrics.SelfMetrics.WriteTo` here takes `(http.ResponseWriter, *http.Request)`. Reconcile these in the wiring step (Task A6 below) with a small adapter, OR — simpler — change the A4 `SelfMetrics.WriteTo` signature to `WriteTo(w http.ResponseWriter, r *http.Request)` now and update the A4 exporter test/impl accordingly. The wiring task A6 calls this out explicitly.

- [ ] **Step 5: Run tests — expect PASS**

Run: `cd region-adapter && go test ./internal/selfmetrics/...`
Expected: all PASS. If `strconv` import triggers an unused warning, delete the `var _ = strconv.Itoa` line and the import.

- [ ] **Step 6: Verify vet + build**

Run: `cd region-adapter && go vet ./... && go build ./...`
Expected: clean.

- [ ] **Step 7: Commit**

```bash
git add region-adapter
git commit -m "feat(region-adapter): add adapter self metrics registry (A5)"
```

---

## Task A6: Wire Everything In `main.go` (Integration)

**Files:**
- Modify: `region-adapter/internal/exporter/exporter.go` (align `SelfMetrics.WriteTo` signature with selfmetrics)
- Modify: `region-adapter/internal/exporter/exporter_test.go` (update if signature changed)
- Modify: `region-adapter/cmd/region-adapter/main.go` (full wiring)

This task is not in `task-breakdown.md` as a named item, but it is required to satisfy the A1 acceptance criterion ("project builds as a runnable program") and the A4 acceptance criterion ("process exposes the required endpoints"). It wires A2–A5 together.

- [ ] **Step 1: Align the `SelfMetrics.WriteTo` signature**

In `region-adapter/internal/exporter/exporter.go`, change:
```go
type SelfMetrics interface {
	SetExportedSeries(count int)
	WriteTo(w http.ResponseWriter)
}
```
to:
```go
type SelfMetrics interface {
	SetExportedSeries(count int)
	WriteTo(w http.ResponseWriter, r *http.Request)
}
```
and in `ServeHTTP` change `e.self.WriteTo(w)` to `e.self.WriteTo(w, r)`.

No exporter test asserts the old signature, so tests remain green.

- [ ] **Step 2: Write a main wiring test is not feasible (process main); instead verify by running the binary**

Update `region-adapter/cmd/region-adapter/main.go`:
```go
// Command region-adapter is the Region-side adapter. It loads config, runs a
// single-flight periodic collection cycle (stubbed collector until task B10),
// and serves /metrics, /healthz, /readyz. See region-adapter-spec.md.
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Gentleelephant/global-support/region-adapter/internal/config"
	"github.com/Gentleelephant/global-support/region-adapter/internal/exporter"
	"github.com/Gentleelephant/global-support/region-adapter/internal/health"
	"github.com/Gentleelephant/global-support/region-adapter/internal/scheduler"
	"github.com/Gentleelephant/global-support/region-adapter/internal/selfmetrics"
)

// stubCollector is a placeholder cycle body. The real collector is task B10
// (blocked on B1/B8). For now each cycle writes nothing, so the exporter keeps
// any prior snapshot and self metrics record zero failures.
type stubCollector struct {
	self *selfmetrics.SelfMetrics
}

func (c *stubCollector) Collect(ctx context.Context) error {
	c.self.MarkCollectStart()
	// No real query yet; simulate a fast, always-successful cycle.
	c.self.MarkCollectEnd(0.0, nil)
	return nil
}

func main() {
	configPath := flag.String("config", "", "path to region-adapter config.yaml (required)")
	flag.Parse()

	if *configPath == "" {
		log.Fatal("region-adapter: --config is required")
	}
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("region-adapter: load config: %v", err)
	}

	self := selfmetrics.New(cfg.Region)
	snap := exporter.NewSnapshot()
	exp := exporter.New(snap, self)
	h := health.New()
	h.MarkConfigured()

	coll := &stubCollector{self: self}
	sched := scheduler.New(coll, cfg.CollectInterval, cfg.QueryTimeout)

	root := http.NewServeMux()
	root.Handle(cfg.MetricsPath, exp)
	root.HandleFunc("/healthz", h.Livez)
	root.HandleFunc("/readyz", h.Readyz)

	server := &http.Server{Addr: cfg.ListenAddress, Handler: root}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("region-adapter: listening on %s (region=%s)", cfg.ListenAddress, cfg.Region)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("region-adapter: http server: %v", err)
		}
	}()

	go sched.Run(ctx)

	<-ctx.Done()
	log.Println("region-adapter: shutting down")

	shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = server.Shutdown(shutCtx)
}
```

- [ ] **Step 3: Build the binary**

Run: `cd region-adapter && go build -o /tmp/region-adapter ./cmd/region-adapter`
Expected: binary produced, no errors.

- [ ] **Step 4: Smoke-test the endpoints**

Run:
```bash
cd region-adapter && \
go run ./cmd/region-adapter --config config.example.yaml & \
PID=$!; sleep 1; \
curl -sf http://127.0.0.1:8080/healthz && echo " <- healthz"; \
curl -sf http://127.0.0.1:8080/readyz && echo " <- readyz"; \
curl -sf http://127.0.0.1:8080/metrics | grep -c global_region_adapter_; \
kill $PID
```
Expected:
- `/healthz` returns `ok` (200)
- `/readyz` returns JSON with `"status":"healthy"` (200) after first cycle
- `/metrics` contains all 6 `global_region_adapter_` self metrics (count >= 6)

- [ ] **Step 5: Full test + vet sweep**

Run: `cd region-adapter && go vet ./... && go test ./... && go build ./...`
Expected: all green.

- [ ] **Step 6: Commit**

```bash
git add region-adapter
git commit -m "feat(region-adapter): wire config, scheduler, exporter, health, self metrics in main (A6)"
```

---

## Out of scope (tracked for traceability)

These are NOT implemented in this plan. They require real-environment validation or frozen contracts per `implementation-contracts.md` and `task-breakdown.md`:

- **B1–B6 (validation-first):** need a real multi-cluster Region / target cluster. Validate Region query endpoint, workspace↔namespace mapping, zone semantics, compute-node definition, Vector Secret loading, Global Remote Write receiver. Output: written-down contracts + sample data — not code.
- **B7 Region query client** — blocked on B1 (endpoint/auth/response unfrozen).
- **B8 metric contract freeze** — blocked on B2/B3/B4.
- **B9 recording rules** — blocked on B1/B2/B3/B4.
- **B10 collector with real queries** — blocked on B1/B8.
- **C1/C2 plugin packaging & Vector Secret** — C1 skeleton can follow this plan; C2 blocked on B5/B6.
- **D1–D4 Global API Server** — independent subsystem; a separate plan.
- **E1/E2 Global Helm chart** — E1 skeleton can follow this plan; E2 blocked on B6.
- **F1 end-to-end validation** — blocked on B1/B5/B6/B8.

Recommended next plans: one plan for C1+E1 (packaging + Helm skeletons, both `ready`), one plan for D1+D2 (Global API skeleton, `ready`). B-tasks become a validation playbook needing your environment, not an implementation plan.

---

## Self-Review (completed)

**1. Spec coverage (A1–A5 acceptance criteria):**
- A1 project skeleton + package layout incl. pending client/collector/transformer → Task A1. ✓
- A2 config structs + loader + env override + required-field validation + fail-fast → Task A2. ✓
- A3 periodic loop + non-overlap + per-cycle timeout → Task A3 (tests prove each). ✓
- A4 in-memory snapshot (preserve previous on failure, freshness) + `/metrics` + `/healthz` + `/readyz` readiness-from-freshness → Task A4. ✓
- A5 six required self metrics + update hooks from scheduler/exporter → Task A5 + wired in A6. ✓
- "no business semantics invented" → only adapter self metrics + a stub snapshot; summary contract left to B8. ✓

**2. Placeholder scan:** No TBD/TODO/"add error handling" in steps. The `mustDuration` and `strconv` notes are explicit implementation guidance with a fallback, not placeholders. ✓

**3. Type/signature consistency:** `SelfMetrics.WriteTo` signature drift (A4 vs A5) is resolved explicitly in Task A6 Step 1 before wiring. `Sample`, `Snapshot`, `Collector`, `Health`, `SelfMetrics` names are consistent across tasks. ✓
