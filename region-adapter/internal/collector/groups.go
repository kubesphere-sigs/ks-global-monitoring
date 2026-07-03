// Package collector defines metric groups and the collection cycle.
//
// A metric group is a page-oriented domain (platform_overview, cluster_resources,
// etc.) backed by one or more PromQL instant queries against the fleet unified
// monitoring query layer.
package collector

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/Gentleelephant/global-support/region-adapter/internal/model"
	"github.com/Gentleelephant/global-support/region-adapter/internal/transformer"
)

// MetricGroup is a named collection of PromQL queries that produces summary metrics.
type MetricGroup struct {
	Name    string  `yaml:"name"`
	Queries []Query `yaml:"queries"`
}

// Querier is the minimal surface needed by the collector. It matches *client.Client.
type Querier interface {
	Query(ctx context.Context, expr string) ([]model.MetricSample, error)
}

// Query maps a PromQL expression to the final Global metric name and required labels.
type Query struct {
	Name           string   `yaml:"name"`
	Expr           string   `yaml:"expr"`
	RequiredLabels []string `yaml:"required_labels"`
}

const namespaceWorkspaceLabels = `max by (cluster, namespace, label_kubesphere_io_workspace) (kube_namespace_labels{label_kubesphere_io_workspace!=""})`

// nodeRoleMap derives one stable node_role label for every node. Kubernetes
// nodes may have multiple role labels, so the query applies an explicit
// priority to keep joins unique per cluster/node.
const nodeRoleMap = `(
  label_replace(max by (cluster, node) (kube_node_role{role=~"control-plane|master"}), "node_role", "control-plane", "", "")
  or
  label_replace(max by (cluster, node) (kube_node_role{role="compute"}) unless on (cluster, node) max by (cluster, node) (kube_node_role{role=~"control-plane|master"}), "node_role", "compute", "", "")
  or
  label_replace(max by (cluster, node) (kube_node_role{role!~"control-plane|master|compute"}) unless on (cluster, node) max by (cluster, node) (kube_node_role{role=~"control-plane|master|compute"}), "node_role", "worker", "", "")
  or
  label_replace(max by (cluster, node) (kube_node_info) unless on (cluster, node) max by (cluster, node) (kube_node_role), "node_role", "worker", "", "")
)`

// DefaultMetricGroups returns the phase-1 fixed query set.
func DefaultMetricGroups() []MetricGroup {
	return []MetricGroup{
		// adapter_status is not a query group; self metrics are registered
		// independently by selfmetrics. It is omitted here so that config lists
		// only groups that actually execute PromQL.
		{
			Name: "platform_overview",
			Queries: []Query{
				{Name: "global_fleet_cpu_usage_cores", Expr: "sum(sum(irate(node_cpu_seconds_total{mode!=\"idle\",mode!=\"iowait\"}[5m])) by (cluster))", RequiredLabels: []string{"fleet"}},
				{Name: "global_fleet_cpu_requests_cores", Expr: "sum(kube_pod_container_resource_requests{resource=\"cpu\"})", RequiredLabels: []string{"fleet"}},
				{Name: "global_fleet_cpu_limits_cores", Expr: "sum(kube_pod_container_resource_limits{resource=\"cpu\"})", RequiredLabels: []string{"fleet"}},
				{Name: "global_fleet_cpu_capacity_cores", Expr: "sum(count(node_cpu_seconds_total{mode=\"idle\"}) by (instance,cluster))", RequiredLabels: []string{"fleet"}},
				{Name: "global_fleet_memory_usage_bytes", Expr: "sum(node_memory_MemTotal_bytes - node_memory_MemAvailable_bytes)", RequiredLabels: []string{"fleet"}},
				{Name: "global_fleet_memory_requests_bytes", Expr: "sum(kube_pod_container_resource_requests{resource=\"memory\"})", RequiredLabels: []string{"fleet"}},
				{Name: "global_fleet_memory_limits_bytes", Expr: "sum(kube_pod_container_resource_limits{resource=\"memory\"})", RequiredLabels: []string{"fleet"}},
				{Name: "global_fleet_memory_capacity_bytes", Expr: "sum(node_memory_MemTotal_bytes)", RequiredLabels: []string{"fleet"}},
				{Name: "global_fleet_storage_usage_bytes", Expr: "sum(container_fs_usage_bytes{namespace!=\"\",container!=\"POD\"})", RequiredLabels: []string{"fleet"}},
				{Name: "global_fleet_storage_capacity_bytes", Expr: "sum(kube_node_status_capacity{resource=\"ephemeral_storage\"})", RequiredLabels: []string{"fleet"}},
				{Name: "global_fleet_node_total", Expr: "count(kube_node_info)", RequiredLabels: []string{"fleet"}},
				{Name: "global_fleet_node_ready_total", Expr: "count(kube_node_status_condition{condition=\"Ready\",status=\"true\"})", RequiredLabels: []string{"fleet"}},
				{Name: "global_fleet_cluster_total", Expr: "count(count(kube_node_info) by (cluster))", RequiredLabels: []string{"fleet"}},
			},
		},
		{
			Name: "cluster_resources",
			Queries: []Query{
				{Name: "global_cluster_cpu_usage_cores", Expr: "sum(irate(node_cpu_seconds_total{mode!=\"idle\",mode!=\"iowait\"}[5m])) by (cluster)", RequiredLabels: []string{"fleet", "cluster"}},
				{Name: "global_cluster_cpu_requests_cores", Expr: "sum(kube_pod_container_resource_requests{resource=\"cpu\"}) by (cluster)", RequiredLabels: []string{"fleet", "cluster"}},
				{Name: "global_cluster_cpu_limits_cores", Expr: "sum(kube_pod_container_resource_limits{resource=\"cpu\"}) by (cluster)", RequiredLabels: []string{"fleet", "cluster"}},
				{Name: "global_cluster_cpu_capacity_cores", Expr: "count(node_cpu_seconds_total{mode=\"idle\"}) by (cluster)", RequiredLabels: []string{"fleet", "cluster"}},
				{Name: "global_cluster_memory_usage_bytes", Expr: "sum(node_memory_MemTotal_bytes - node_memory_MemAvailable_bytes) by (cluster)", RequiredLabels: []string{"fleet", "cluster"}},
				{Name: "global_cluster_memory_requests_bytes", Expr: "sum(kube_pod_container_resource_requests{resource=\"memory\"}) by (cluster)", RequiredLabels: []string{"fleet", "cluster"}},
				{Name: "global_cluster_memory_limits_bytes", Expr: "sum(kube_pod_container_resource_limits{resource=\"memory\"}) by (cluster)", RequiredLabels: []string{"fleet", "cluster"}},
				{Name: "global_cluster_memory_capacity_bytes", Expr: "sum(node_memory_MemTotal_bytes) by (cluster)", RequiredLabels: []string{"fleet", "cluster"}},
				{Name: "global_cluster_storage_usage_bytes", Expr: "sum(container_fs_usage_bytes{namespace!=\"\",container!=\"POD\"}) by (cluster)", RequiredLabels: []string{"fleet", "cluster"}},
				{Name: "global_cluster_storage_capacity_bytes", Expr: "sum(kube_node_status_capacity{resource=\"ephemeral_storage\"}) by (cluster)", RequiredLabels: []string{"fleet", "cluster"}},
				{Name: "global_cluster_node_total", Expr: "count(kube_node_info) by (cluster)", RequiredLabels: []string{"fleet", "cluster"}},
				{Name: "global_cluster_node_ready_total", Expr: "count(kube_node_status_condition{condition=\"Ready\",status=\"true\"}) by (cluster)", RequiredLabels: []string{"fleet", "cluster"}},
				{Name: "global_cluster_pod_total", Expr: "count(kube_pod_info) by (cluster)", RequiredLabels: []string{"fleet", "cluster"}},
				{Name: "global_cluster_running_pod_total", Expr: "count(kube_pod_status_phase{phase=\"Running\"}) by (cluster)", RequiredLabels: []string{"fleet", "cluster"}},
				{Name: "global_cluster_workload_total", Expr: "count by (cluster) (kube_deployment_status_replicas or kube_statefulset_replicas or kube_daemonset_status_number_available)", RequiredLabels: []string{"fleet", "cluster"}},
			},
		},
		{
			Name: "node_summary",
			Queries: []Query{
				{Name: "global_node_cpu_usage_cores", Expr: "label_replace(sum(irate(node_cpu_seconds_total{mode!=\"idle\",mode!=\"iowait\"}[5m])) by (cluster,instance), \"node\", \"$1\", \"instance\", \"([^:]+)(?::.*)?\") * on (cluster, node) group_left(node_role) " + nodeRoleMap, RequiredLabels: []string{"fleet", "cluster", "node", "node_role"}},
				{Name: "global_node_cpu_allocatable_cores", Expr: "max(kube_node_status_allocatable{resource=\"cpu\"}) by (cluster,node) * on (cluster, node) group_left(node_role) " + nodeRoleMap, RequiredLabels: []string{"fleet", "cluster", "node", "node_role"}},
				{Name: "global_node_memory_usage_bytes", Expr: "label_replace(sum(node_memory_MemTotal_bytes - node_memory_MemAvailable_bytes) by (cluster,instance), \"node\", \"$1\", \"instance\", \"([^:]+)(?::.*)?\") * on (cluster, node) group_left(node_role) " + nodeRoleMap, RequiredLabels: []string{"fleet", "cluster", "node", "node_role"}},
				{Name: "global_node_memory_allocatable_bytes", Expr: "max(kube_node_status_allocatable{resource=\"memory\"}) by (cluster,node) * on (cluster, node) group_left(node_role) " + nodeRoleMap, RequiredLabels: []string{"fleet", "cluster", "node", "node_role"}},
				{Name: "global_node_pod_total", Expr: "count(kube_pod_info) by (cluster,node) * on (cluster, node) group_left(node_role) " + nodeRoleMap, RequiredLabels: []string{"fleet", "cluster", "node", "node_role"}},
				{Name: "global_node_pod_capacity", Expr: "sum(kube_node_status_capacity{resource=\"pods\"}) by (cluster,node) * on (cluster, node) group_left(node_role) " + nodeRoleMap, RequiredLabels: []string{"fleet", "cluster", "node", "node_role"}},
				{Name: "global_node_ready", Expr: "kube_node_status_condition{condition=\"Ready\",status=\"true\"} * on (cluster, node) group_left(node_role) " + nodeRoleMap, RequiredLabels: []string{"fleet", "cluster", "node", "node_role"}},
			},
		},
		{
			Name: "control_plane",
			Queries: []Query{
				{Name: "global_etcd_up", Expr: "up{job=\"kube-etcd\"}", RequiredLabels: []string{"fleet", "cluster", "component"}},
				{Name: "global_etcd_has_leader", Expr: "etcd_server_has_leader", RequiredLabels: []string{"fleet", "cluster", "component"}},
				{Name: "global_etcd_backend_commit_duration_seconds_p99", Expr: "histogram_quantile(0.99, sum(rate(etcd_disk_backend_commit_duration_seconds_bucket[5m])) by (cluster, le))", RequiredLabels: []string{"fleet", "cluster", "component"}},
				{Name: "global_etcd_request_failures_total", Expr: "sum(rate(etcd_server_proposals_failed_total[5m])) by (cluster)", RequiredLabels: []string{"fleet", "cluster", "component"}},
				{Name: "global_apiserver_request_qps", Expr: "sum(rate(apiserver_request_total[5m])) by (cluster)", RequiredLabels: []string{"fleet", "cluster", "component"}},
				{Name: "global_apiserver_request_duration_seconds_p99", Expr: "histogram_quantile(0.99, sum(rate(apiserver_request_duration_seconds_bucket[5m])) by (cluster, le))", RequiredLabels: []string{"fleet", "cluster", "component"}},
				{Name: "global_apiserver_request_errors_total", Expr: "sum(rate(apiserver_request_total{code=~\"5..\"}[5m])) by (cluster)", RequiredLabels: []string{"fleet", "cluster", "component"}},
				{Name: "global_scheduler_schedule_attempts_total", Expr: "sum(rate(scheduler_schedule_attempts_total[5m])) by (cluster)", RequiredLabels: []string{"fleet", "cluster", "component"}},
				{Name: "global_scheduler_e2e_scheduling_duration_seconds_p99", Expr: "histogram_quantile(0.99, sum(rate(scheduler_pod_scheduling_sli_duration_seconds_bucket[5m])) by (cluster, le))", RequiredLabels: []string{"fleet", "cluster", "component"}},
				{Name: "global_scheduler_schedule_failures_total", Expr: "sum(rate(scheduler_schedule_attempts_total{result=\"unschedulable\"}[5m])) by (cluster)", RequiredLabels: []string{"fleet", "cluster", "component"}},
			},
		},
		{
			Name: "workspace_usage",
			Queries: []Query{
				{Name: "global_workspace_cpu_used_cores", Expr: "sum by (cluster, label_kubesphere_io_workspace) (sum(irate(container_cpu_usage_seconds_total{namespace!=\"\"}[5m])) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) " + namespaceWorkspaceLabels + ")", RequiredLabels: []string{"fleet", "cluster", "workspace"}},
				{Name: "global_workspace_memory_used_bytes", Expr: "sum by (cluster, label_kubesphere_io_workspace) (sum(container_memory_working_set_bytes{namespace!=\"\"}) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) " + namespaceWorkspaceLabels + ")", RequiredLabels: []string{"fleet", "cluster", "workspace"}},
				{Name: "global_workspace_pvc_used_bytes", Expr: "sum by (cluster, label_kubesphere_io_workspace) (sum(kubelet_volume_stats_used_bytes) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) " + namespaceWorkspaceLabels + ")", RequiredLabels: []string{"fleet", "cluster", "workspace"}},
				{Name: "global_workspace_pod_total", Expr: "sum by (cluster, label_kubesphere_io_workspace) (count(kube_pod_info) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) " + namespaceWorkspaceLabels + ")", RequiredLabels: []string{"fleet", "cluster", "workspace"}},
				{Name: "global_workspace_running_pod_total", Expr: "sum by (cluster, label_kubesphere_io_workspace) (count(kube_pod_status_phase{phase=\"Running\"}) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) " + namespaceWorkspaceLabels + ")", RequiredLabels: []string{"fleet", "cluster", "workspace"}},
				{Name: "global_workspace_workload_total", Expr: "sum by (cluster, label_kubesphere_io_workspace) (count by (cluster,namespace) (kube_deployment_status_replicas or kube_statefulset_replicas or kube_daemonset_status_number_available) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) " + namespaceWorkspaceLabels + ")", RequiredLabels: []string{"fleet", "cluster", "workspace"}},
				{Name: "global_workspace_namespace_total", Expr: "count by (cluster, label_kubesphere_io_workspace) (" + namespaceWorkspaceLabels + ")", RequiredLabels: []string{"fleet", "cluster", "workspace"}},
				{Name: "global_workspace_pvc_requested_bytes", Expr: "sum by (cluster, label_kubesphere_io_workspace) (sum(kube_persistentvolumeclaim_resource_requests_storage_bytes) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) " + namespaceWorkspaceLabels + ")", RequiredLabels: []string{"fleet", "cluster", "workspace"}},
				{Name: "global_workspace_pvc_total", Expr: "sum by (cluster, label_kubesphere_io_workspace) (count(kube_persistentvolumeclaim_info) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) " + namespaceWorkspaceLabels + ")", RequiredLabels: []string{"fleet", "cluster", "workspace"}},
				{Name: "global_workspace_resourcequota_hard", Expr: "max by (cluster, workspace, resource) (last_over_time(kubesphere_resourcequota_hard[24h]))", RequiredLabels: []string{"fleet", "cluster", "workspace", "resource"}},
				{Name: "global_workspace_resourcequota_used", Expr: "max by (cluster, workspace, resource) (kubesphere_resourcequota_used)", RequiredLabels: []string{"fleet", "cluster", "workspace", "resource"}},
				{Name: "global_workspace_pod_oomkilled_total", Expr: "sum by (cluster, label_kubesphere_io_workspace) (max by (cluster, namespace, pod) (kube_pod_container_status_last_terminated_reason{reason=\"OOMKilled\"} == 1) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) " + namespaceWorkspaceLabels + ")", RequiredLabels: []string{"fleet", "cluster", "workspace"}},
			},
		},
		{
			Name: "namespace_usage",
			Queries: []Query{
				{Name: "global_namespace_cpu_used_cores", Expr: "sum(irate(container_cpu_usage_seconds_total{namespace!=\"\"}[5m])) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) " + namespaceWorkspaceLabels, RequiredLabels: []string{"fleet", "cluster", "workspace", "namespace"}},
				{Name: "global_namespace_memory_used_bytes", Expr: "sum(container_memory_working_set_bytes{namespace!=\"\"}) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) " + namespaceWorkspaceLabels, RequiredLabels: []string{"fleet", "cluster", "workspace", "namespace"}},
				{Name: "global_namespace_pvc_used_bytes", Expr: "sum(kubelet_volume_stats_used_bytes) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) " + namespaceWorkspaceLabels, RequiredLabels: []string{"fleet", "cluster", "workspace", "namespace"}},
				{Name: "global_namespace_pod_total", Expr: "count(kube_pod_info) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) " + namespaceWorkspaceLabels, RequiredLabels: []string{"fleet", "cluster", "workspace", "namespace"}},
				{Name: "global_namespace_running_pod_total", Expr: "count(kube_pod_status_phase{phase=\"Running\"}) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) " + namespaceWorkspaceLabels, RequiredLabels: []string{"fleet", "cluster", "workspace", "namespace"}},
				{Name: "global_namespace_workload_total", Expr: "count by (cluster,namespace) (kube_deployment_status_replicas or kube_statefulset_replicas or kube_daemonset_status_number_available) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) " + namespaceWorkspaceLabels, RequiredLabels: []string{"fleet", "cluster", "workspace", "namespace"}},
				{Name: "global_namespace_pvc_requested_bytes", Expr: "sum(kube_persistentvolumeclaim_resource_requests_storage_bytes) by (cluster,namespace) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) " + namespaceWorkspaceLabels, RequiredLabels: []string{"fleet", "cluster", "workspace", "namespace"}},
			},
		},
		// resource_listing provides identity and status info for listing
		// namespaces, pods, deployments, statefulsets, and daemonsets across
		// the fleet. These info metrics carry per-resource identity labels
		// used by Global to build namespace/pod/workload list views.
		{
			Name: "resource_listing",
			Queries: []Query{
				{Name: "global_namespace_info", Expr: "max by (cluster,namespace,label_kubesphere_io_workspace) (kube_namespace_labels) * 0 + 1", RequiredLabels: []string{"fleet", "cluster", "workspace", "namespace"}},
				{Name: "global_pod_info", Expr: "max by (cluster,namespace,pod,node) (kube_pod_info) * 0 + 1", RequiredLabels: []string{"fleet", "cluster", "namespace", "pod", "node"}},
				{Name: "global_pod_phase", Expr: "max by (cluster,namespace,pod,phase) (kube_pod_status_phase == 1) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) " + namespaceWorkspaceLabels, RequiredLabels: []string{"fleet", "cluster", "workspace", "namespace", "pod", "phase"}},
				{Name: "global_pod_qos_class", Expr: "max by (cluster,namespace,pod,qos_class) (kube_pod_status_qos_class == 1) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) " + namespaceWorkspaceLabels, RequiredLabels: []string{"fleet", "cluster", "workspace", "namespace", "pod", "qos_class"}},
				{Name: "global_pod_restart_count", Expr: "sum by (cluster, namespace, pod, label_kubesphere_io_workspace) (sum by (cluster,namespace,pod) (kube_pod_container_status_restarts_total) * on(cluster,namespace) group_left(label_kubesphere_io_workspace) " + namespaceWorkspaceLabels + ")", RequiredLabels: []string{"fleet", "cluster", "workspace", "namespace", "pod"}},
				{Name: "global_deployment_info", Expr: "max by (cluster,namespace,deployment) (kube_deployment_created) * 0 + 1", RequiredLabels: []string{"fleet", "cluster", "namespace", "deployment"}},
				{Name: "global_deployment_replicas_desired", Expr: "max by (cluster,namespace,deployment) (kube_deployment_spec_replicas)", RequiredLabels: []string{"fleet", "cluster", "namespace", "deployment"}},
				{Name: "global_deployment_replicas_available", Expr: "max by (cluster,namespace,deployment) (kube_deployment_status_replicas_available)", RequiredLabels: []string{"fleet", "cluster", "namespace", "deployment"}},
				{Name: "global_deployment_replicas_ready", Expr: "max by (cluster,namespace,deployment) (kube_deployment_status_replicas_ready)", RequiredLabels: []string{"fleet", "cluster", "namespace", "deployment"}},
				{Name: "global_statefulset_info", Expr: "max by (cluster,namespace,statefulset) (kube_statefulset_created) * 0 + 1", RequiredLabels: []string{"fleet", "cluster", "namespace", "statefulset"}},
				{Name: "global_statefulset_replicas_desired", Expr: "max by (cluster,namespace,statefulset) (kube_statefulset_replicas)", RequiredLabels: []string{"fleet", "cluster", "namespace", "statefulset"}},
				{Name: "global_statefulset_replicas_ready", Expr: "max by (cluster,namespace,statefulset) (kube_statefulset_status_replicas_ready)", RequiredLabels: []string{"fleet", "cluster", "namespace", "statefulset"}},
				{Name: "global_daemonset_info", Expr: "max by (cluster,namespace,daemonset) (kube_daemonset_created) * 0 + 1", RequiredLabels: []string{"fleet", "cluster", "namespace", "daemonset"}},
				{Name: "global_daemonset_replicas_desired", Expr: "max by (cluster,namespace,daemonset) (kube_daemonset_status_desired_number_scheduled)", RequiredLabels: []string{"fleet", "cluster", "namespace", "daemonset"}},
				{Name: "global_daemonset_replicas_ready", Expr: "max by (cluster,namespace,daemonset) (kube_daemonset_status_number_ready)", RequiredLabels: []string{"fleet", "cluster", "namespace", "daemonset"}},
				{Name: "global_job_info", Expr: "label_replace(max by (cluster,namespace,job_name) (kube_job_info) * 0 + 1, \"job\", \"$1\", \"job_name\", \"(.+)\")", RequiredLabels: []string{"fleet", "cluster", "namespace", "job"}},
				{Name: "global_cronjob_info", Expr: "max by (cluster,namespace,cronjob) (kube_cronjob_info) * 0 + 1", RequiredLabels: []string{"fleet", "cluster", "namespace", "cronjob"}},
				{Name: "global_pvc_info", Expr: "max by (cluster,namespace,persistentvolumeclaim) (kube_persistentvolumeclaim_info) * 0 + 1", RequiredLabels: []string{"fleet", "cluster", "namespace", "persistentvolumeclaim"}},
				{Name: "global_service_info", Expr: "max by (cluster,namespace,service) (kube_service_info) * 0 + 1", RequiredLabels: []string{"fleet", "cluster", "namespace", "service"}},
				{Name: "global_ingress_info", Expr: "max by (cluster,namespace,ingress) (kube_ingress_info) * 0 + 1", RequiredLabels: []string{"fleet", "cluster", "namespace", "ingress"}},
			},
		},
		{
			Name: "alert_summary",
			Queries: []Query{
				{Name: "global_alerts", Expr: "ALERTS{alertstate=~\"pending|firing\",severity!=\"\"}", RequiredLabels: []string{"fleet", "severity", "alertstate"}},
			},
		},
	}
}

// NewGroupCollector creates a QueryFunc that executes all queries in the provided groups.
//
// Label normalization (node mapping, component injection) is
// delegated to the transformer. Only workspace/namespace label rewriting
// (which depends on query-specific join semantics) stays here.
func NewGroupCollector(c Querier, xf *transformer.Transformer, groups []MetricGroup) QueryFunc {
	return func(ctx context.Context) ([]model.MetricSample, []string, error) {
		var all []model.MetricSample
		var failedGroups []string
		for _, g := range groups {
			var groupErr error
			for _, q := range g.Queries {
				raw, err := c.Query(ctx, q.Expr)
				if err != nil {
					log.Printf("collector: query failed group=%s query=%s err=%v", g.Name, q.Name, err)
					groupErr = err
					continue
				}
				log.Printf("collector: group=%s query=%s raw_samples=%d", g.Name, q.Name, len(raw))

				// Workspace/namespace queries need label rewriting.
				if g.Name == "workspace_usage" || g.Name == "namespace_usage" || g.Name == "resource_listing" {
					raw = rewriteWorkspaceNamespace(raw, q.Name, g.Name)
				}

				converted, err := xf.Transform(q.Name, raw, q.RequiredLabels)
				if err != nil {
					log.Printf("collector: transform failed group=%s query=%s err=%v", g.Name, q.Name, err)
					groupErr = err
					continue
				}
				log.Printf("collector: group=%s query=%s converted_samples=%d", g.Name, q.Name, len(converted))
				all = append(all, converted...)
			}
			if groupErr != nil {
				failedGroups = append(failedGroups, g.Name)
			}
		}
		if len(all) == 0 && len(failedGroups) > 0 {
			return nil, failedGroups, fmt.Errorf("all groups failed: %v", failedGroups)
		}
		return all, failedGroups, nil
	}
}

// SelectGroups returns the subset of available groups whose names appear in
// names. If names is empty, all available groups are returned. Unknown names
// are silently ignored so that extra config entries do not crash the adapter.
func SelectGroups(available []MetricGroup, names []string) []MetricGroup {
	if len(names) == 0 {
		return available
	}
	index := make(map[string]MetricGroup, len(available))
	for _, g := range available {
		index[g.Name] = g
	}
	selected := make([]MetricGroup, 0, len(names))
	for _, n := range names {
		if g, ok := index[n]; ok {
			selected = append(selected, g)
		}
	}
	return selected
}

// rewriteWorkspaceNamespace normalizes labels from queries that join with
// kube_namespace_labels. The workspace dimension arrives as
// label_kubesphere_io_workspace and is renamed to workspace; the raw label is
// dropped. Records without a namespace are rejected for namespace_usage.
// For resource_listing, all identity labels (namespace, pod, node,
// deployment, statefulset, daemonset, job, cronjob, persistentvolumeclaim,
// service, ingress, phase) are preserved so that Global list APIs can build
// namespace, pod, workload, and resource-count views.
// global_namespace_info, global_pod_phase, global_pod_qos_class, and
// global_pod_restart_count derive workspace from
// kube_namespace_labels.
func rewriteWorkspaceNamespace(samples []model.MetricSample, name string, group string) []model.MetricSample {
	out := make([]model.MetricSample, 0, len(samples))
	for _, s := range samples {
		ns := s.Labels["namespace"]
		if group == "namespace_usage" && ns == "" {
			continue
		}

		labels := map[string]string{
			"cluster": s.Labels["cluster"],
		}
		if resource := s.Labels["resource"]; resource != "" {
			labels["resource"] = resource
		}

		switch group {
		case "resource_listing":
			// Preserve every identity label from the source query. Drop the
			// raw workspace label; it will be injected by the transformer for
			// global_namespace_info below.
			for k, v := range s.Labels {
				if k == "label_kubesphere_io_workspace" {
					continue
				}
				labels[k] = v
			}
			// namespace_info, pod_phase, and pod_qos_class join with
			// kube_namespace_labels, so they own the workspace dimension.
			if strings.HasPrefix(name, "global_namespace_info") || name == "global_pod_phase" || name == "global_pod_qos_class" || name == "global_pod_restart_count" {
				ws := s.Labels["label_kubesphere_io_workspace"]
				if ws == "" {
					ws = "unknown"
				}
				labels["workspace"] = ws
			}
		case "namespace_usage":
			labels["namespace"] = ns
			fallthrough
		default:
			ws := s.Labels["label_kubesphere_io_workspace"]
			if ws == "" {
				ws = s.Labels["workspace"]
			}
			if ws == "" {
				ws = "unknown"
			}
			labels["workspace"] = ws
		}

		out = append(out, model.MetricSample{
			Name:   name,
			Labels: labels,
			Value:  s.Value,
		})
	}
	return out
}
