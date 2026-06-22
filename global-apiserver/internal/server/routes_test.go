package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/auth"
	"github.com/Gentleelephant/global-support/global-apiserver/internal/config"
	"github.com/Gentleelephant/global-support/global-apiserver/internal/prometheus"
	"github.com/stretchr/testify/require"
)

func TestRoutes_Exist(t *testing.T) {
	cfg := &config.Config{
		APIPrefix:     "/kapis/global-monitoring/v1alpha1",
		PrometheusURL: "http://prom:9090",
	}
	srv, err := New(cfg, &prometheus.MockClient{}, auth.NewNoop())
	require.NoError(t, err)

	paths := []string{
		"/kapis/global-monitoring/v1alpha1/healthz",
		"/kapis/global-monitoring/v1alpha1/readyz",
		"/kapis/global-monitoring/v1alpha1/overview",
		"/kapis/global-monitoring/v1alpha1/regions",
		"/kapis/global-monitoring/v1alpha1/regions/r1/overview",
		"/kapis/global-monitoring/v1alpha1/regions/r1/zones",
		"/kapis/global-monitoring/v1alpha1/regions/r1/clusters",
		"/kapis/global-monitoring/v1alpha1/regions/r1/clusters/c1/nodes",
		"/kapis/global-monitoring/v1alpha1/regions/r1/nodes/n1",
		"/kapis/global-monitoring/v1alpha1/regions/r1/control-plane",
		"/kapis/global-monitoring/v1alpha1/rankings",
		"/kapis/global-monitoring/v1alpha1/workspaces/ws1/usage",
		"/kapis/global-monitoring/v1alpha1/workspaces/ws1/clusters",
		"/kapis/global-monitoring/v1alpha1/namespaces/ns1/usage",
		"/kapis/global-monitoring/v1alpha1/regions/r1/namespaces",
		"/kapis/global-monitoring/v1alpha1/regions/r1/namespaces/ns1/pods",
		"/kapis/global-monitoring/v1alpha1/regions/r1/namespaces/ns1/deployments",
		"/kapis/global-monitoring/v1alpha1/regions/r1/namespaces/ns1/statefulsets",
		"/kapis/global-monitoring/v1alpha1/regions/r1/namespaces/ns1/daemonsets",
		"/kapis/global-monitoring/v1alpha1/regions/r1/namespaces/ns1/workloads",
		"/kapis/global-monitoring/v1alpha1/status",
	}

	for _, p := range paths {
		req := httptest.NewRequest(http.MethodGet, p, nil)
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		require.NotEqual(t, http.StatusNotFound, rec.Code, "path %s should be registered", p)
	}
}

func TestRoutes_Ready_Healthy(t *testing.T) {
	cfg := &config.Config{
		APIPrefix:     "/kapis/global-monitoring/v1alpha1",
		PrometheusURL: "http://prom:9090",
	}
	srv, err := New(cfg, &prometheus.MockClient{}, auth.NewNoop())
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodGet, "/kapis/global-monitoring/v1alpha1/readyz", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
}

func TestRoutes_Ready_Unhealthy(t *testing.T) {
	cfg := &config.Config{
		APIPrefix:     "/kapis/global-monitoring/v1alpha1",
		PrometheusURL: "http://prom:9090",
	}
	srv, err := New(cfg, &prometheus.MockClient{InstantErr: fmt.Errorf("connection refused")}, auth.NewNoop())
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodGet, "/kapis/global-monitoring/v1alpha1/readyz", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	require.Equal(t, http.StatusServiceUnavailable, rec.Code)
}
