package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Gentleelephant/global-support/region-adapter/internal/collector"
	"github.com/Gentleelephant/global-support/region-adapter/internal/config"
	"github.com/Gentleelephant/global-support/region-adapter/internal/exporter"
	"github.com/Gentleelephant/global-support/region-adapter/internal/health"
	"github.com/Gentleelephant/global-support/region-adapter/internal/model"
	"github.com/Gentleelephant/global-support/region-adapter/internal/scheduler"
	"github.com/Gentleelephant/global-support/region-adapter/internal/selfmetrics"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWiring_EndpointsExist(t *testing.T) {
	cfg := &config.Config{
		Region:             "region-a",
		CollectInterval:    1 * time.Hour, // avoid real ticks
		QueryTimeout:       5 * time.Second,
		FreshnessThreshold: 30 * time.Second,
		ListenAddress:      "localhost:0",
		MetricsPath:        "/metrics",
	}

	reg := prometheus.NewRegistry()
	sm := selfmetrics.New(reg, cfg.Region)
	exp := exporter.New(reg, sm, cfg.Region)
	hlth := health.New(cfg, sm)

	query := func(ctx context.Context) ([]model.MetricSample, []string, error) {
		return []model.MetricSample{
			{Name: "global_region_cpu_usage_cores", Labels: map[string]string{"region": cfg.Region}, Value: 1},
		}, nil, nil
	}
	cycle := collector.NewCycle(query, exp, sm, cfg.Region)
	_ = scheduler.New(cycle, cfg.CollectInterval, cfg.QueryTimeout)

	// Simulate one successful collection so /readyz passes.
	require.NoError(t, cycle.Collect(context.Background()))

	mux := http.NewServeMux()
	mux.Handle(cfg.MetricsPath, promhttp.HandlerFor(reg, promhttp.HandlerOpts{Registry: reg}))
	hlth.RegisterOn(mux)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	for _, path := range []string{"/healthz", "/readyz", "/metrics"} {
		resp, err := http.Get(srv.URL + path)
		require.NoError(t, err, path)
		assert.Equal(t, http.StatusOK, resp.StatusCode, path)
		_ = resp.Body.Close()
	}
}
