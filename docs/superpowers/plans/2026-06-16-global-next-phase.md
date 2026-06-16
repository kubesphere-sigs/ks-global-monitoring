# Global Monitoring Phase-1 Next Phase Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `superpowers:subagent-driven-development` (recommended) or `superpowers:executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build the Global API Server skeleton, its Prometheus query client abstraction, the Global Helm chart, and the Region Adapter plugin packaging skeleton so that the Global query path and Region delivery packaging are ready for later wiring.

**Architecture:** A thin Go Global API Server (`global-api-server`) exposes page-oriented endpoints under `/kapis/global-monitoring/v1alpha1`. It queries Global Prometheus through a mockable interface. A single Helm chart (`global-monitoring`) deploys both the API Server and a Prometheus configured as a Remote Write receiver. The Region Adapter plugin packaging follows KubeSphere extension conventions with placeholder metadata so the delivery shape is visible without inventing final contracts.

**Tech Stack:** Go 1.24, `net/http`, `prometheus/client_golang`, Helm 3.

---

## File Structure

```text
global-api-server/
  cmd/global-api-server/main.go
  internal/
    config/config.go
    prometheus/
      client.go
      mock.go
      types.go
    server/
      server.go
      routes.go
    handlers/
      regions.go
      overview.go
      zones.go
      clusters.go
      nodes.go
      controlplane.go
      rankings.go
      workspaces.go
      namespaces.go
      status.go
    response/
      response.go
  go.mod
  go.sum
  README.md
deploy/
  global-monitoring/
    Chart.yaml
    values.yaml
    templates/
      _helpers.tpl
      global-api-server-deployment.yaml
      global-api-server-service.yaml
      global-api-server-configmap.yaml
      prometheus-deployment.yaml
      prometheus-service.yaml
      prometheus-configmap.yaml
region-adapter/deploy/plugin/
  Chart.yaml
  values.yaml
  templates/
    _helpers.tpl
    deployment.yaml
    service.yaml
    configmap.yaml
  extension.yaml
  permissions.yaml
  README.md
```

---

## Task 1: Create Global API Server Project Skeleton

**Files:**
- Create: `global-api-server/go.mod`
- Create: `global-api-server/cmd/global-api-server/main.go`
- Create: `global-api-server/README.md`

**Prerequisites:** None. This is a new Go module.

- [ ] **Step 1: Create the Go module**

Run:

```bash
cd /Users/zhangpeng/GolandProjects/github.com/temp/global-support
cd global-api-server
go mod init github.com/Gentleelephant/global-support/global-api-server
```

Expected output:

```text
go: creating new go.mod: module github.com/Gentleelephant/global-support/global-api-server
```

- [ ] **Step 2: Add dependencies**

Run:

```bash
go get github.com/prometheus/client_golang@v1.20.5
go get github.com/stretchr/testify@v1.11.1
```

Expected output: `go.mod` and `go.sum` are created.

- [ ] **Step 3: Write the main entrypoint**

Create `global-api-server/cmd/global-api-server/main.go`:

```go
// Command global-api-server is the Global query API layer for phase-1 monitoring.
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

	"github.com/Gentleelephant/global-support/global-api-server/internal/config"
	"github.com/Gentleelephant/global-support/global-api-server/internal/prometheus"
	"github.com/Gentleelephant/global-support/global-api-server/internal/server"
)

func main() {
	configPath := flag.String("config", "", "path to global-api-server config file")
	flag.Parse()
	if *configPath == "" {
		*configPath = os.Getenv("GLOBAL_API_SERVER_CONFIG")
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	queryClient := prometheus.NewClient(cfg.PrometheusURL)
	srv := server.New(cfg, queryClient)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	httpSrv := &http.Server{
		Addr:    cfg.ListenAddress,
		Handler: srv.Handler(),
	}

	go func() {
		log.Printf("global-api-server listening on %s", cfg.ListenAddress)
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("HTTP server error: %v", err)
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(shutdownCtx)
}
```

- [ ] **Step 4: Build the skeleton program**

Run:

```bash
cd /Users/zhangpeng/GolandProjects/github.com/temp/global-support/global-api-server
go build ./cmd/global-api-server
```

Expected output: `global-api-server` binary is created in the current directory.

- [ ] **Step 5: Add a placeholder README**

Create `global-api-server/README.md`:

```markdown
# Global API Server

Phase-1 Global monitoring query API layer.

## Run locally

```bash
go run ./cmd/global-api-server -config config.example.yaml
```

## Endpoints

All routes are registered under `/kapis/global-monitoring/v1alpha1`.
```

- [ ] **Step 6: Commit**

```bash
git add global-api-server/
git commit -m "feat(global-api-server): add project skeleton and entrypoint (D1)"
```

---

## Task 2: Implement Config Module

**Files:**
- Create: `global-api-server/internal/config/config.go`
- Create: `global-api-server/config.example.yaml`

- [ ] **Step 1: Write the config loader**

Create `global-api-server/internal/config/config.go`:

```go
// Package config loads and validates Global API Server configuration.
package config

import (
	"errors"
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Config is the Global API Server runtime configuration.
type Config struct {
	// Region identity for this Global instance. Used as a fallback label source.
	// Env: GLOBAL_REGION.
	Region string `yaml:"region"`

	// ListenAddress is the HTTP listen address.
	// Env: GLOBAL_API_SERVER_LISTEN_ADDRESS.
	ListenAddress string `yaml:"listen_address"`

	// PrometheusURL is the URL of the Global Prometheus query endpoint.
	// Env: GLOBAL_PROMETHEUS_URL.
	PrometheusURL string `yaml:"prometheus_url"`

	// QueryTimeout bounds a single Prometheus query.
	// Env: GLOBAL_API_SERVER_QUERY_TIMEOUT.
	QueryTimeout time.Duration `yaml:"query_timeout"`

	// APIPrefix is the route prefix for all monitoring APIs.
	// Env: GLOBAL_API_SERVER_API_PREFIX.
	APIPrefix string `yaml:"api_prefix"`
}

// Load reads configuration from path. Empty path is allowed and yields defaults.
func Load(path string) (*Config, error) {
	cfg := &Config{}
	*cfg = defaultConfig()

	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("config: read %q: %w", path, err)
		}
		if err := yaml.Unmarshal(data, cfg); err != nil {
			return nil, fmt.Errorf("config: parse %q: %w", path, err)
		}
	}

	applyEnvOverrides(cfg)
	cfg.applyDefaults()

	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func defaultConfig() Config {
	return Config{
		ListenAddress: ":8080",
		QueryTimeout:  30 * time.Second,
		APIPrefix:     "/kapis/global-monitoring/v1alpha1",
	}
}

func applyEnvOverrides(c *Config) {
	if v := os.Getenv("GLOBAL_REGION"); v != "" {
		c.Region = v
	}
	if v := os.Getenv("GLOBAL_API_SERVER_LISTEN_ADDRESS"); v != "" {
		c.ListenAddress = v
	}
	if v := os.Getenv("GLOBAL_PROMETHEUS_URL"); v != "" {
		c.PrometheusURL = v
	}
	if v := os.Getenv("GLOBAL_API_SERVER_API_PREFIX"); v != "" {
		c.APIPrefix = v
	}
	if v := os.Getenv("GLOBAL_API_SERVER_QUERY_TIMEOUT"); v != "" {
		d, err := time.ParseDuration(v)
		if err == nil {
			c.QueryTimeout = d
		}
	}
}

func (c *Config) applyDefaults() {
	if c.ListenAddress == "" {
		c.ListenAddress = ":8080"
	}
	if c.QueryTimeout <= 0 {
		c.QueryTimeout = 30 * time.Second
	}
	if c.APIPrefix == "" {
		c.APIPrefix = "/kapis/global-monitoring/v1alpha1"
	}
}

// Validate returns an error for missing required fields.
func (c *Config) Validate() error {
	if c.PrometheusURL == "" {
		return errors.New("config: prometheus_url is required")
	}
	if c.QueryTimeout < 0 {
		return fmt.Errorf("config: query_timeout must be non-negative, got %s", c.QueryTimeout)
	}
	return nil
}
```

- [ ] **Step 2: Write a config example**

Create `global-api-server/config.example.yaml`:

```yaml
region: global
listen_address: ":8080"
prometheus_url: "http://global-prometheus:9090"
query_timeout: 30s
api_prefix: "/kapis/global-monitoring/v1alpha1"
```

- [ ] **Step 3: Write a unit test**

Create `global-api-server/internal/config/config_test.go`:

```go
package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestLoad_ValidFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte(`
region: global-test
prometheus_url: http://prom:9090
query_timeout: 10s
`), 0644))

	cfg, err := Load(path)
	require.NoError(t, err)
	require.Equal(t, "global-test", cfg.Region)
	require.Equal(t, "http://prom:9090", cfg.PrometheusURL)
	require.Equal(t, 10*time.Second, cfg.QueryTimeout)
}

func TestLoad_RequiresPrometheusURL(t *testing.T) {
	_, err := Load("")
	require.Error(t, err)
	require.Contains(t, err.Error(), "prometheus_url is required")
}
```

- [ ] **Step 4: Run the config tests**

```bash
cd /Users/zhangpeng/GolandProjects/github.com/temp/global-support/global-api-server
go test ./internal/config/...
```

Expected output:

```text
ok  	github.com/Gentleelephant/global-support/global-api-server/internal/config
```

- [ ] **Step 5: Commit**

```bash
git add global-api-server/internal/config/ global-api-server/config.example.yaml
git commit -m "feat(global-api-server): add config loader with env overrides and validation"
```

---

## Task 3: Create Prometheus Query Client Skeleton

**Files:**
- Create: `global-api-server/internal/prometheus/types.go`
- Create: `global-api-server/internal/prometheus/client.go`
- Create: `global-api-server/internal/prometheus/mock.go`
- Create: `global-api-server/internal/prometheus/client_test.go`

- [ ] **Step 1: Define query types**

Create `global-api-server/internal/prometheus/types.go`:

```go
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
```

- [ ] **Step 2: Write the real client skeleton**

Create `global-api-server/internal/prometheus/client.go`:

```go
package prometheus

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// client is the production Prometheus query client.
type client struct {
	baseURL string
	http    *http.Client
}

// NewClient returns a Client backed by Global Prometheus at baseURL.
func NewClient(baseURL string) Client {
	return &client{
		baseURL: baseURL,
		http:    &http.Client{Timeout: 30 * time.Second},
	}
}

// InstantQuery performs an instant query. Currently returns a placeholder error
// so callers can wire against the interface without a real Prometheus.
func (c *client) InstantQuery(ctx context.Context, expr string) ([]Sample, error) {
	return nil, fmt.Errorf("instant query not yet implemented: %q", expr)
}

// RangeQuery performs a range query. Currently returns a placeholder error.
func (c *client) RangeQuery(ctx context.Context, expr string, start, end time.Time, step time.Duration) ([]Series, error) {
	return nil, fmt.Errorf("range query not yet implemented: %q", expr)
}

func encodeQuery(u *url.URL, expr string) string {
	q := u.Query()
	q.Set("query", expr)
	u.RawQuery = q.Encode()
	return u.String()
}
```

- [ ] **Step 3: Write the mock client**

Create `global-api-server/internal/prometheus/mock.go`:

```go
package prometheus

import (
	"context"
	"fmt"
	"time"
)

// MockClient is a test double for Client.
type MockClient struct {
	InstantResponse []Sample
	InstantErr      error
	RangeResponse   []Series
	RangeErr        error
	InstantCalls    []string
	RangeCalls      []string
}

var _ Client = (*MockClient)(nil)

// InstantQuery records the call and returns the configured response.
func (m *MockClient) InstantQuery(ctx context.Context, expr string) ([]Sample, error) {
	m.InstantCalls = append(m.InstantCalls, expr)
	if m.InstantErr != nil {
		return nil, m.InstantErr
	}
	return m.InstantResponse, nil
}

// RangeQuery records the call and returns the configured response.
func (m *MockClient) RangeQuery(ctx context.Context, expr string, start, end time.Time, step time.Duration) ([]Series, error) {
	m.RangeCalls = append(m.RangeCalls, expr)
	if m.RangeErr != nil {
		return nil, m.RangeErr
	}
	return m.RangeResponse, nil
}

// ExpectInstantCalled fails if InstantQuery was not called with expr.
func (m *MockClient) ExpectInstantCalled(t interface{ Errorf(string, ...any) }, expr string) {
	for _, called := range m.InstantCalls {
		if called == expr {
			return
		}
	}
	t.Errorf("expected InstantQuery(%q) to be called", expr)
}
```

- [ ] **Step 4: Write a test using the mock**

Create `global-api-server/internal/prometheus/client_test.go`:

```go
package prometheus

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestMockClient_InstantQuery(t *testing.T) {
	mock := &MockClient{
		InstantResponse: []Sample{{Metric: map[string]string{"region": "r1"}, Value: 42}},
	}
	res, err := mock.InstantQuery(context.Background(), "up")
	require.NoError(t, err)
	require.Len(t, res, 1)
	require.Equal(t, 42.0, res[0].Value)
	require.Equal(t, []string{"up"}, mock.InstantCalls)
}

func TestMockClient_RangeQueryError(t *testing.T) {
	mock := &MockClient{RangeErr: errors.New("prometheus down")}
	_, err := mock.RangeQuery(context.Background(), "up", time.Now().Add(-time.Hour), time.Now(), time.Minute)
	require.Error(t, err)
}
```

- [ ] **Step 5: Run tests**

```bash
cd /Users/zhangpeng/GolandProjects/github.com/temp/global-support/global-api-server
go test ./internal/prometheus/...
```

Expected output:

```text
ok  	github.com/Gentleelephant/global-support/global-api-server/internal/prometheus
```

- [ ] **Step 6: Commit**

```bash
git add global-api-server/internal/prometheus/
git commit -m "feat(global-api-server): add prometheus query client interface and mock (D2)"
```

---

## Task 4: Implement Route Registration and Placeholder Handlers

**Files:**
- Create: `global-api-server/internal/response/response.go`
- Create: `global-api-server/internal/handlers/regions.go`
- Create: `global-api-server/internal/handlers/overview.go`
- Create: `global-api-server/internal/handlers/zones.go`
- Create: `global-api-server/internal/handlers/clusters.go`
- Create: `global-api-server/internal/handlers/nodes.go`
- Create: `global-api-server/internal/handlers/controlplane.go`
- Create: `global-api-server/internal/handlers/rankings.go`
- Create: `global-api-server/internal/handlers/workspaces.go`
- Create: `global-api-server/internal/handlers/namespaces.go`
- Create: `global-api-server/internal/handlers/status.go`
- Create: `global-api-server/internal/server/server.go`
- Create: `global-api-server/internal/server/routes.go`
- Create: `global-api-server/internal/server/routes_test.go`

- [ ] **Step 1: Define shared response helpers**

Create `global-api-server/internal/response/response.go`:

```go
// Package response provides shared API response models and helpers.
package response

import (
	"encoding/json"
	"net/http"
)

// Status is the logical monitoring state of a resource.
type Status string

const (
	StatusHealthy            Status = "healthy"
	StatusDisconnected       Status = "disconnected"
	StatusMonitoringDisabled Status = "monitoring_not_enabled"
	StatusAdapterFailure     Status = "adapter_failure"
	StatusDataDelayed        Status = "data_delayed"
	StatusNoPermission       Status = "no_permission"
)

// Base is included in most API responses.
type Base struct {
	Status    Status `json:"status"`
	Message   string `json:"message,omitempty"`
	UpdatedAt int64  `json:"updatedAt,omitempty"`
}

// JSON writes v as JSON with the given HTTP status.
func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// NotImplemented returns a placeholder response.
func NotImplemented(w http.ResponseWriter, endpoint string) {
	JSON(w, http.StatusNotImplemented, Base{
		Status:  StatusHealthy,
		Message: "placeholder: " + endpoint,
	})
}
```

- [ ] **Step 2: Write the handler package types**

Create `global-api-server/internal/handlers/handlers.go`:

```go
// Package handlers contains page-oriented Global monitoring API handlers.
package handlers

import (
	"github.com/Gentleelephant/global-support/global-api-server/internal/prometheus"
)

// Handlers groups all API handlers and depends on the query client interface.
type Handlers struct {
	client prometheus.Client
}

// New returns a Handlers instance wired to client.
func New(client prometheus.Client) *Handlers {
	return &Handlers{client: client}
}
```

- [ ] **Step 3: Write each handler file**

Create `global-api-server/internal/handlers/regions.go`:

```go
package handlers

import (
	"net/http"

	"github.com/Gentleelephant/global-support/global-api-server/internal/response"
)

// ListRegions returns visible Regions with monitoring status.
func (h *Handlers) ListRegions(w http.ResponseWriter, r *http.Request) {
	response.NotImplemented(w, "ListRegions")
}
```

Create `global-api-server/internal/handlers/overview.go`:

```go
package handlers

import (
	"net/http"

	"github.com/Gentleelephant/global-support/global-api-server/internal/response"
)

// RegionOverview returns summary metrics for a Region.
func (h *Handlers) RegionOverview(w http.ResponseWriter, r *http.Request) {
	response.NotImplemented(w, "RegionOverview")
}
```

Create `global-api-server/internal/handlers/zones.go`:

```go
package handlers

import (
	"net/http"

	"github.com/Gentleelephant/global-support/global-api-server/internal/response"
)

// ListZones returns Zone summaries for a Region.
func (h *Handlers) ListZones(w http.ResponseWriter, r *http.Request) {
	response.NotImplemented(w, "ListZones")
}
```

Create `global-api-server/internal/handlers/clusters.go`:

```go
package handlers

import (
	"net/http"

	"github.com/Gentleelephant/global-support/global-api-server/internal/response"
)

// ListClusters returns cluster summaries for a Region.
func (h *Handlers) ListClusters(w http.ResponseWriter, r *http.Request) {
	response.NotImplemented(w, "ListClusters")
}

// ListClusterNodes returns node summaries for a cluster.
func (h *Handlers) ListClusterNodes(w http.ResponseWriter, r *http.Request) {
	response.NotImplemented(w, "ListClusterNodes")
}
```

Create `global-api-server/internal/handlers/nodes.go`:

```go
package handlers

import (
	"net/http"

	"github.com/Gentleelephant/global-support/global-api-server/internal/response"
)

// NodeSummary returns a compute or cluster node summary.
func (h *Handlers) NodeSummary(w http.ResponseWriter, r *http.Request) {
	response.NotImplemented(w, "NodeSummary")
}
```

Create `global-api-server/internal/handlers/controlplane.go`:

```go
package handlers

import (
	"net/http"

	"github.com/Gentleelephant/global-support/global-api-server/internal/response"
)

// ControlPlaneOverview returns etcd, API server, and scheduler summaries.
func (h *Handlers) ControlPlaneOverview(w http.ResponseWriter, r *http.Request) {
	response.NotImplemented(w, "ControlPlaneOverview")
}
```

Create `global-api-server/internal/handlers/rankings.go`:

```go
package handlers

import (
	"net/http"

	"github.com/Gentleelephant/global-support/global-api-server/internal/response"
)

// Rankings returns CPU or memory top-N across Regions.
func (h *Handlers) Rankings(w http.ResponseWriter, r *http.Request) {
	response.NotImplemented(w, "Rankings")
}
```

Create `global-api-server/internal/handlers/workspaces.go`:

```go
package handlers

import (
	"net/http"

	"github.com/Gentleelephant/global-support/global-api-server/internal/response"
)

// WorkspaceUsage returns aggregated resource usage for a workspace.
func (h *Handlers) WorkspaceUsage(w http.ResponseWriter, r *http.Request) {
	response.NotImplemented(w, "WorkspaceUsage")
}
```

Create `global-api-server/internal/handlers/namespaces.go`:

```go
package handlers

import (
	"net/http"

	"github.com/Gentleelephant/global-support/global-api-server/internal/response"
)

// NamespaceUsage returns aggregated resource usage for a namespace.
func (h *Handlers) NamespaceUsage(w http.ResponseWriter, r *http.Request) {
	response.NotImplemented(w, "NamespaceUsage")
}
```

Create `global-api-server/internal/handlers/status.go`:

```go
package handlers

import (
	"net/http"

	"github.com/Gentleelephant/global-support/global-api-server/internal/response"
)

// MonitoringStatus returns global dependency health.
func (h *Handlers) MonitoringStatus(w http.ResponseWriter, r *http.Request) {
	response.NotImplemented(w, "MonitoringStatus")
}
```

- [ ] **Step 4: Write the server and routes**

Create `global-api-server/internal/server/server.go`:

```go
// Package server wires the HTTP router and handlers.
package server

import (
	"github.com/Gentleelephant/global-support/global-api-server/internal/config"
	"github.com/Gentleelephant/global-support/global-api-server/internal/handlers"
	"github.com/Gentleelephant/global-support/global-api-server/internal/prometheus"
)

// Server holds the router and dependencies.
type Server struct {
	cfg      *config.Config
	handlers *handlers.Handlers
	mux      *http.ServeMux
}

// New creates a Server with routes registered.
func New(cfg *config.Config, client prometheus.Client) *Server {
	s := &Server{
		cfg:      cfg,
		handlers: handlers.New(client),
		mux:      http.NewServeMux(),
	}
	s.registerRoutes()
	return s
}

// Handler returns the root HTTP handler.
func (s *Server) Handler() http.Handler {
	return s.mux
}
```

Create `global-api-server/internal/server/routes.go`:

```go
package server

import (
	"net/http"

	"github.com/Gentleelephant/global-support/global-api-server/internal/handlers"
)

func (s *Server) registerRoutes() {
	prefix := s.cfg.APIPrefix
	h := s.handlers

	s.mux.HandleFunc("GET "+prefix+"/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	s.mux.HandleFunc("GET "+prefix+"/regions", h.ListRegions)
	s.mux.HandleFunc("GET "+prefix+"/regions/{region}/overview", h.RegionOverview)
	s.mux.HandleFunc("GET "+prefix+"/regions/{region}/zones", h.ListZones)
	s.mux.HandleFunc("GET "+prefix+"/regions/{region}/clusters", h.ListClusters)
	s.mux.HandleFunc("GET "+prefix+"/regions/{region}/clusters/{cluster}/nodes", h.ListClusterNodes)
	s.mux.HandleFunc("GET "+prefix+"/regions/{region}/nodes/{node}", h.NodeSummary)
	s.mux.HandleFunc("GET "+prefix+"/regions/{region}/control-plane", h.ControlPlaneOverview)
	s.mux.HandleFunc("GET "+prefix+"/rankings", h.Rankings)
	s.mux.HandleFunc("GET "+prefix+"/workspaces/{workspace}/usage", h.WorkspaceUsage)
	s.mux.HandleFunc("GET "+prefix+"/namespaces/{namespace}/usage", h.NamespaceUsage)
	s.mux.HandleFunc("GET "+prefix+"/status", h.MonitoringStatus)
}
```

- [ ] **Step 5: Add a routes test**

Create `global-api-server/internal/server/routes_test.go`:

```go
package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Gentleelephant/global-support/global-api-server/internal/config"
	"github.com/Gentleelephant/global-support/global-api-server/internal/prometheus"
	"github.com/stretchr/testify/require"
)

func TestRoutes_Exist(t *testing.T) {
	cfg := &config.Config{
		APIPrefix:     "/kapis/global-monitoring/v1alpha1",
		PrometheusURL: "http://prom:9090",
	}
	srv := New(cfg, &prometheus.MockClient{})

	paths := []string{
		"/kapis/global-monitoring/v1alpha1/healthz",
		"/kapis/global-monitoring/v1alpha1/regions",
		"/kapis/global-monitoring/v1alpha1/regions/r1/overview",
		"/kapis/global-monitoring/v1alpha1/regions/r1/zones",
		"/kapis/global-monitoring/v1alpha1/regions/r1/clusters",
		"/kapis/global-monitoring/v1alpha1/regions/r1/clusters/c1/nodes",
		"/kapis/global-monitoring/v1alpha1/regions/r1/nodes/n1",
		"/kapis/global-monitoring/v1alpha1/regions/r1/control-plane",
		"/kapis/global-monitoring/v1alpha1/rankings",
		"/kapis/global-monitoring/v1alpha1/workspaces/ws1/usage",
		"/kapis/global-monitoring/v1alpha1/namespaces/ns1/usage",
		"/kapis/global-monitoring/v1alpha1/status",
	}

	for _, p := range paths {
		req := httptest.NewRequest(http.MethodGet, p, nil)
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		require.NotEqual(t, http.StatusNotFound, rec.Code, "path %s should be registered", p)
	}
}
```

- [ ] **Step 6: Run server tests**

```bash
cd /Users/zhangpeng/GolandProjects/github.com/temp/global-support/global-api-server
go test ./internal/server/... ./internal/handlers/... ./internal/response/...
```

Expected output:

```text
ok  	github.com/Gentleelephant/global-support/global-api-server/internal/server
ok  	github.com/Gentleelephant/global-support/global-api-server/internal/handlers
ok  	github.com/Gentleelephant/global-support/global-api-server/internal/response
```

- [ ] **Step 7: Build and smoke test**

```bash
go build ./cmd/global-api-server
./global-api-server -config config.example.yaml &
PID=$!
sleep 1
curl -s http://localhost:8080/kapis/global-monitoring/v1alpha1/healthz
kill $PID
```

Expected output:

```text
ok
```

- [ ] **Step 8: Commit**

```bash
git add global-api-server/internal/{response,handlers,server}/
git commit -m "feat(global-api-server): add route registration and placeholder handlers (D1)"
```

---

## Task 5: Create Global Helm Chart Skeleton

**Files:**
- Create: `deploy/global-monitoring/Chart.yaml`
- Create: `deploy/global-monitoring/values.yaml`
- Create: `deploy/global-monitoring/templates/_helpers.tpl`
- Create: `deploy/global-monitoring/templates/global-api-server-deployment.yaml`
- Create: `deploy/global-monitoring/templates/global-api-server-service.yaml`
- Create: `deploy/global-monitoring/templates/global-api-server-configmap.yaml`
- Create: `deploy/global-monitoring/templates/prometheus-deployment.yaml`
- Create: `deploy/global-monitoring/templates/prometheus-service.yaml`
- Create: `deploy/global-monitoring/templates/prometheus-configmap.yaml`

- [ ] **Step 1: Create Chart.yaml**

Create `deploy/global-monitoring/Chart.yaml`:

```yaml
apiVersion: v2
name: global-monitoring
description: Helm chart for KubeSphere Global monitoring (Global API Server + Global Prometheus)
type: application
version: 0.1.0
appVersion: "0.1.0"
```

- [ ] **Step 2: Create values.yaml**

Create `deploy/global-monitoring/values.yaml`:

```yaml
nameOverride: ""
fullnameOverride: ""

region: "global"

imagePullSecrets: []

globalApiServer:
  enabled: true
  replicaCount: 1
  image:
    repository: global-api-server
    pullPolicy: IfNotPresent
    tag: ""
  service:
    type: ClusterIP
    port: 8080
  resources: {}
  config:
    listenAddress: ":8080"
    prometheusUrl: "http://{{ include \"global-monitoring.fullname\" . }}-prometheus:9090"
    queryTimeout: 30s
    apiPrefix: "/kapis/global-monitoring/v1alpha1"

prometheus:
  enabled: true
  replicaCount: 1
  image:
    repository: prom/prometheus
    pullPolicy: IfNotPresent
    tag: "v2.53.0"
  service:
    type: ClusterIP
    port: 9090
  retention: 15d
  storage: 10Gi
  resources: {}
  enableRemoteWriteReceiver: true
```

- [ ] **Step 3: Create helper template**

Create `deploy/global-monitoring/templates/_helpers.tpl`:

```yaml
{{/* vim: set filetype=mustache: */}}
{{/*
Expand the name of the chart.
*/}}
{{- define "global-monitoring.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Create a default fully qualified app name.
*/}}
{{- define "global-monitoring.fullname" -}}
{{- if .Values.fullnameOverride }}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- $name := default .Chart.Name .Values.nameOverride }}
{{- if contains $name .Release.Name }}
{{- .Release.Name | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- printf "%s-%s" .Release.Name $name | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}
{{- end }}

{{/*
Create chart name and version as used by the chart label.
*/}}
{{- define "global-monitoring.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Common labels
*/}}
{{- define "global-monitoring.labels" -}}
helm.sh/chart: {{ include "global-monitoring.chart" . }}
{{ include "global-monitoring.selectorLabels" . }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{/*
Selector labels
*/}}
{{- define "global-monitoring.selectorLabels" -}}
app.kubernetes.io/name: {{ include "global-monitoring.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}
```

- [ ] **Step 4: Create Global API Server deployment**

Create `deploy/global-monitoring/templates/global-api-server-deployment.yaml`:

```yaml
{{- if .Values.globalApiServer.enabled }}
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{ include "global-monitoring.fullname" . }}-api-server
  labels:
    {{- include "global-monitoring.labels" . | nindent 4 }}
    app.kubernetes.io/component: api-server
spec:
  replicas: {{ .Values.globalApiServer.replicaCount }}
  selector:
    matchLabels:
      {{- include "global-monitoring.selectorLabels" . | nindent 6 }}
      app.kubernetes.io/component: api-server
  template:
    metadata:
      labels:
        {{- include "global-monitoring.selectorLabels" . | nindent 8 }}
        app.kubernetes.io/component: api-server
    spec:
      imagePullSecrets:
        {{- toYaml .Values.imagePullSecrets | nindent 8 }}
      containers:
        - name: api-server
          image: "{{ .Values.globalApiServer.image.repository }}:{{ .Values.globalApiServer.image.tag | default .Chart.AppVersion }}"
          imagePullPolicy: {{ .Values.globalApiServer.image.pullPolicy }}
          ports:
            - name: http
              containerPort: 8080
              protocol: TCP
          volumeMounts:
            - name: config
              mountPath: /etc/global-api-server
              readOnly: true
          args:
            - "-config"
            - "/etc/global-api-server/config.yaml"
          resources:
            {{- toYaml .Values.globalApiServer.resources | nindent 12 }}
      volumes:
        - name: config
          configMap:
            name: {{ include "global-monitoring.fullname" . }}-api-server
{{- end }}
```

- [ ] **Step 5: Create Global API Server service**

Create `deploy/global-monitoring/templates/global-api-server-service.yaml`:

```yaml
{{- if .Values.globalApiServer.enabled }}
apiVersion: v1
kind: Service
metadata:
  name: {{ include "global-monitoring.fullname" . }}-api-server
  labels:
    {{- include "global-monitoring.labels" . | nindent 4 }}
    app.kubernetes.io/component: api-server
spec:
  type: {{ .Values.globalApiServer.service.type }}
  ports:
    - port: {{ .Values.globalApiServer.service.port }}
      targetPort: http
      protocol: TCP
      name: http
  selector:
    {{- include "global-monitoring.selectorLabels" . | nindent 4 }}
    app.kubernetes.io/component: api-server
{{- end }}
```

- [ ] **Step 6: Create Global API Server configmap**

Create `deploy/global-monitoring/templates/global-api-server-configmap.yaml`:

```yaml
{{- if .Values.globalApiServer.enabled }}
apiVersion: v1
kind: ConfigMap
metadata:
  name: {{ include "global-monitoring.fullname" . }}-api-server
  labels:
    {{- include "global-monitoring.labels" . | nindent 4 }}
    app.kubernetes.io/component: api-server
data:
  config.yaml: |
    region: {{ .Values.region | quote }}
    listen_address: {{ .Values.globalApiServer.config.listenAddress | quote }}
    prometheus_url: {{ .Values.globalApiServer.config.prometheusUrl | quote }}
    query_timeout: {{ .Values.globalApiServer.config.queryTimeout | quote }}
    api_prefix: {{ .Values.globalApiServer.config.apiPrefix | quote }}
{{- end }}
```

- [ ] **Step 7: Create Prometheus deployment**

Create `deploy/global-monitoring/templates/prometheus-deployment.yaml`:

```yaml
{{- if .Values.prometheus.enabled }}
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{ include "global-monitoring.fullname" . }}-prometheus
  labels:
    {{- include "global-monitoring.labels" . | nindent 4 }}
    app.kubernetes.io/component: prometheus
spec:
  replicas: {{ .Values.prometheus.replicaCount }}
  selector:
    matchLabels:
      {{- include "global-monitoring.selectorLabels" . | nindent 6 }}
      app.kubernetes.io/component: prometheus
  template:
    metadata:
      labels:
        {{- include "global-monitoring.selectorLabels" . | nindent 8 }}
        app.kubernetes.io/component: prometheus
    spec:
      imagePullSecrets:
        {{- toYaml .Values.imagePullSecrets | nindent 8 }}
      containers:
        - name: prometheus
          image: "{{ .Values.prometheus.image.repository }}:{{ .Values.prometheus.image.tag }}"
          imagePullPolicy: {{ .Values.prometheus.image.pullPolicy }}
          args:
            - "--config.file=/etc/prometheus/prometheus.yml"
            - "--storage.tsdb.retention.time={{ .Values.prometheus.retention }}"
            {{- if .Values.prometheus.enableRemoteWriteReceiver }}
            - "--enable-feature=remote-write-receiver"
            {{- end }}
          ports:
            - name: http
              containerPort: 9090
              protocol: TCP
          volumeMounts:
            - name: config
              mountPath: /etc/prometheus
              readOnly: true
            - name: storage
              mountPath: /prometheus
          resources:
            {{- toYaml .Values.prometheus.resources | nindent 12 }}
      volumes:
        - name: config
          configMap:
            name: {{ include "global-monitoring.fullname" . }}-prometheus
        - name: storage
          emptyDir: {}
{{- end }}
```

- [ ] **Step 8: Create Prometheus service**

Create `deploy/global-monitoring/templates/prometheus-service.yaml`:

```yaml
{{- if .Values.prometheus.enabled }}
apiVersion: v1
kind: Service
metadata:
  name: {{ include "global-monitoring.fullname" . }}-prometheus
  labels:
    {{- include "global-monitoring.labels" . | nindent 4 }}
    app.kubernetes.io/component: prometheus
spec:
  type: {{ .Values.prometheus.service.type }}
  ports:
    - port: {{ .Values.prometheus.service.port }}
      targetPort: http
      protocol: TCP
      name: http
  selector:
    {{- include "global-monitoring.selectorLabels" . | nindent 4 }}
    app.kubernetes.io/component: prometheus
{{- end }}
```

- [ ] **Step 9: Create Prometheus configmap**

Create `deploy/global-monitoring/templates/prometheus-configmap.yaml`:

```yaml
{{- if .Values.prometheus.enabled }}
apiVersion: v1
kind: ConfigMap
metadata:
  name: {{ include "global-monitoring.fullname" . }}-prometheus
  labels:
    {{- include "global-monitoring.labels" . | nindent 4 }}
    app.kubernetes.io/component: prometheus
data:
  prometheus.yml: |
    global:
      scrape_interval: 15s
    scrape_configs: []
{{- end }}
```

- [ ] **Step 10: Render the chart**

Run:

```bash
cd /Users/zhangpeng/GolandProjects/github.com/temp/global-support
cd deploy/global-monitoring
helm template test-release . > /tmp/global-monitoring-rendered.yaml
```

Expected output: no errors, and the rendered file contains Deployments and Services for both components.

- [ ] **Step 11: Commit**

```bash
cd /Users/zhangpeng/GolandProjects/github.com/temp/global-support
git add deploy/global-monitoring/
git commit -m "feat(deploy): add global-monitoring helm chart skeleton (E1)"
```

---

## Task 6: Create Region Adapter Plugin Packaging Skeleton

**Files:**
- Create: `region-adapter/deploy/plugin/Chart.yaml`
- Create: `region-adapter/deploy/plugin/values.yaml`
- Create: `region-adapter/deploy/plugin/templates/_helpers.tpl`
- Create: `region-adapter/deploy/plugin/templates/deployment.yaml`
- Create: `region-adapter/deploy/plugin/templates/service.yaml`
- Create: `region-adapter/deploy/plugin/templates/configmap.yaml`
- Create: `region-adapter/deploy/plugin/extension.yaml`
- Create: `region-adapter/deploy/plugin/permissions.yaml`
- Create: `region-adapter/deploy/plugin/README.md`

- [ ] **Step 1: Create plugin chart metadata**

Create `region-adapter/deploy/plugin/Chart.yaml`:

```yaml
apiVersion: v2
name: global-support-region-adapter
description: KubeSphere extension plugin packaging for the Region Adapter
type: application
version: 0.1.0
appVersion: "0.1.0"
```

- [ ] **Step 2: Create plugin values.yaml**

Create `region-adapter/deploy/plugin/values.yaml`:

```yaml
nameOverride: ""
fullnameOverride: ""

replicaCount: 1

image:
  repository: global-support-region-adapter
  pullPolicy: IfNotPresent
  tag: ""

imagePullSecrets: []

service:
  type: ClusterIP
  port: 8080

resources: {}

config:
  region: ""
  queryBackendType: ""
  prometheusBaseURL: ""
  queryTimeout: 30s
  collectInterval: 30s
  freshnessThreshold: 90s
  listenAddress: ":8080"
  metricsPath: "/metrics"
  metricGroups: []
```

- [ ] **Step 3: Create helper template**

Create `region-adapter/deploy/plugin/templates/_helpers.tpl`:

```yaml
{{/* vim: set filetype=mustache: */}}
{{- define "region-adapter.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{- define "region-adapter.fullname" -}}
{{- if .Values.fullnameOverride }}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- $name := default .Chart.Name .Values.nameOverride }}
{{- if contains $name .Release.Name }}
{{- .Release.Name | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- printf "%s-%s" .Release.Name $name | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}
{{- end }}

{{- define "region-adapter.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{- define "region-adapter.labels" -}}
helm.sh/chart: {{ include "region-adapter.chart" . }}
{{ include "region-adapter.selectorLabels" . }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{- define "region-adapter.selectorLabels" -}}
app.kubernetes.io/name: {{ include "region-adapter.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}
```

- [ ] **Step 4: Create deployment template**

Create `region-adapter/deploy/plugin/templates/deployment.yaml`:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{ include "region-adapter.fullname" . }}
  labels:
    {{- include "region-adapter.labels" . | nindent 4 }}
spec:
  replicas: {{ .Values.replicaCount }}
  selector:
    matchLabels:
      {{- include "region-adapter.selectorLabels" . | nindent 6 }}
  template:
    metadata:
      labels:
        {{- include "region-adapter.selectorLabels" . | nindent 8 }}
    spec:
      imagePullSecrets:
        {{- toYaml .Values.imagePullSecrets | nindent 8 }}
      containers:
        - name: region-adapter
          image: "{{ .Values.image.repository }}:{{ .Values.image.tag | default .Chart.AppVersion }}"
          imagePullPolicy: {{ .Values.image.pullPolicy }}
          ports:
            - name: http
              containerPort: 8080
              protocol: TCP
          volumeMounts:
            - name: config
              mountPath: /etc/region-adapter
              readOnly: true
          args:
            - "-config"
            - "/etc/region-adapter/config.yaml"
          resources:
            {{- toYaml .Values.resources | nindent 12 }}
      volumes:
        - name: config
          configMap:
            name: {{ include "region-adapter.fullname" . }}
```

- [ ] **Step 5: Create service template**

Create `region-adapter/deploy/plugin/templates/service.yaml`:

```yaml
apiVersion: v1
kind: Service
metadata:
  name: {{ include "region-adapter.fullname" . }}
  labels:
    {{- include "region-adapter.labels" . | nindent 4 }}
spec:
  type: {{ .Values.service.type }}
  ports:
    - port: {{ .Values.service.port }}
      targetPort: http
      protocol: TCP
      name: http
  selector:
    {{- include "region-adapter.selectorLabels" . | nindent 4 }}
```

- [ ] **Step 6: Create configmap template**

Create `region-adapter/deploy/plugin/templates/configmap.yaml`:

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: {{ include "region-adapter.fullname" . }}
  labels:
    {{- include "region-adapter.labels" . | nindent 4 }}
data:
  config.yaml: |
    region: {{ .Values.config.region | quote }}
    query_backend_type: {{ .Values.config.queryBackendType | quote }}
    prometheus_base_url: {{ .Values.config.prometheusBaseURL | quote }}
    query_timeout: {{ .Values.config.queryTimeout | quote }}
    collect_interval: {{ .Values.config.collectInterval | quote }}
    freshness_threshold: {{ .Values.config.freshnessThreshold | quote }}
    listen_address: {{ .Values.config.listenAddress | quote }}
    metrics_path: {{ .Values.config.metricsPath | quote }}
    metric_groups:
      {{- toYaml .Values.config.metricGroups | nindent 6 }}
```

- [ ] **Step 7: Create extension metadata placeholder**

Create `region-adapter/deploy/plugin/extension.yaml`:

```yaml
# Placeholder KubeSphere extension metadata.
# Final contents depend on the Whizard alignment contract (implementation-contracts.md §7).
apiVersion: kubesphere.io/v1alpha1
kind: Extension
metadata:
  name: global-support-region-adapter
spec:
  chart:
    name: global-support-region-adapter
    version: 0.1.0
  # TBD: final category, dependencies, and icon once packaging contract is validated.
  displayName:
    en: Global Support Region Adapter
    zh: Global Support 区域适配器
  description:
    en: Region Adapter for KubeSphere Global monitoring.
    zh: KubeSphere Global 监控的区域适配器。
```

- [ ] **Step 8: Create permissions placeholder**

Create `region-adapter/deploy/plugin/permissions.yaml`:

```yaml
# Placeholder permissions for the Region Adapter plugin.
# Final rules depend on the target extension framework contract.
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: global-support-region-adapter
rules: []
```

- [ ] **Step 9: Add plugin packaging README**

Create `region-adapter/deploy/plugin/README.md`:

```markdown
# Region Adapter Plugin Packaging

This directory contains the deployable plugin packaging for the Region Adapter.

## Contents

- Helm chart (`Chart.yaml`, `values.yaml`, `templates/`)
- Extension metadata placeholder (`extension.yaml`)
- Permissions placeholder (`permissions.yaml`)

## Open contracts

Before finalizing this packaging, resolve:

- Vector Aggregator Secret loading behavior (`implementation-contracts.md` §6.3)
- KubeSphere extension packaging conventions (`implementation-contracts.md` §7)
```

- [ ] **Step 10: Render the plugin chart**

Run:

```bash
cd /Users/zhangpeng/GolandProjects/github.com/temp/global-support/region-adapter/deploy/plugin
helm template test-release . > /tmp/region-adapter-plugin-rendered.yaml
```

Expected output: no errors.

- [ ] **Step 11: Commit**

```bash
cd /Users/zhangpeng/GolandProjects/github.com/temp/global-support
git add region-adapter/deploy/plugin/
git commit -m "feat(region-adapter): add plugin packaging skeleton (C1)"
```

---

## Task 7: Run Final Verification and Commit

- [ ] **Step 1: Run all Go tests**

```bash
cd /Users/zhangpeng/GolandProjects/github.com/temp/global-support/region-adapter
go test ./...
cd /Users/zhangpeng/GolandProjects/github.com/temp/global-support/global-api-server
go test ./...
```

Expected output: both modules report `ok` for all packages.

- [ ] **Step 2: Verify all deliverables build**

```bash
cd /Users/zhangpeng/GolandProjects/github.com/temp/global-support/region-adapter
go build ./cmd/region-adapter
cd /Users/zhangpeng/GolandProjects/github.com/temp/global-support/global-api-server
go build ./cmd/global-api-server
```

Expected output: both binaries are created.

- [ ] **Step 3: Verify Helm charts render**

```bash
cd /Users/zhangpeng/GolandProjects/github.com/temp/global-support
cd deploy/global-monitoring && helm template test-release . > /dev/null
cd ../../region-adapter/deploy/plugin && helm template test-release . > /dev/null
```

Expected output: no errors.

- [ ] **Step 4: Update top-level README if needed**

If new directories are not obvious, add a note to `README.md` under the document roles section describing `global-api-server/` and `deploy/`.

- [ ] **Step 5: Final commit or summary**

No additional commit is required if prior tasks were committed. Optionally:

```bash
git log --oneline -10
```

---

## Self-Review

### Spec Coverage

| Requirement | Task |
|---|---|
| Global API Server route skeleton | Task 4 |
| Placeholder handlers for all API groups in `global-query-api-design.md` §5 | Task 4 |
| Prometheus query client abstraction | Task 3 |
| Mockable client for handler tests | Task 3 |
| Global Helm chart with API Server + Prometheus | Task 5 |
| Remote Write receiver scaffolding | Task 5 |
| Region Adapter plugin packaging skeleton | Task 6 |

### Placeholder Scan

- No `TBD`, `TODO`, or `implement later` in executable steps.
- `extension.yaml` and `permissions.yaml` explicitly document that they are placeholders pending the Whizard alignment contract, which matches `implementation-contracts.md` §7.

### Type Consistency

- `prometheus.Client` interface is used consistently in `handlers.Handlers` and `server.New`.
- `config.APIPrefix` is used in route registration.
- Module path `github.com/Gentleelephant/global-support/global-api-server` is consistent across `go.mod` and imports.

### Gaps

- Real Prometheus query parsing will be added when the Global query contract is validated.
- Authz integration is explicitly out of scope for this phase; it is blocked on `implementation-contracts.md` §5.
