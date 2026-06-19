package collector

import (
	"context"
	"strings"
	"testing"

	"github.com/Gentleelephant/global-support/region-adapter/internal/model"
	"github.com/Gentleelephant/global-support/region-adapter/internal/transformer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

func TestSelectGroups_ReturnsAllWhenNamesEmpty(t *testing.T) {
	all := DefaultMetricGroups()
	selected := SelectGroups(all, nil)
	assert.Len(t, selected, len(all))
}

func TestSelectGroups_FiltersByName(t *testing.T) {
	all := DefaultMetricGroups()
	selected := SelectGroups(all, []string{"platform_overview", "control_plane"})
	assert.Len(t, selected, 2)
	assert.Equal(t, "platform_overview", selected[0].Name)
	assert.Equal(t, "control_plane", selected[1].Name)
}

func TestSelectGroups_IgnoresUnknownNames(t *testing.T) {
	all := DefaultMetricGroups()
	selected := SelectGroups(all, []string{"platform_overview", "unknown_group"})
	assert.Len(t, selected, 1)
	assert.Equal(t, "platform_overview", selected[0].Name)
}

func TestDefaultMetricGroups_NodeUsageNormalizesInstanceToNode(t *testing.T) {
	groups := SelectGroups(DefaultMetricGroups(), []string{"node_summary"})
	require.Len(t, groups, 1)

	exprs := map[string]string{}
	for _, q := range groups[0].Queries {
		exprs[q.Name] = q.Expr
	}

	assert.Contains(t, exprs["global_node_cpu_usage_cores"], "label_replace")
	assert.Contains(t, exprs["global_node_cpu_usage_cores"], "\"node\"")
	assert.Contains(t, exprs["global_node_memory_usage_bytes"], "label_replace")
	assert.Contains(t, exprs["global_node_memory_usage_bytes"], "\"node\"")
}

func TestDefaultMetricGroups_DeduplicatesNamespaceWorkspaceLabels(t *testing.T) {
	groups := SelectGroups(DefaultMetricGroups(), []string{"workspace_usage", "namespace_usage"})
	require.Len(t, groups, 2)

	for _, group := range groups {
		for _, query := range group.Queries {
			assert.Contains(t, query.Expr, namespaceWorkspaceLabels, query.Name)
			assert.Equal(t, 1, strings.Count(query.Expr, "kube_namespace_labels"), query.Name)
		}
	}
}

func TestDefaultMetricGroups_UsesContainerResourceMetrics(t *testing.T) {
	groups := SelectGroups(DefaultMetricGroups(), []string{"platform_overview", "zone_resources", "cluster_resources"})
	require.Len(t, groups, 3)

	for _, group := range groups {
		for _, query := range group.Queries {
			if !strings.Contains(query.Name, "_requests_") && !strings.Contains(query.Name, "_limits_") {
				continue
			}
			assert.Contains(t, query.Expr, "kube_pod_container_resource_", query.Name)
			assert.NotContains(t, query.Expr, "kube_pod_resource_", query.Name)
		}
	}
}

func TestNewGroupCollector_PartialFailureContinues(t *testing.T) {
	c := &stubClient{failExpr: "up{job=\"kube-etcd\"}"}
	xf := transformer.New("region-a")
	groups := SelectGroups(DefaultMetricGroups(), []string{"platform_overview", "control_plane"})
	qf := NewGroupCollector(c, xf, groups)

	samples, failed, err := qf(context.Background())
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(samples), 13)
	assert.Equal(t, []string{"control_plane"}, failed)
}

type stubClient struct {
	failExpr string
}

func (s *stubClient) Query(ctx context.Context, expr string) ([]model.MetricSample, error) {
	if expr == s.failExpr {
		return nil, assert.AnError
	}
	return []model.MetricSample{
		{Name: "", Labels: map[string]string{"cluster": "c1"}, Value: 1},
	}, nil
}
