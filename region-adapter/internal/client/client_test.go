package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestClientQueryBuildsPrometheusInstantQuery(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/api/v1/query", r.URL.Path)
		require.Equal(t, "up{job=\"kube-etcd\"}", r.URL.Query().Get("query"))
		require.NotEmpty(t, r.URL.Query().Get("time"))
		require.Equal(t, "GET", r.Method)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success","data":{"resultType":"vector","result":[{"metric":{"cluster":"host","__name__":"up"},"value":[1718611200,"1"]}]}}`))
	}))
	defer ts.Close()

	c := New(ts.URL, time.Second)
	samples, err := c.Query(context.Background(), `up{job="kube-etcd"}`)
	require.NoError(t, err)
	require.Len(t, samples, 1)
	require.Equal(t, "up", samples[0].Name)
	require.Equal(t, map[string]string{"cluster": "host"}, samples[0].Labels)
	require.Equal(t, 1.0, samples[0].Value)
}

func TestClientQueryRejectsPrometheusErrorStatus(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"error","error":"exec: expression evaluation failed"}`))
	}))
	defer ts.Close()

	c := New(ts.URL, time.Second)
	_, err := c.Query(context.Background(), "bad expr")
	require.Error(t, err)
	require.Contains(t, err.Error(), "query failed")
	require.Contains(t, err.Error(), "expression evaluation failed")
}

func TestClientQueryRejectsHTTPErrorStatus(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
	}))
	defer ts.Close()

	c := New(ts.URL, time.Second)
	_, err := c.Query(context.Background(), "up")
	require.Error(t, err)
	require.Contains(t, err.Error(), "unexpected status 401")
	require.Contains(t, err.Error(), "unauthorized")
}

func TestClientQueryDecodesEmptyVector(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success","data":{"resultType":"vector","result":[]}}`))
	}))
	defer ts.Close()

	c := New(ts.URL, time.Second)
	samples, err := c.Query(context.Background(), "up")
	require.NoError(t, err)
	require.Empty(t, samples)
}

func TestClientQuerySkipsMalformedVectorSamples(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success","data":{"resultType":"vector","result":[
			{"metric":{"cluster":"host"},"value":[1718611200,"1"]},
			{"metric":{"cluster":"bad"},"value":[1718611200]},
			{"metric":{"cluster":"bad"},"value":[1718611200,"not-a-number"]},
			{"metric":{"cluster":"bad"},"value":"not-a-vector"}
		]}}`))
	}))
	defer ts.Close()

	c := New(ts.URL, time.Second)
	samples, err := c.Query(context.Background(), "up")
	require.NoError(t, err)
	require.Len(t, samples, 1)
	require.Equal(t, "host", samples[0].Labels["cluster"])
}

func TestDecodeVectorValueNormalizesNonFiniteValues(t *testing.T) {
	for _, raw := range []string{`[1718611200,"NaN"]`, `[1718611200,"+Inf"]`, `[1718611200,"-Inf"]`} {
		value, err := decodeVectorValue([]byte(raw))
		require.NoError(t, err)
		require.Zero(t, value)
	}
}

func TestClientQueryPropagatesContextCancellation(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer ts.Close()

	c := New(ts.URL, time.Second)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := c.Query(ctx, "up")
	require.Error(t, err)
	require.Contains(t, strings.ToLower(err.Error()), "context canceled")
}
