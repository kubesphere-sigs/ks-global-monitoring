package collector

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Gentleelephant/global-support/region-adapter/internal/exporter"
	"github.com/Gentleelephant/global-support/region-adapter/internal/model"
	"github.com/Gentleelephant/global-support/region-adapter/internal/selfmetrics"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCycle_CollectPassesSamplesToExporter(t *testing.T) {
	reg := prometheus.NewRegistry()
	sm := selfmetrics.New(reg, "region-a")
	exp := exporter.New(reg, sm, "region-a")

	query := func(ctx context.Context) ([]model.MetricSample, []string, error) {
		return []model.MetricSample{
			{Name: "global_region_cpu_usage_cores", Labels: map[string]string{"region": "region-a"}, Value: 7},
		}, nil, nil
	}

	c := NewCycle(query, exp, sm, "region-a")
	require.NoError(t, c.Collect(context.Background()))

	snap := exp.Snapshot()
	require.NotNil(t, snap)
	require.Len(t, snap.Samples, 1)
	assert.Equal(t, 7.0, snap.Samples[0].Value)
	assert.True(t, sm.LastCycleOK())
}

func TestCycle_CollectReportsFailure(t *testing.T) {
	reg := prometheus.NewRegistry()
	sm := selfmetrics.New(reg, "region-a")
	exp := exporter.New(reg, sm, "region-a")

	queryErr := errors.New("query failed")
	query := func(ctx context.Context) ([]model.MetricSample, []string, error) {
		return nil, nil, queryErr
	}

	c := NewCycle(query, exp, sm, "region-a")
	assert.ErrorIs(t, c.Collect(context.Background()), queryErr)
	assert.False(t, sm.LastCycleOK())
}

func TestCycle_CollectPartialFailureUpdatesSnapshot(t *testing.T) {
	reg := prometheus.NewRegistry()
	sm := selfmetrics.New(reg, "region-a")
	exp := exporter.New(reg, sm, "region-a")

	query := func(ctx context.Context) ([]model.MetricSample, []string, error) {
		return []model.MetricSample{
			{Name: "global_region_cpu_usage_cores", Labels: map[string]string{"region": "region-a"}, Value: 3},
		}, []string{"control_plane"}, nil
	}

	c := NewCycle(query, exp, sm, "region-a")
	require.NoError(t, c.Collect(context.Background()))

	snap := exp.Snapshot()
	require.NotNil(t, snap)
	require.Len(t, snap.Samples, 1)
	assert.Equal(t, 3.0, snap.Samples[0].Value)
	assert.False(t, sm.LastCycleOK())
	assert.True(t, sm.LastSuccess().After(time.Time{}))
}

func TestCycle_CollectPartialFailurePreservesPreviousSnapshot(t *testing.T) {
	reg := prometheus.NewRegistry()
	sm := selfmetrics.New(reg, "region-a")
	exp := exporter.New(reg, sm, "region-a")

	calls := 0
	query := func(ctx context.Context) ([]model.MetricSample, []string, error) {
		calls++
		if calls == 1 {
			return []model.MetricSample{
				{Name: "global_region_cpu_usage_cores", Labels: map[string]string{"region": "region-a"}, Value: 7},
			}, nil, nil
		}
		return []model.MetricSample{
			{Name: "global_region_cpu_usage_cores", Labels: map[string]string{"region": "region-a"}, Value: 3},
		}, []string{"control_plane"}, nil
	}

	c := NewCycle(query, exp, sm, "region-a")
	require.NoError(t, c.Collect(context.Background()))
	require.NoError(t, c.Collect(context.Background()))

	snap := exp.Snapshot()
	require.NotNil(t, snap)
	require.Len(t, snap.Samples, 1)
	assert.Equal(t, 7.0, snap.Samples[0].Value)
	assert.False(t, sm.LastCycleOK())
}
