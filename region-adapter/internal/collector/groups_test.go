package collector

import (
	"testing"

	"github.com/Gentleelephant/global-support/region-adapter/internal/model"
	"github.com/Gentleelephant/global-support/region-adapter/internal/transformer"
	"github.com/stretchr/testify/assert"
)

func TestRewriteWorkspaceNamespace_PropagatesWorkspaceFromJoin(t *testing.T) {
	raw := []model.MetricSample{
		{
			Name:   "global_workspace_cpu_used_cores",
			Labels: map[string]string{"cluster": "c1", "label_kubesphere_io_workspace": "ws-a"},
			Value:  1.5,
		},
	}

	out := rewriteWorkspaceNamespace(raw, "global_workspace_cpu_used_cores", "workspace_usage")
	assert.Len(t, out, 1)
	assert.Equal(t, "ws-a", out[0].Labels["workspace"])
	assert.Equal(t, "c1", out[0].Labels["cluster"])
	assert.Empty(t, out[0].Labels["label_kubesphere_io_workspace"])
	assert.Empty(t, out[0].Labels["namespace"])
}

func TestRewriteWorkspaceNamespace_MapsNamespaceToWorkspace(t *testing.T) {
	raw := []model.MetricSample{
		{
			Name:   "global_namespace_cpu_used_cores",
			Labels: map[string]string{"cluster": "c1", "namespace": "ns1", "label_kubesphere_io_workspace": "ws-a"},
			Value:  0.5,
		},
	}

	out := rewriteWorkspaceNamespace(raw, "global_namespace_cpu_used_cores", "namespace_usage")
	assert.Len(t, out, 1)
	assert.Equal(t, "ws-a", out[0].Labels["workspace"])
	assert.Equal(t, "ns1", out[0].Labels["namespace"])
	assert.Equal(t, "c1", out[0].Labels["cluster"])
	assert.Empty(t, out[0].Labels["label_kubesphere_io_workspace"])
}

func TestRewriteWorkspaceNamespace_RejectsMissingNamespace(t *testing.T) {
	raw := []model.MetricSample{
		{
			Name:   "global_namespace_cpu_used_cores",
			Labels: map[string]string{"cluster": "c1", "label_kubesphere_io_workspace": "ws-a"},
			Value:  0.5,
		},
	}

	out := rewriteWorkspaceNamespace(raw, "global_namespace_cpu_used_cores", "namespace_usage")
	assert.Empty(t, out)
}

func TestRewriteWorkspaceNamespace_FallsBackToUnknown(t *testing.T) {
	raw := []model.MetricSample{
		{
			Name:   "global_namespace_cpu_used_cores",
			Labels: map[string]string{"cluster": "c1", "namespace": "ns1"},
			Value:  0.5,
		},
	}

	out := rewriteWorkspaceNamespace(raw, "global_namespace_cpu_used_cores", "namespace_usage")
	assert.Len(t, out, 1)
	assert.Equal(t, "unknown", out[0].Labels["workspace"])
}

func TestRewriteWorkspaceNamespace_WithTransformer_EnforcesRequiredLabels(t *testing.T) {
	raw := []model.MetricSample{
		{
			Name:   "global_namespace_cpu_used_cores",
			Labels: map[string]string{"cluster": "c1", "namespace": "ns1", "label_kubesphere_io_workspace": "ws-a", "pod": "should-drop"},
			Value:  0.5,
		},
	}

	xf := transformer.New("region-a")
	rewritten := rewriteWorkspaceNamespace(raw, "global_namespace_cpu_used_cores", "namespace_usage")
	converted, err := xf.Transform("global_namespace_cpu_used_cores", rewritten, []string{"region", "workspace", "namespace"})
	assert.NoError(t, err)
	assert.Len(t, converted, 1)
	assert.Equal(t, "region-a", converted[0].Labels["region"])
	assert.Equal(t, "ws-a", converted[0].Labels["workspace"])
	assert.Equal(t, "ns1", converted[0].Labels["namespace"])
	assert.Equal(t, "c1", converted[0].Labels["cluster"])
	assert.Empty(t, converted[0].Labels["label_kubesphere_io_workspace"])
	assert.Empty(t, converted[0].Labels["pod"])
}

func TestRewriteWorkspaceNamespace_AllowsWorkspaceWithoutNamespace(t *testing.T) {
	raw := []model.MetricSample{
		{
			Name:   "global_workspace_cpu_used_cores",
			Labels: map[string]string{"cluster": "c1", "label_kubesphere_io_workspace": "ws-a"},
			Value:  1.5,
		},
	}

	xf := transformer.New("region-a")
	rewritten := rewriteWorkspaceNamespace(raw, "global_workspace_cpu_used_cores", "workspace_usage")
	converted, err := xf.Transform("global_workspace_cpu_used_cores", rewritten, []string{"region", "workspace"})
	assert.NoError(t, err)
	assert.Len(t, converted, 1)
	assert.Equal(t, "ws-a", converted[0].Labels["workspace"])
	assert.NotContains(t, converted[0].Labels, "namespace")
}

func TestRewriteWorkspaceNamespace_ZoneFallbackPreservesClusterDimension(t *testing.T) {
	raw := []model.MetricSample{
		{
			Name:   "global_cluster_cpu_usage_cores",
			Labels: map[string]string{"cluster": "c1"},
			Value:  1.5,
		},
	}

	out := rewriteWorkspaceNamespace(raw, "global_cluster_cpu_usage_cores", "cluster_resources")
	assert.Len(t, out, 1)
	assert.Equal(t, "c1", out[0].Labels["cluster"])
	assert.Empty(t, out[0].Labels["zone"])
}
