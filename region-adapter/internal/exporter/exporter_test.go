package exporter

import (
	"strings"
	"testing"

	"github.com/Gentleelephant/global-support/region-adapter/internal/model"
	"github.com/Gentleelephant/global-support/region-adapter/internal/selfmetrics"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExporter_UpdateAndCollect(t *testing.T) {
	reg := prometheus.NewRegistry()
	sm := selfmetrics.New(reg, "region-a")
	exp := New(reg, sm, "region-a")

	exp.Update([]model.MetricSample{
		{Name: "global_region_cpu_usage_cores", Labels: map[string]string{"region": "region-a"}, Value: 42},
	})

	err := testutil.GatherAndCompare(reg, strings.NewReader(`
# HELP global_region_cpu_usage_cores Global summary metric global_region_cpu_usage_cores
# TYPE global_region_cpu_usage_cores gauge
global_region_cpu_usage_cores{region="region-a"} 42
`), "global_region_cpu_usage_cores")
	require.NoError(t, err)
}

func TestExporter_PreservesPreviousSnapshotOnNoUpdate(t *testing.T) {
	reg := prometheus.NewRegistry()
	sm := selfmetrics.New(reg, "region-a")
	exp := New(reg, sm, "region-a")

	exp.Update([]model.MetricSample{
		{Name: "global_region_cpu_usage_cores", Labels: map[string]string{"region": "region-a"}, Value: 42},
	})

	snap := exp.Snapshot()
	require.NotNil(t, snap)
	assert.Equal(t, 42.0, snap.Samples[0].Value)
}
