package selfmetrics

import (
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSelfMetrics_RegistersRequiredMetrics(t *testing.T) {
	reg := prometheus.NewRegistry()
	sm := New(reg, "region-a")
	require.NotNil(t, sm)

	mf, err := reg.Gather()
	require.NoError(t, err)

	names := make(map[string]bool)
	for _, m := range mf {
		names[*m.Name] = true
	}

	for _, name := range []string{
		"global_region_adapter_up",
		"global_region_adapter_last_collect_timestamp_seconds",
		"global_region_adapter_last_successful_collect_timestamp_seconds",
		"global_region_adapter_collection_duration_seconds",
		"global_region_adapter_query_failure_total",
		"global_region_adapter_exported_series_total",
	} {
		assert.True(t, names[name], "metric %s should be registered", name)
	}
}

func TestSelfMetrics_RecordCollectionSuccess(t *testing.T) {
	reg := prometheus.NewRegistry()
	sm := New(reg, "region-a")
	start := time.Now()
	sm.RecordCollection("region-a", start, nil, 5)

	assert.True(t, sm.LastCycleOK())
	assert.Equal(t, 5, sm.ExportedSeries())
	assert.WithinDuration(t, start, sm.LastSuccess(), time.Second)
	assert.WithinDuration(t, start, sm.LastAttempt(), time.Second)
}

func TestSelfMetrics_RecordCollectionFailure(t *testing.T) {
	reg := prometheus.NewRegistry()
	sm := New(reg, "region-a")
	start := time.Now()
	sm.RecordCollection("region-a", start, assert.AnError, 0)

	assert.False(t, sm.LastCycleOK())
	assert.Zero(t, sm.ExportedSeries())
	assert.True(t, sm.LastSuccess().IsZero())
	assert.WithinDuration(t, start, sm.LastAttempt(), time.Second)
}
