package collector

import (
	"context"
	"regexp"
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

	xf := transformer.New("fleet-a")
	rewritten := rewriteWorkspaceNamespace(raw, "global_namespace_cpu_used_cores", "namespace_usage")
	converted, err := xf.Transform("global_namespace_cpu_used_cores", rewritten, []string{"fleet", "workspace", "namespace"})
	assert.NoError(t, err)
	assert.Len(t, converted, 1)
	assert.Equal(t, "fleet-a", converted[0].Labels["fleet"])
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

	xf := transformer.New("fleet-a")
	rewritten := rewriteWorkspaceNamespace(raw, "global_workspace_cpu_used_cores", "workspace_usage")
	converted, err := xf.Transform("global_workspace_cpu_used_cores", rewritten, []string{"fleet", "workspace"})
	assert.NoError(t, err)
	assert.Len(t, converted, 1)
	assert.Equal(t, "ws-a", converted[0].Labels["workspace"])
	assert.NotContains(t, converted[0].Labels, "namespace")
}

func TestRewriteWorkspaceNamespace_PreservesClusterDimension(t *testing.T) {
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
}

func TestRewriteWorkspaceNamespace_PreservesQuotaWorkspaceLabel(t *testing.T) {
	// global_workspace_resourcequota_hard and global_workspace_resourcequota_used
	// produce a `workspace` label directly via `max by (cluster, workspace, resource)`;
	// they do not carry label_kubesphere_io_workspace. The default branch of
	// rewriteWorkspaceNamespace ignores the existing workspace label and falls back
	// to unknown, overwriting the real workspace value.
	raw := []model.MetricSample{
		{
			Name:   "global_workspace_resourcequota_hard",
			Labels: map[string]string{"cluster": "c1", "workspace": "ws-a", "resource": "requests.cpu"},
			Value:  8,
		},
	}

	out := rewriteWorkspaceNamespace(raw, "global_workspace_resourcequota_hard", "workspace_usage")
	require.Len(t, out, 1)
	assert.Equal(t, "c1", out[0].Labels["cluster"])
	assert.Equal(t, "ws-a", out[0].Labels["workspace"], "existing workspace label should be preserved")
	assert.Equal(t, "requests.cpu", out[0].Labels["resource"])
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
	required := map[string][]string{}
	for _, q := range groups[0].Queries {
		exprs[q.Name] = q.Expr
		required[q.Name] = q.RequiredLabels
	}

	assert.Contains(t, exprs["global_node_cpu_usage_cores"], "label_replace")
	assert.Contains(t, exprs["global_node_cpu_usage_cores"], "\"node\"")
	assert.Contains(t, exprs["global_node_memory_usage_bytes"], "label_replace")
	assert.Contains(t, exprs["global_node_memory_usage_bytes"], "\"node\"")

	for _, name := range []string{
		"global_node_cpu_usage_cores",
		"global_node_cpu_allocatable_cores",
		"global_node_memory_usage_bytes",
		"global_node_memory_allocatable_bytes",
		"global_node_pod_total",
		"global_node_pod_capacity",
		"global_node_ready",
	} {
		assert.Contains(t, exprs[name], "node_role", "%s should join node_role", name)
		assert.Contains(t, required[name], "node_role", "%s should require node_role", name)
	}

	// nodeRoleMap must produce one role per cluster/node so group_left joins
	// do not fail on single-node clusters that are both control-plane and worker.
	assert.Contains(t, exprs["global_node_cpu_usage_cores"], `role=~"control-plane|master"`)
	assert.Contains(t, exprs["global_node_cpu_usage_cores"], `role="compute"`)
	assert.Contains(t, exprs["global_node_cpu_usage_cores"], `role!~"control-plane|master|compute"`)
	assert.Contains(t, exprs["global_node_cpu_usage_cores"], `unless on (cluster, node)`)
	assert.NotContains(t, exprs["global_node_cpu_usage_cores"], `max by (cluster, node, node_role) (label_replace(kube_node_role`)
}

func TestDefaultMetricGroups_UsesCurrentControlPlaneSourceMetrics(t *testing.T) {
	groups := SelectGroups(DefaultMetricGroups(), []string{"control_plane"})
	require.Len(t, groups, 1)

	exprs := map[string]string{}
	for _, q := range groups[0].Queries {
		exprs[q.Name] = q.Expr
	}

	assert.Contains(t, exprs["global_etcd_request_failures_total"], "etcd_server_proposals_failed_total")
	assert.NotContains(t, exprs["global_etcd_request_failures_total"], "etcd_request_failures_total")
	assert.Contains(t, exprs["global_scheduler_e2e_scheduling_duration_seconds_p99"], "scheduler_pod_scheduling_sli_duration_seconds_bucket")
	assert.NotContains(t, exprs["global_scheduler_e2e_scheduling_duration_seconds_p99"], "scheduler_e2e_scheduling_duration_seconds_bucket")
}

func TestDefaultMetricGroups_DeduplicatesNamespaceWorkspaceLabels(t *testing.T) {
	groups := SelectGroups(DefaultMetricGroups(), []string{"workspace_usage", "namespace_usage"})
	require.Len(t, groups, 2)

	for _, group := range groups {
		for _, query := range group.Queries {
			if strings.Contains(query.Name, "_resourcequota_") {
				continue
			}
			assert.Contains(t, query.Expr, namespaceWorkspaceLabels, query.Name)
			assert.Equal(t, 1, strings.Count(query.Expr, "kube_namespace_labels"), query.Name)
		}
	}
}

func TestDefaultMetricGroups_UsesContainerResourceMetrics(t *testing.T) {
	groups := SelectGroups(DefaultMetricGroups(), []string{"platform_overview", "cluster_resources"})
	require.Len(t, groups, 2)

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

func TestDefaultMetricGroups_IncludesWorkspaceResourceQuota(t *testing.T) {
	groups := SelectGroups(DefaultMetricGroups(), []string{"workspace_usage"})
	require.Len(t, groups, 1)

	exprs := map[string]string{}
	required := map[string][]string{}
	for _, q := range groups[0].Queries {
		exprs[q.Name] = q.Expr
		required[q.Name] = q.RequiredLabels
	}

	assert.Equal(t, "max by (cluster, workspace, resource) (last_over_time(kubesphere_resourcequota_hard[24h]))", exprs["global_workspace_resourcequota_hard"])
	assert.Equal(t, "max by (cluster, workspace, resource) (kubesphere_resourcequota_used)", exprs["global_workspace_resourcequota_used"])
	assert.Equal(t, []string{"fleet", "cluster", "workspace", "resource"}, required["global_workspace_resourcequota_hard"])
	assert.Equal(t, []string{"fleet", "cluster", "workspace", "resource"}, required["global_workspace_resourcequota_used"])
}

func TestDefaultMetricGroups_IncludesWorkspacePodOOMKilled(t *testing.T) {
	groups := SelectGroups(DefaultMetricGroups(), []string{"workspace_usage"})
	require.Len(t, groups, 1)

	exprs := map[string]string{}
	required := map[string][]string{}
	for _, q := range groups[0].Queries {
		exprs[q.Name] = q.Expr
		required[q.Name] = q.RequiredLabels
	}

	assert.Contains(t, exprs["global_workspace_pod_oomkilled_total"], `kube_pod_container_status_last_terminated_reason{reason="OOMKilled"}`)
	assert.Contains(t, exprs["global_workspace_pod_oomkilled_total"], "max by (cluster, namespace, pod)")
	assert.Contains(t, exprs["global_workspace_pod_oomkilled_total"], namespaceWorkspaceLabels)
	assert.Equal(t, []string{"fleet", "cluster", "workspace"}, required["global_workspace_pod_oomkilled_total"])
}

func TestDefaultMetricGroups_PodRestartCountCarriesWorkspace(t *testing.T) {
	groups := SelectGroups(DefaultMetricGroups(), []string{"resource_listing"})
	require.Len(t, groups, 1)

	exprs := map[string]string{}
	required := map[string][]string{}
	for _, q := range groups[0].Queries {
		exprs[q.Name] = q.Expr
		required[q.Name] = q.RequiredLabels
	}

	assert.Contains(t, exprs["global_pod_restart_count"], "kube_pod_container_status_restarts_total")
	assert.Contains(t, exprs["global_pod_restart_count"], namespaceWorkspaceLabels)
	assert.Equal(t, []string{"fleet", "cluster", "workspace", "namespace", "pod"}, required["global_pod_restart_count"])
}

func TestDefaultMetricGroups_IncludesAlertSummary(t *testing.T) {
	groups := SelectGroups(DefaultMetricGroups(), []string{"alert_summary"})
	require.Len(t, groups, 1)

	exprs := map[string]string{}
	required := map[string][]string{}
	for _, q := range groups[0].Queries {
		exprs[q.Name] = q.Expr
		required[q.Name] = q.RequiredLabels
	}

	assert.Contains(t, exprs["global_alerts"], "ALERTS")
	assert.Contains(t, exprs["global_alerts"], `alertstate=~"pending|firing"`)
	assert.Equal(t, []string{"fleet", "severity", "alertstate"}, required["global_alerts"])
}

func TestNewGroupCollector_PartialFailureContinues(t *testing.T) {
	c := &stubClient{failExpr: "up{job=\"kube-etcd\"}"}
	xf := transformer.New("fleet-a")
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

func TestRewriteWorkspaceNamespace_PreservesResourceListingLabels(t *testing.T) {
	raw := []model.MetricSample{
		{
			Name:   "global_pod_info",
			Labels: map[string]string{"cluster": "c1", "namespace": "ns1", "pod": "pod-a", "node": "node-1"},
			Value:  1,
		},
	}

	out := rewriteWorkspaceNamespace(raw, "global_pod_info", "resource_listing")
	require.Len(t, out, 1)
	assert.Equal(t, "c1", out[0].Labels["cluster"])
	assert.Equal(t, "ns1", out[0].Labels["namespace"])
	assert.Equal(t, "pod-a", out[0].Labels["pod"])
	assert.Equal(t, "node-1", out[0].Labels["node"])
	assert.NotContains(t, out[0].Labels, "workspace")
}

func TestRewriteWorkspaceNamespace_MapsNamespaceInfoWorkspace(t *testing.T) {
	raw := []model.MetricSample{
		{
			Name:   "global_namespace_info",
			Labels: map[string]string{"cluster": "c1", "namespace": "ns1", "label_kubesphere_io_workspace": "ws-a"},
			Value:  1,
		},
	}

	xf := transformer.New("fleet-a")
	rewritten := rewriteWorkspaceNamespace(raw, "global_namespace_info", "resource_listing")
	converted, err := xf.Transform("global_namespace_info", rewritten, []string{"fleet", "cluster", "workspace", "namespace"})
	require.NoError(t, err)
	require.Len(t, converted, 1)
	assert.Equal(t, "fleet-a", converted[0].Labels["fleet"])
	assert.Equal(t, "c1", converted[0].Labels["cluster"])
	assert.Equal(t, "ws-a", converted[0].Labels["workspace"])
	assert.Equal(t, "ns1", converted[0].Labels["namespace"])
	assert.NotContains(t, converted[0].Labels, "label_kubesphere_io_workspace")
}

func TestRewriteWorkspaceNamespace_DropsRawWorkspaceLabelForDeploymentInfo(t *testing.T) {
	raw := []model.MetricSample{
		{
			Name:   "global_deployment_info",
			Labels: map[string]string{"cluster": "c1", "namespace": "ns1", "deployment": "dep-a", "label_kubesphere_io_workspace": "ws-a"},
			Value:  1,
		},
	}

	out := rewriteWorkspaceNamespace(raw, "global_deployment_info", "resource_listing")
	require.Len(t, out, 1)
	assert.Equal(t, "dep-a", out[0].Labels["deployment"])
	assert.NotContains(t, out[0].Labels, "label_kubesphere_io_workspace")
	assert.NotContains(t, out[0].Labels, "workspace")
}

func TestRewriteWorkspaceNamespace_MapsPodPhaseWorkspace(t *testing.T) {
	raw := []model.MetricSample{
		{
			Name:   "global_pod_phase",
			Labels: map[string]string{"cluster": "c1", "namespace": "ns1", "pod": "pod-a", "phase": "Running", "label_kubesphere_io_workspace": "ws-a"},
			Value:  1,
		},
	}

	xf := transformer.New("fleet-a")
	rewritten := rewriteWorkspaceNamespace(raw, "global_pod_phase", "resource_listing")
	converted, err := xf.Transform("global_pod_phase", rewritten, []string{"fleet", "cluster", "workspace", "namespace", "pod", "phase"})
	require.NoError(t, err)
	require.Len(t, converted, 1)
	assert.Equal(t, "fleet-a", converted[0].Labels["fleet"])
	assert.Equal(t, "c1", converted[0].Labels["cluster"])
	assert.Equal(t, "ws-a", converted[0].Labels["workspace"])
	assert.Equal(t, "ns1", converted[0].Labels["namespace"])
	assert.Equal(t, "pod-a", converted[0].Labels["pod"])
	assert.Equal(t, "Running", converted[0].Labels["phase"])
	assert.NotContains(t, converted[0].Labels, "label_kubesphere_io_workspace")
}

func TestRewriteWorkspaceNamespace_MapsPodQOSWorkspace(t *testing.T) {
	raw := []model.MetricSample{
		{
			Name:   "global_pod_qos_class",
			Labels: map[string]string{"cluster": "c1", "namespace": "ns1", "pod": "pod-a", "qos_class": "Burstable", "label_kubesphere_io_workspace": "ws-a"},
			Value:  1,
		},
	}

	xf := transformer.New("fleet-a")
	rewritten := rewriteWorkspaceNamespace(raw, "global_pod_qos_class", "resource_listing")
	converted, err := xf.Transform("global_pod_qos_class", rewritten, []string{"fleet", "cluster", "workspace", "namespace", "pod", "qos_class"})
	require.NoError(t, err)
	require.Len(t, converted, 1)
	assert.Equal(t, "fleet-a", converted[0].Labels["fleet"])
	assert.Equal(t, "c1", converted[0].Labels["cluster"])
	assert.Equal(t, "ws-a", converted[0].Labels["workspace"])
	assert.Equal(t, "ns1", converted[0].Labels["namespace"])
	assert.Equal(t, "pod-a", converted[0].Labels["pod"])
	assert.Equal(t, "Burstable", converted[0].Labels["qos_class"])
	assert.NotContains(t, converted[0].Labels, "label_kubesphere_io_workspace")
}

func TestRewriteWorkspaceNamespace_MapsPodRestartWorkspace(t *testing.T) {
	raw := []model.MetricSample{
		{
			Name:   "global_pod_restart_count",
			Labels: map[string]string{"cluster": "c1", "namespace": "ns1", "pod": "pod-a", "label_kubesphere_io_workspace": "ws-a"},
			Value:  3,
		},
	}

	xf := transformer.New("fleet-a")
	rewritten := rewriteWorkspaceNamespace(raw, "global_pod_restart_count", "resource_listing")
	converted, err := xf.Transform("global_pod_restart_count", rewritten, []string{"fleet", "cluster", "workspace", "namespace", "pod"})
	require.NoError(t, err)
	require.Len(t, converted, 1)
	assert.Equal(t, "fleet-a", converted[0].Labels["fleet"])
	assert.Equal(t, "c1", converted[0].Labels["cluster"])
	assert.Equal(t, "ws-a", converted[0].Labels["workspace"])
	assert.Equal(t, "ns1", converted[0].Labels["namespace"])
	assert.Equal(t, "pod-a", converted[0].Labels["pod"])
	assert.NotContains(t, converted[0].Labels, "label_kubesphere_io_workspace")
}

func TestDefaultMetricGroups_IncludesResourceListing(t *testing.T) {
	groups := DefaultMetricGroups()
	names := make(map[string]bool)
	for _, g := range groups {
		names[g.Name] = true
	}
	assert.True(t, names["resource_listing"], "resource_listing group should be defined")
}

func TestDefaultMetricGroups_StatefulSetReplicasDesiredUsesReplicasMetric(t *testing.T) {
	groups := SelectGroups(DefaultMetricGroups(), []string{"resource_listing"})
	require.Len(t, groups, 1)

	var found bool
	for _, q := range groups[0].Queries {
		if q.Name == "global_statefulset_replicas_desired" {
			found = true
			assert.Contains(t, q.Expr, "kube_statefulset_replicas")
		}
	}
	assert.True(t, found, "global_statefulset_replicas_desired query should exist")
}

func TestDefaultMetricGroups_WorkloadInfoQueriesDropInstance(t *testing.T) {
	groups := SelectGroups(DefaultMetricGroups(), []string{"resource_listing"})
	require.Len(t, groups, 1)

	for _, q := range groups[0].Queries {
		switch q.Name {
		case "global_deployment_info", "global_statefulset_info", "global_daemonset_info", "global_job_info", "global_cronjob_info", "global_pvc_info", "global_service_info", "global_ingress_info":
			assert.Contains(t, q.Expr, "max by", q.Name)
			assert.NotContains(t, q.Expr, "instance", q.Name)
		}
	}
}

func TestDefaultMetricGroups_ResourceListingIncludesPhase2InfoQueries(t *testing.T) {
	groups := SelectGroups(DefaultMetricGroups(), []string{"resource_listing"})
	require.Len(t, groups, 1)

	exprs := map[string]string{}
	for _, q := range groups[0].Queries {
		exprs[q.Name] = q.Expr
	}

	assert.Contains(t, exprs["global_job_info"], "kube_job_info")
	assert.Contains(t, exprs["global_job_info"], "label_replace")
	assert.Contains(t, exprs["global_job_info"], "job_name")
	assert.Contains(t, exprs["global_cronjob_info"], "kube_cronjob_info")
	assert.Contains(t, exprs["global_pvc_info"], "kube_persistentvolumeclaim_info")
	assert.Contains(t, exprs["global_service_info"], "kube_service_info")
	assert.Contains(t, exprs["global_ingress_info"], "kube_ingress_info")
}

func TestNewGroupCollector_DropsInstanceLabelFromWorkloadInfo(t *testing.T) {
	// Simulate raw kube-state-metrics output that includes the scraping target's
	// instance label. The adapter queries use max_by to drop it.
	raw := []model.MetricSample{
		{
			Name:   "global_deployment_info",
			Labels: map[string]string{"cluster": "c1", "namespace": "ns1", "deployment": "dep-a", "instance": "10.0.0.1:8080"},
			Value:  1,
		},
		{
			Name:   "global_statefulset_info",
			Labels: map[string]string{"cluster": "c1", "namespace": "ns1", "statefulset": "ss-a", "instance": "10.0.0.1:8080"},
			Value:  1,
		},
		{
			Name:   "global_daemonset_info",
			Labels: map[string]string{"cluster": "c1", "namespace": "ns1", "daemonset": "ds-a", "instance": "10.0.0.1:8080"},
			Value:  1,
		},
	}
	c := &aggregatingClient{samples: raw}
	xf := transformer.New("fleet-a")
	groups := SelectGroups(DefaultMetricGroups(), []string{"resource_listing"})
	qf := NewGroupCollector(c, xf, groups)

	samples, _, err := qf(context.Background())
	require.NoError(t, err)

	for _, s := range samples {
		if s.Name == "global_deployment_info" || s.Name == "global_statefulset_info" || s.Name == "global_daemonset_info" {
			assert.NotContains(t, s.Labels, "instance", s.Name)
			assert.NotContains(t, s.Labels, "node", s.Name)
		}
	}
}

// aggregatingClient simulates Prometheus' max_by aggregation: when the query
// contains "max by (label,label,...)", labels outside that set are stripped.
type aggregatingClient struct {
	samples []model.MetricSample
}

func (s *aggregatingClient) Query(ctx context.Context, expr string) ([]model.MetricSample, error) {
	re := regexp.MustCompile(`max by \(([^)]+)\)`)
	m := re.FindStringSubmatch(expr)
	if m == nil {
		return s.samples, nil
	}
	allowed := make(map[string]bool)
	for _, k := range strings.Split(m[1], ",") {
		allowed[strings.TrimSpace(k)] = true
	}
	out := make([]model.MetricSample, 0, len(s.samples))
	for _, sample := range s.samples {
		filtered := make(map[string]string)
		for k, v := range sample.Labels {
			if allowed[k] {
				filtered[k] = v
			}
		}
		out = append(out, model.MetricSample{
			Name:   sample.Name,
			Labels: filtered,
			Value:  sample.Value,
		})
	}
	return out, nil
}
