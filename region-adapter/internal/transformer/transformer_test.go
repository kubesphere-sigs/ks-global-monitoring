package transformer

import (
	"testing"

	"github.com/Gentleelephant/global-support/region-adapter/internal/model"
	"github.com/stretchr/testify/require"
)

func TestTransformInjectsFleetWhenMissing(t *testing.T) {
	xf := New("fleet-a")
	samples, err := xf.Transform("global_fleet_cpu_usage_cores", []model.MetricSample{
		{Name: "node_cpu_seconds_total", Labels: map[string]string{"cluster": "host"}, Value: 1},
	}, []string{"fleet", "cluster"})

	require.NoError(t, err)
	require.Len(t, samples, 1)
	require.Equal(t, "global_fleet_cpu_usage_cores", samples[0].Name)
	require.Equal(t, "fleet-a", samples[0].Labels["fleet"])
	require.Equal(t, "host", samples[0].Labels["cluster"])
}

func TestTransformRejectsMissingRequiredLabels(t *testing.T) {
	xf := New("fleet-a")
	_, err := xf.Transform("global_cluster_cpu_usage_cores", []model.MetricSample{
		{Name: "node_cpu_seconds_total", Labels: map[string]string{"fleet": "fleet-a", "cluster": "host"}, Value: 1},
	}, []string{"fleet", "cluster", "component"})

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
	}, []string{"fleet", "cluster", "node"})

	require.NoError(t, err)
	require.Len(t, samples, 1)
	require.Equal(t, map[string]string{
		"fleet":   "fleet-a",
		"cluster": "host",
		"node":    "node-a",
	}, samples[0].Labels)
}

func TestTransformPreservesAlertLabels(t *testing.T) {
	xf := New("fleet-a")
	samples, err := xf.Transform("global_alerts", []model.MetricSample{
		{
			Name: "ALERTS",
			Labels: map[string]string{
				"__name__":    "ALERTS",
				"alertname":   "Watchdog",
				"alertstate":  "firing",
				"severity":    "info",
				"cluster":     "host",
				"namespace":   "extension-whizard-alerting",
				"pod":         "ruler-0",
				"container":   "ruler",
				"uid":         "pod-uid",
				"instance":    "10.0.0.1:10902",
				"job":         "ruler-whizard-alerting-0-operated",
				"rule_group":  "general-rules",
				"rule_id":     "rule-1",
				"rule_level":  "global",
				"rule_type":   "custom",
				"alerttype":   "metric",
				"empty_label": "",
			},
			Value: 1,
		},
	}, []string{"fleet", "severity", "alertstate"})

	require.NoError(t, err)
	require.Len(t, samples, 1)
	require.Equal(t, "global_alerts", samples[0].Name)
	require.Equal(t, "fleet-a", samples[0].Labels["fleet"])
	require.Equal(t, "ruler", samples[0].Labels["container"])
	require.Equal(t, "pod-uid", samples[0].Labels["uid"])
	require.Equal(t, "10.0.0.1:10902", samples[0].Labels["instance"])
	require.Equal(t, "ruler-whizard-alerting-0-operated", samples[0].Labels["job"])
	require.NotContains(t, samples[0].Labels, "__name__")
	require.NotContains(t, samples[0].Labels, "empty_label")
}

func TestTransformPreservesAllowedOptionalLabels(t *testing.T) {
	xf := New("fleet-a")
	samples, err := xf.Transform("global_rank_candidate_cpu_usage", []model.MetricSample{
		{
			Name: "global_rank_candidate_cpu_usage",
			Labels: map[string]string{
				"fleet":         "fleet-a",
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
	}, []string{"fleet", "cluster", "rank_type"})

	require.NoError(t, err)
	require.Len(t, samples, 1)
	require.Equal(t, map[string]string{
		"fleet":         "fleet-a",
		"cluster":       "host",
		"workspace":     "ws-a",
		"namespace":     "ns-a",
		"component":     "apiserver",
		"node_role":     "worker",
		"resource_type": "cpu",
		"rank_type":     "usage",
	}, samples[0].Labels)
}

func TestTransformPreservesQuotaResourceAndDropsSourceLabels(t *testing.T) {
	xf := New("fleet-a")
	samples, err := xf.Transform("global_workspace_resourcequota_hard", []model.MetricSample{
		{
			Name: "kubesphere_resourcequota_hard",
			Labels: map[string]string{
				"cluster":                "host",
				"workspace":              "system-workspace",
				"resource":               "requests.cpu",
				"resourcequota":          "system-workspace",
				"type":                   "hard",
				"customresource_group":   "quota.kubesphere.io",
				"customresource_kind":    "ResourceQuota",
				"customresource_version": "v1alpha2",
				"instance":               "10.0.0.1:8080",
				"job":                    "kube-state-metrics",
				"prometheus":             "kubesphere-monitoring-system/k8s",
			},
			Value: 3,
		},
	}, []string{"fleet", "cluster", "workspace", "resource"})

	require.NoError(t, err)
	require.Len(t, samples, 1)
	require.Equal(t, map[string]string{
		"fleet":     "fleet-a",
		"cluster":   "host",
		"workspace": "system-workspace",
		"resource":  "requests.cpu",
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

func TestTransformNodeDefaultsToInstance(t *testing.T) {
	xf := New("fleet-a")
	samples, err := xf.Transform("global_node_cpu_usage_cores", []model.MetricSample{
		{
			Name:   "",
			Labels: map[string]string{"fleet": "fleet-a", "cluster": "c1", "instance": "node-1:10250"},
			Value:  1,
		},
	}, []string{"fleet", "cluster", "node"})

	require.NoError(t, err)
	require.Len(t, samples, 1)
	require.Equal(t, "node-1:10250", samples[0].Labels["node"])
	require.Empty(t, samples[0].Labels["instance"])
}

func TestTransformComponentInjectionForControlPlaneMetrics(t *testing.T) {
	xf := New("fleet-a")

	tests := []struct {
		name      string
		metric    string
		component string
	}{
		{name: "etcd", metric: "global_etcd_up", component: "etcd"},
		{name: "apiserver", metric: "global_apiserver_request_qps", component: "apiserver"},
		{name: "scheduler", metric: "global_scheduler_schedule_attempts_total", component: "scheduler"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			samples, err := xf.Transform(tc.metric, []model.MetricSample{
				{Name: "", Labels: map[string]string{"fleet": "fleet-a", "cluster": "c1"}, Value: 1},
			}, []string{"fleet", "cluster", "component"})

			require.NoError(t, err)
			require.Len(t, samples, 1)
			require.Equal(t, tc.component, samples[0].Labels["component"])
		})
	}
}

func TestTransformNamespaceCleanup(t *testing.T) {
	xf := New("fleet-a")

	nodeSamples, err := xf.Transform("global_node_cpu_usage_cores", []model.MetricSample{
		{Name: "", Labels: map[string]string{"fleet": "fleet-a", "cluster": "c1", "node": "n1", "namespace": "kube-system"}, Value: 1},
	}, []string{"fleet", "cluster", "node"})
	require.NoError(t, err)
	require.Empty(t, nodeSamples[0].Labels["namespace"])

	cpSamples, err := xf.Transform("global_etcd_up", []model.MetricSample{
		{Name: "", Labels: map[string]string{"fleet": "fleet-a", "cluster": "c1", "namespace": "kube-system"}, Value: 1},
	}, []string{"fleet", "cluster", "component"})
	require.NoError(t, err)
	require.Empty(t, cpSamples[0].Labels["namespace"])
	require.Equal(t, "etcd", cpSamples[0].Labels["component"])
}

func TestTransformFullPipelineNodeNormalization(t *testing.T) {
	xf := New("fleet-a")
	samples, err := xf.Transform("global_node_cpu_usage_cores", []model.MetricSample{
		{
			Name:   "node_cpu_seconds_total",
			Labels: map[string]string{"cluster": "c1", "instance": "node-1:10250", "namespace": "kube-system"},
			Value:  0.5,
		},
	}, []string{"fleet", "cluster", "node"})

	require.NoError(t, err)
	require.Len(t, samples, 1)
	require.Equal(t, map[string]string{
		"fleet":   "fleet-a",
		"cluster": "c1",
		"node":    "node-1:10250",
	}, samples[0].Labels)
}

func TestTransformEmptySamples(t *testing.T) {
	xf := New("fleet-a")
	samples, err := xf.Transform("global_fleet_cpu_usage_cores", nil, []string{"fleet"})
	require.NoError(t, err)
	require.Empty(t, samples)
}

func TestTransformEmptyLabelsMap(t *testing.T) {
	xf := New("fleet-a")
	samples, err := xf.Transform("global_fleet_cpu_usage_cores", []model.MetricSample{
		{Name: "", Value: 42},
	}, []string{"fleet"})

	require.NoError(t, err)
	require.Len(t, samples, 1)
	require.Equal(t, 42.0, samples[0].Value)
	require.Equal(t, "fleet-a", samples[0].Labels["fleet"])
}

func TestTransformRejectsMissingCluster(t *testing.T) {
	xf := New("fleet-a")
	_, err := xf.Transform("global_cluster_cpu_usage_cores", []model.MetricSample{
		{Name: "", Labels: map[string]string{}, Value: 1},
	}, []string{"fleet", "cluster"})

	require.Error(t, err)
	require.Contains(t, err.Error(), "all 1 samples")
}
