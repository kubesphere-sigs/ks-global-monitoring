package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/config"
	"github.com/Gentleelephant/global-support/global-apiserver/internal/prometheus"
	"github.com/stretchr/testify/require"
)

func TestRoutes_Exist(t *testing.T) {
	cfg := &config.Config{
		APIPrefix:     "/kapis/global-monitoring.kubesphere.io/v1alpha1",
		PrometheusURL: "http://prom:9090",
	}
	srv, err := New(cfg, &prometheus.MockClient{})
	require.NoError(t, err)

	endpoints := []string{
		"/healthz",
		"/readyz",
		"/overview",
		"/overview/timeseries",
		"/platform-overview",
		"/platform_metrics",
		"/region_metrics",
		"/cluster_metrics",
		"/node_metrics",
		"/workspace_metrics",
		"/namespace_metrics",
		"/workload_metrics",
		"/component_metrics?component=etcd",
		"/targets/metadata",
		"/targets/labelvalues?label=fleet",
		"/targets/labelsets?metric=global_cluster_cpu_usage_cores",
		"/fleets",
		"/clusters",
		"/nodes",
		"/control-plane",
		"/rankings",
		"/workspace-overview",
		"/workspaces",
		"/namespaces",
		"/pods",
		"/deployments",
		"/statefulsets",
		"/daemonsets",
		"/workloads",
		"/status",
	}

	for _, prefix := range []string{cfg.APIPrefix, ""} {
		for _, endpoint := range endpoints {
			p := prefix + endpoint
			req := httptest.NewRequest(http.MethodGet, p, nil)
			rec := httptest.NewRecorder()
			srv.Handler().ServeHTTP(rec, req)
			require.NotEqual(t, http.StatusNotFound, rec.Code, "path %s should be registered", p)
		}
	}
}

func TestRoutes_UnknownPathNotRegistered(t *testing.T) {
	cfg := &config.Config{
		APIPrefix:     "/kapis/global-monitoring.kubesphere.io/v1alpha1",
		PrometheusURL: "http://prom:9090",
	}
	srv, err := New(cfg, &prometheus.MockClient{})
	require.NoError(t, err)

	for _, p := range []string{"/query", "/kapis/global-monitoring.kubesphere.io/v1alpha1/query", "/alert_metrics", "/kapis/global-monitoring.kubesphere.io/v1alpha1/alert_metrics"} {
		req := httptest.NewRequest(http.MethodGet, p, nil)
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		require.Equal(t, http.StatusNotFound, rec.Code, "path %s should not be registered", p)
	}
}

func TestRoutes_Ready_Healthy(t *testing.T) {
	cfg := &config.Config{
		APIPrefix:     "/kapis/global-monitoring.kubesphere.io/v1alpha1",
		PrometheusURL: "http://prom:9090",
	}
	srv, err := New(cfg, &prometheus.MockClient{})
	require.NoError(t, err)

	for _, p := range []string{"/kapis/global-monitoring.kubesphere.io/v1alpha1/readyz", "/readyz"} {
		req := httptest.NewRequest(http.MethodGet, p, nil)
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code)
	}
}

func TestRoutes_Ready_Unhealthy(t *testing.T) {
	cfg := &config.Config{
		APIPrefix:     "/kapis/global-monitoring.kubesphere.io/v1alpha1",
		PrometheusURL: "http://prom:9090",
	}
	srv, err := New(cfg, &prometheus.MockClient{InstantErr: fmt.Errorf("connection refused")})
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodGet, "/kapis/global-monitoring.kubesphere.io/v1alpha1/readyz", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	require.Equal(t, http.StatusServiceUnavailable, rec.Code)
}
