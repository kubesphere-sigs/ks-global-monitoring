package prometheus

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/config"
	"github.com/stretchr/testify/require"
)

func TestNewClient(t *testing.T) {
	cfg := &config.Config{
		PrometheusURL: "http://prom:9090",
		QueryTimeout:  10 * time.Second,
	}
	c, err := NewClient(cfg)
	require.NoError(t, err)
	require.NotNil(t, c)
}

func TestMockClient_InstantQuery(t *testing.T) {
	mock := &MockClient{
		InstantResponse: []Sample{{Metric: map[string]string{"fleet": "r1"}, Value: 42}},
	}
	res, err := mock.InstantQuery(context.Background(), "up")
	require.NoError(t, err)
	require.Len(t, res, 1)
	require.Equal(t, 42.0, res[0].Value)
	require.Equal(t, []string{"up"}, mock.InstantCalls)
}

func TestMockClient_InstantQueryByExpr(t *testing.T) {
	mock := &MockClient{
		InstantResults: map[string][]Sample{
			"foo": {{Metric: map[string]string{"a": "1"}, Value: 1}},
			"bar": {{Metric: map[string]string{"a": "2"}, Value: 2}},
		},
	}
	res, err := mock.InstantQuery(context.Background(), "bar")
	require.NoError(t, err)
	require.Equal(t, 2.0, res[0].Value)
}

func TestMockClient_RangeQueryError(t *testing.T) {
	mock := &MockClient{RangeErr: errors.New("prometheus down")}
	_, err := mock.RangeQuery(context.Background(), "up", time.Now().Add(-time.Hour), time.Now(), time.Minute)
	require.Error(t, err)
	require.Contains(t, err.Error(), "prometheus down")
}

func TestClient_InstantQuery(t *testing.T) {
	body := `{"status":"success","data":{"resultType":"vector","result":[{"metric":{"fleet":"r1"},"value":[1718630000,"12.5"]}]}}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/api/v1/query", r.URL.Path)
		require.Equal(t, "up", r.URL.Query().Get("query"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	c, err := NewClient(&config.Config{PrometheusURL: srv.URL, QueryTimeout: 5 * time.Second})
	require.NoError(t, err)

	samples, err := c.InstantQuery(context.Background(), "up")
	require.NoError(t, err)
	require.Len(t, samples, 1)
	require.Equal(t, "r1", samples[0].Metric["fleet"])
	require.Equal(t, int64(1718630000), samples[0].Timestamp.Unix())
	require.InDelta(t, 12.5, samples[0].Value, 1e-9)
}

func TestClient_InstantQueryNormalizesNonFiniteValues(t *testing.T) {
	body := `{"status":"success","data":{"resultType":"vector","result":[{"metric":{"fleet":"r1"},"value":[1718630000,"NaN"]},{"metric":{"fleet":"r2"},"value":[1718630000,"+Inf"]}]}}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	c, err := NewClient(&config.Config{PrometheusURL: srv.URL, QueryTimeout: 5 * time.Second})
	require.NoError(t, err)

	samples, err := c.InstantQuery(context.Background(), "up")
	require.NoError(t, err)
	require.Len(t, samples, 2)
	require.Zero(t, samples[0].Value)
	require.Zero(t, samples[1].Value)
}

func TestClient_RangeQuery(t *testing.T) {
	body := `{"status":"success","data":{"resultType":"matrix","result":[{"metric":{"cluster":"c1"},"values":[[1718626800,"1"],[1718630000,"2"]]}]}}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/api/v1/query_range", r.URL.Path)
		require.Equal(t, "up", r.URL.Query().Get("query"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	c, err := NewClient(&config.Config{PrometheusURL: srv.URL, QueryTimeout: 5 * time.Second})
	require.NoError(t, err)

	now := time.Now()
	series, err := c.RangeQuery(context.Background(), "up", now.Add(-time.Hour), now, 5*time.Minute)
	require.NoError(t, err)
	require.Len(t, series, 1)
	require.Equal(t, "c1", series[0].Metric["cluster"])
	require.Len(t, series[0].Points, 2)
	require.InDelta(t, 2.0, series[0].Points[1].Value, 1e-9)
}

func TestClient_LabelValues(t *testing.T) {
	body := `{"status":"success","data":{"result":["host","member-a"]}}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/api/v1/label/cluster/values", r.URL.Path)
		require.Equal(t, []string{`global_cluster_cpu_usage_cores{fleet="fleet-a"}`}, r.URL.Query()["match[]"])
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	c, err := NewClient(&config.Config{PrometheusURL: srv.URL, QueryTimeout: 5 * time.Second})
	require.NoError(t, err)

	values, err := c.LabelValues(context.Background(), "cluster", []string{`global_cluster_cpu_usage_cores{fleet="fleet-a"}`}, time.Unix(1000, 0), time.Unix(1600, 0))
	require.NoError(t, err)
	require.Equal(t, []string{"host", "member-a"}, values)
}

func TestClient_Series(t *testing.T) {
	body := `{"status":"success","data":{"result":[{"__name__":"global_cluster_cpu_usage_cores","fleet":"fleet-a","cluster":"host"}]}}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/api/v1/series", r.URL.Path)
		require.Equal(t, []string{`global_cluster_cpu_usage_cores{fleet="fleet-a"}`}, r.URL.Query()["match[]"])
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	c, err := NewClient(&config.Config{PrometheusURL: srv.URL, QueryTimeout: 5 * time.Second})
	require.NoError(t, err)

	series, err := c.Series(context.Background(), []string{`global_cluster_cpu_usage_cores{fleet="fleet-a"}`}, time.Unix(1000, 0), time.Unix(1600, 0))
	require.NoError(t, err)
	require.Equal(t, []map[string]string{{"fleet": "fleet-a", "cluster": "host"}}, series)
}

func TestClient_QueryError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"status":"error","error":"parse error"}`))
	}))
	defer srv.Close()

	c, err := NewClient(&config.Config{PrometheusURL: srv.URL, QueryTimeout: 5 * time.Second})
	require.NoError(t, err)

	_, err = c.InstantQuery(context.Background(), "bad")
	require.Error(t, err)
	require.Contains(t, err.Error(), "parse error")
}

func TestClient_WrongResultType(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"status":"success","data":{"resultType":"matrix","result":[]}}`))
	}))
	defer srv.Close()

	c, err := NewClient(&config.Config{PrometheusURL: srv.URL, QueryTimeout: 5 * time.Second})
	require.NoError(t, err)

	_, err = c.InstantQuery(context.Background(), "up")
	require.Error(t, err)
	require.Contains(t, err.Error(), "expected vector result")
}

func TestClient_PrometheusURLRequired(t *testing.T) {
	_, err := NewClient(&config.Config{PrometheusURL: "", QueryTimeout: 5 * time.Second})
	require.Error(t, err)
}
