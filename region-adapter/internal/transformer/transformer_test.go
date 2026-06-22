package transformer

import (
	"testing"

	"github.com/Gentleelephant/global-support/region-adapter/internal/model"
	"github.com/stretchr/testify/require"
)

func TestTransformInjectsFleetWhenMissing(t *testing.T) {
	xf := New("fleet-a")
	samples, err := xf.Transform("global_fleet_cpu_usage_cores", []model.MetricSample{
		{Name: "node_cpu_seconds_total", Labels: map[string]string{"cluster": "host", "zone": "host"}, Value: 1},
	}, []string{"fleet", "cluster", "zone"})

	require.NoError(t, err)
	require.Len(t, samples, 1)
	require.Equal(t, "global_fleet_cpu_usage_cores", samples[0].Name)
	require.Equal(t, "fleet-a", samples[0].Labels["fleet"])
	require.Equal(t, "host", samples[0].Labels["cluster"])
	require.Equal(t, "host", samples[0].Labels["zone"])
}

func TestTransformRejectsMissingRequiredLabels(t *testing.T) {
	xf := New("fleet-a")
	_, err := xf.Transform("global_cluster_cpu_usage_cores", []model.MetricSample{
		{Name: "node_cpu_seconds_total", Labels: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "host"}, Value: 1},
	}, []string{"fleet", "zone", "cluster", "component"})

	require.Error(t, err)
	require.Contains(t, err.Error(), "all 1 samples")
}

func TestTransformDropsHighCardinalityLabels(t *testing.T) {
	xf := New("fleet-a")
	samples, err := xf.Transform("global_node_cpu_usage_cores", []model.MetricSample{
		{
			Name: "node_cpu_seconds_total",
			Labels: map[string]string{
				"fleet":     "fleet-a",
				"zone":      "host",
				"cluster":   "host",
				"node":      "node-a",
				"instance":  "10.0.0.1:10250",
				"container": "kube-apiserver",
				"uid":       "pod-uid",
				"job":       "kube-etcd",
				"unknown":   "drop-me",
			},
			Value: 1,
		},
	}, []string{"fleet", "zone", "cluster", "node"})

	require.NoError(t, err)
	require.Len(t, samples, 1)
	require.Equal(t, map[string]string{
		"fleet":   "fleet-a",
		"zone":    "host",
		"cluster": "host",
		"node":    "node-a",
	}, samples[0].Labels)
}

func TestTransform_PreservesJobIdentityOnlyForJobMetrics(t *testing.T) {
	xf := New("fleet-a")
	samples, err := xf.Transform("global_job_info", []model.MetricSample{
		{
			Labels: map[string]string{
				"cluster":   "c1",
				"namespace": "ns1",
				"job":       "job-a",
			},
			Value: 1,
		},
	}, []string{"fleet", "zone", "cluster", "namespace", "job"})

	require.NoError(t, err)
	require.Len(t, samples, 1)
	require.Equal(t, "job-a", samples[0].Labels["job"])
}

func TestTransform_GlobalJobInfoDropsRawJobNameAfterPromQLNormalization(t *testing.T) {
	xf := New("fleet-a")
	samples, err := xf.Transform("global_job_info", []model.MetricSample{
		{
			Labels: map[string]string{
				"cluster":   "c1",
				"namespace": "ns1",
				"job_name":  "job-a",
				"job":       "job-a",
			},
			Value: 1,
		},
	}, []string{"fleet", "zone", "cluster", "namespace", "job"})

	require.NoError(t, err)
	require.Len(t, samples, 1)
	require.Equal(t, "job-a", samples[0].Labels["job"])
	require.NotContains(t, samples[0].Labels, "job_name")
}

func TestTransform_DropsServiceIdentityForNonServiceMetrics(t *testing.T) {
	xf := New("fleet-a")
	samples, err := xf.Transform("global_fleet_cpu_usage_cores", []model.MetricSample{
		{
			Labels: map[string]string{
				"service": "prometheus-k8s",
			},
			Value: 1,
		},
	}, []string{"fleet"})

	require.NoError(t, err)
	require.Len(t, samples, 1)
	require.NotContains(t, samples[0].Labels, "service")
}

func TestTransform_PreservesServiceIdentityForServiceMetrics(t *testing.T) {
	xf := New("fleet-a")
	samples, err := xf.Transform("global_service_info", []model.MetricSample{
		{
			Labels: map[string]string{
				"cluster":   "c1",
				"namespace": "ns1",
				"service":   "svc-a",
			},
			Value: 1,
		},
	}, []string{"fleet", "zone", "cluster", "namespace", "service"})

	require.NoError(t, err)
	require.Len(t, samples, 1)
	require.Equal(t, "svc-a", samples[0].Labels["service"])
}

func TestTransformPreservesAllowedOptionalLabels(t *testing.T) {
	xf := New("fleet-a")
	samples, err := xf.Transform("global_rank_candidate_cpu_usage", []model.MetricSample{
		{
			Name: "global_rank_candidate_cpu_usage",
			Labels: map[string]string{
				"fleet":         "fleet-a",
				"zone":          "host",
				"cluster":       "host",
				"workspace":     "ws-a",
				"namespace":     "ns-a",
				"component":     "apiserver",
				"node_role":     "worker",
				"resource_type": "cpu",
				"rank_type":     "usage",
			},
			Value: 1,
		},
	}, []string{"fleet", "zone", "cluster", "rank_type"})

	require.NoError(t, err)
	require.Len(t, samples, 1)
	require.Equal(t, map[string]string{
		"fleet":         "fleet-a",
		"zone":          "host",
		"cluster":       "host",
		"workspace":     "ws-a",
		"namespace":     "ns-a",
		"component":     "apiserver",
		"node_role":     "worker",
		"resource_type": "cpu",
		"rank_type":     "usage",
	}, samples[0].Labels)
}

func TestTransformKeepsFleetAlreadyPresent(t *testing.T) {
	xf := New("fleet-a")
	samples, err := xf.Transform("global_fleet_cpu_usage_cores", []model.MetricSample{
		{Name: "node_cpu_seconds_total", Labels: map[string]string{"fleet": "fleet-b", "cluster": "host"}, Value: 1},
	}, []string{"fleet", "cluster"})

	require.NoError(t, err)
	require.Len(t, samples, 1)
	require.Equal(t, "fleet-b", samples[0].Labels["fleet"])
}

// --- Zone fallback ---

func TestTransform_ZoneFallbackFromCluster(t *testing.T) {
	xf := New("fleet-a")
	samples, err := xf.Transform("global_zone_cpu_usage_cores", []model.MetricSample{
		{Name: "", Labels: map[string]string{"cluster": "c1"}, Value: 1},
	}, []string{"fleet", "zone", "cluster"})

	require.NoError(t, err)
	require.Len(t, samples, 1)
	require.Equal(t, "c1", samples[0].Labels["zone"])
}

func TestTransform_ZoneFallbackDoesNotOverrideExisting(t *testing.T) {
	xf := New("fleet-a")
	samples, err := xf.Transform("global_zone_cpu_usage_cores", []model.MetricSample{
		{Name: "", Labels: map[string]string{"cluster": "c1", "zone": "z1"}, Value: 1},
	}, []string{"fleet", "zone", "cluster"})

	require.NoError(t, err)
	require.Len(t, samples, 1)
	require.Equal(t, "z1", samples[0].Labels["zone"])
}

// --- Node mapping from instance ---

func TestTransform_NodeDefaultsToInstance(t *testing.T) {
	xf := New("fleet-a")
	samples, err := xf.Transform("global_node_cpu_usage_cores", []model.MetricSample{
		{
			Name:   "",
			Labels: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1", "instance": "node-1:10250"},
			Value:  1,
		},
	}, []string{"fleet", "zone", "cluster", "node"})

	require.NoError(t, err)
	require.Len(t, samples, 1)
	// node is set from instance, but instance is dropped at the end.
	require.Equal(t, "node-1:10250", samples[0].Labels["node"])
	require.Empty(t, samples[0].Labels["instance"])
}

func TestTransform_NodeMappingDoesNotOverrideExisting(t *testing.T) {
	xf := New("fleet-a")
	samples, err := xf.Transform("global_node_cpu_usage_cores", []model.MetricSample{
		{
			Name:   "",
			Labels: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1", "node": "existing-node", "instance": "node-1:10250"},
			Value:  1,
		},
	}, []string{"fleet", "zone", "cluster", "node"})

	require.NoError(t, err)
	require.Len(t, samples, 1)
	require.Equal(t, "existing-node", samples[0].Labels["node"])
}

// --- Component injection ---

func TestTransform_ComponentInjectionForEtcd(t *testing.T) {
	xf := New("fleet-a")
	samples, err := xf.Transform("global_etcd_up", []model.MetricSample{
		{Name: "", Labels: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1"}, Value: 1},
	}, []string{"fleet", "zone", "cluster", "component"})

	require.NoError(t, err)
	require.Len(t, samples, 1)
	require.Equal(t, "etcd", samples[0].Labels["component"])
}

func TestTransform_ComponentInjectionForAPIServer(t *testing.T) {
	xf := New("fleet-a")
	samples, err := xf.Transform("global_apiserver_request_qps", []model.MetricSample{
		{Name: "", Labels: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1"}, Value: 1},
	}, []string{"fleet", "zone", "cluster", "component"})

	require.NoError(t, err)
	require.Len(t, samples, 1)
	require.Equal(t, "apiserver", samples[0].Labels["component"])
}

func TestTransform_ComponentInjectionForScheduler(t *testing.T) {
	xf := New("fleet-a")
	samples, err := xf.Transform("global_scheduler_schedule_attempts_total", []model.MetricSample{
		{Name: "", Labels: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1"}, Value: 1},
	}, []string{"fleet", "zone", "cluster", "component"})

	require.NoError(t, err)
	require.Len(t, samples, 1)
	require.Equal(t, "scheduler", samples[0].Labels["component"])
}

func TestTransform_ComponentInjectionRejectsMissingComponentInRequired(t *testing.T) {
	// When component is required but the metric is not a control-plane metric,
	// the record should be rejected because component label is not injected.
	xf := New("fleet-a")
	_, err := xf.Transform("global_fleet_cpu_usage_cores", []model.MetricSample{
		{Name: "", Labels: map[string]string{"fleet": "fleet-a"}, Value: 1},
	}, []string{"fleet", "component"})

	require.Error(t, err)
}

// --- Namespace cleanup ---

func TestTransform_NamespaceCleanedForNodeMetrics(t *testing.T) {
	xf := New("fleet-a")
	samples, err := xf.Transform("global_node_cpu_usage_cores", []model.MetricSample{
		{
			Name:   "",
			Labels: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1", "node": "n1", "namespace": "kube-system"},
			Value:  1,
		},
	}, []string{"fleet", "zone", "cluster", "node"})

	require.NoError(t, err)
	require.Len(t, samples, 1)
	require.Empty(t, samples[0].Labels["namespace"])
}

func TestTransform_NamespaceCleanedForControlPlaneMetrics(t *testing.T) {
	xf := New("fleet-a")
	samples, err := xf.Transform("global_etcd_up", []model.MetricSample{
		{
			Name:   "",
			Labels: map[string]string{"fleet": "fleet-a", "zone": "z1", "cluster": "c1", "namespace": "kube-system"},
			Value:  1,
		},
	}, []string{"fleet", "zone", "cluster", "component"})

	require.NoError(t, err)
	require.Len(t, samples, 1)
	require.Empty(t, samples[0].Labels["namespace"])
	require.Equal(t, "etcd", samples[0].Labels["component"])
}

func TestTransform_NamespacePreservedForWorkspaceMetrics(t *testing.T) {
	xf := New("fleet-a")
	samples, err := xf.Transform("global_namespace_cpu_used_cores", []model.MetricSample{
		{
			Name:   "",
			Labels: map[string]string{"fleet": "fleet-a", "workspace": "ws-a", "namespace": "ns1"},
			Value:  1,
		},
	}, []string{"fleet", "workspace", "namespace"})

	require.NoError(t, err)
	require.Len(t, samples, 1)
	require.Equal(t, "ns1", samples[0].Labels["namespace"])
}

// --- Full pipeline integration ---

func TestTransform_ZoneAndNodeNormalizationFullPipeline(t *testing.T) {
	// Simulate a realistic node metric sample where PromQL returns
	// cluster and instance but no zone or node labels.
	xf := New("fleet-a")
	samples, err := xf.Transform("global_node_cpu_usage_cores", []model.MetricSample{
		{
			Name:   "node_cpu_seconds_total",
			Labels: map[string]string{"cluster": "c1", "instance": "node-1:10250", "namespace": "kube-system", "job": "node-exporter"},
			Value:  0.5,
		},
	}, []string{"fleet", "zone", "cluster", "node"})

	require.NoError(t, err)
	require.Len(t, samples, 1)
	require.Equal(t, map[string]string{
		"fleet":   "fleet-a",
		"zone":    "c1",
		"cluster": "c1",
		"node":    "node-1:10250",
	}, samples[0].Labels)
}

// --- Edge cases ---

func TestTransform_EmptySamples(t *testing.T) {
	xf := New("fleet-a")
	samples, err := xf.Transform("global_fleet_cpu_usage_cores", nil, []string{"fleet"})
	require.NoError(t, err)
	require.Empty(t, samples)
}

func TestTransform_EmptyLabelsMap(t *testing.T) {
	xf := New("fleet-a")
	samples, err := xf.Transform("global_fleet_cpu_usage_cores", []model.MetricSample{
		{Name: "", Value: 42},
	}, []string{"fleet"})

	require.NoError(t, err)
	require.Len(t, samples, 1)
	require.Equal(t, 42.0, samples[0].Value)
	require.Equal(t, "fleet-a", samples[0].Labels["fleet"])
}

func TestTransform_RejectsMissingFleetInNonFleetMetric(t *testing.T) {
	// If a metric requires cluster but the region, zone, and cluster labels
	// are all missing, it should be rejected.
	xf := New("fleet-a")
	_, err := xf.Transform("global_cluster_cpu_usage_cores", []model.MetricSample{
		{Name: "", Labels: map[string]string{}, Value: 1},
	}, []string{"fleet", "zone", "cluster"})

	require.Error(t, err)
	require.Contains(t, err.Error(), "all 1 samples")
}
