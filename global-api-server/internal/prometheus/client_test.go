package prometheus

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Gentleelephant/global-support/global-api-server/internal/config"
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
	require.Contains(t, err.Error(), "prometheus down")
}
