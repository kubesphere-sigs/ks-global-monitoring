package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Gentleelephant/global-support/global-apiserver/internal/prometheus"
	"github.com/Gentleelephant/global-support/global-apiserver/internal/response"
)

const defaultMetricsStep = 10 * time.Minute

var (
	alertSeverityBuckets = []string{"critical", "error", "warning", "info"}
	alertStateBuckets    = []string{"firing", "pending"}
)

type metricTemplate struct {
	Name                     string
	Aliases                  []string
	Expr                     string
	RejectBusinessScope      bool
	BusinessScopeRejectError string
}

type metricTemplateSet struct {
	Name       string
	Labels     []string
	Templates  []metricTemplate
	Components map[string][]metricTemplate
}

type metricsQuery struct {
	selector     map[string][]string
	metricFilter string
	component    string
	workloadKind string
	start        time.Time
	end          time.Time
	time         time.Time
	step         time.Duration
	sortMetric   string
	sortType     string
	page         int
	limit        int
}

type MetricsResponse struct {
	response.Base
	Results    []MetricResult `json:"results"`
	Page       int            `json:"page,omitempty"`
	TotalPages int            `json:"total_page,omitempty"`
	TotalItems int            `json:"total_item"`
}

type MetricResult struct {
	MetricName string     `json:"metric_name,omitempty"`
	Data       MetricData `json:"data,omitempty"`
	Error      string     `json:"error,omitempty"`
}

type MetricData struct {
	ResultType string        `json:"resultType,omitempty"`
	Result     []MetricValue `json:"result,omitempty"`
}

type MetricValue struct {
	Metric map[string]string `json:"metric,omitempty"`
	Value  *MetricPoint      `json:"value,omitempty"`
	Values []MetricPoint     `json:"values,omitempty"`
}

type MetricPoint [2]any

type MetadataResponse struct {
	response.Base
	Data []prometheus.Metadata `json:"data"`
}

type LabelValuesResponse struct {
	response.Base
	Data []string `json:"data"`
}

type LabelSetsResponse struct {
	response.Base
	Data []map[string]string `json:"data"`
}

func builtInMetricSets() map[string]metricTemplateSet {
	return map[string]metricTemplateSet{
		"platform": {
			Name:   "platform",
			Labels: []string{},
			Templates: []metricTemplate{
				{Name: "platform_cpu_usage_cores", Expr: `sum(global_cluster_cpu_usage_cores$selector)`, RejectBusinessScope: true},
				{Name: "platform_cpu_capacity_cores", Expr: `sum(global_cluster_cpu_capacity_cores$selector)`, RejectBusinessScope: true},
				{Name: "platform_cpu_usage_percent", Expr: `(sum(global_cluster_cpu_usage_cores$selector) / sum(global_cluster_cpu_capacity_cores$selector))`, RejectBusinessScope: true},
				{Name: "platform_memory_usage_bytes", Expr: `sum(global_cluster_memory_usage_bytes$selector)`, RejectBusinessScope: true},
				{Name: "platform_memory_capacity_bytes", Expr: `sum(global_cluster_memory_capacity_bytes$selector)`, RejectBusinessScope: true},
				{Name: "platform_memory_usage_percent", Expr: `(sum(global_cluster_memory_usage_bytes$selector) / sum(global_cluster_memory_capacity_bytes$selector))`, RejectBusinessScope: true},
				{Name: "platform_storage_usage_bytes", Expr: `sum(global_cluster_storage_usage_bytes$selector)`, RejectBusinessScope: true},
				{Name: "platform_storage_capacity_bytes", Expr: `sum(global_cluster_storage_capacity_bytes$selector)`, RejectBusinessScope: true},
				{Name: "platform_storage_usage_percent", Expr: `(sum(global_cluster_storage_usage_bytes$selector) / sum(global_cluster_storage_capacity_bytes$selector))`, RejectBusinessScope: true},
				{Name: "platform_node_total", Expr: `sum(global_cluster_node_total$selector)`, RejectBusinessScope: true},
				{Name: "platform_node_ready_total", Expr: `sum(global_cluster_node_ready_total$selector)`, RejectBusinessScope: true},
				{Name: "platform_cluster_total", Expr: `count(count by (fleet, cluster) (global_cluster_cpu_capacity_cores$selector))`, RejectBusinessScope: true},
				{Name: "platform_pod_total", Expr: `sum(global_cluster_pod_total$selector)`, RejectBusinessScope: true},
				{Name: "platform_running_pod_total", Expr: `sum(global_cluster_running_pod_total$selector)`, RejectBusinessScope: true},
				{Name: "platform_workload_total", Expr: `sum(global_cluster_workload_total$selector)`, RejectBusinessScope: true},
				{Name: "platform_workspace_total", Expr: `count(count by (workspace) (global_namespace_info$selector))`},
				{Name: "platform_namespace_total", Expr: `count(global_namespace_info$selector)`},
				{Name: "platform_workspace_namespace_total", Expr: `sum(global_workspace_namespace_total$selector)`},
				{Name: "platform_workspace_cpu_used_cores", Aliases: []string{"platform_workspace_cpu_usage"}, Expr: `sum(global_workspace_cpu_used_cores$selector)`},
				{Name: "platform_workspace_cpu_requests_cores", Expr: `sum(global_workspace_cpu_requests_cores$selector)`},
				{Name: "platform_workspace_cpu_limits_cores", Aliases: []string{"platform_workspace_cpu_limit"}, Expr: `sum(global_workspace_cpu_limits_cores$selector)`},
				{Name: "platform_workspace_cpu_requests_usage_percent", Expr: `(sum(global_workspace_cpu_used_cores$selector) / sum(global_workspace_cpu_requests_cores$selector))`},
				{Name: "platform_workspace_cpu_limits_usage_percent", Expr: `(sum(global_workspace_cpu_used_cores$selector) / sum(global_workspace_cpu_limits_cores$selector))`},
				{Name: "platform_workspace_memory_used_bytes", Aliases: []string{"platform_workspace_memory_usage"}, Expr: `sum(global_workspace_memory_used_bytes$selector)`},
				{Name: "platform_workspace_memory_requests_bytes", Expr: `sum(global_workspace_memory_requests_bytes$selector)`},
				{Name: "platform_workspace_memory_limits_bytes", Aliases: []string{"platform_workspace_memory_limit"}, Expr: `sum(global_workspace_memory_limits_bytes$selector)`},
				{Name: "platform_workspace_memory_requests_usage_percent", Expr: `(sum(global_workspace_memory_used_bytes$selector) / sum(global_workspace_memory_requests_bytes$selector))`},
				{Name: "platform_workspace_memory_limits_usage_percent", Expr: `(sum(global_workspace_memory_used_bytes$selector) / sum(global_workspace_memory_limits_bytes$selector))`},
				{Name: "platform_workspace_pvc_used_bytes", Aliases: []string{"platform_workspace_pvc_usage"}, Expr: `sum(global_workspace_pvc_used_bytes$selector)`},
				{Name: "platform_workspace_pvc_requested_bytes", Aliases: []string{"platform_workspace_pvc_limit"}, Expr: `sum(global_workspace_pvc_requested_bytes$selector)`},
				{Name: "platform_workspace_pvc_used_bytes_by_storage_type", Expr: `sum(global_workspace_pvc_used_bytes$selector)`},
				{Name: "platform_workspace_pvc_requested_bytes_by_storage_type", Expr: `sum(global_workspace_pvc_requested_bytes$selector)`},
				{Name: "platform_workspace_fleet_total", Expr: `count(count by (fleet) (global_namespace_info$selector))`},
				{Name: "platform_workspace_cluster_total", Expr: `count(count by (fleet, cluster) (global_namespace_info$selector))`},
				{Name: "platform_workspace_route_total", Expr: `sum(global_ingress_info$selector_without_workspace * on(fleet, cluster, namespace) group_left(workspace) max by (fleet, cluster, namespace, workspace) (global_namespace_info$selector))`},
				{Name: "platform_workspace_pvc_total", Expr: `sum(global_workspace_pvc_total$selector)`},
				{Name: "platform_workspace_pvc_total_by_storage_type", Expr: `sum(global_workspace_pvc_total$selector)`},
				{Name: "platform_workspace_pod_total", Expr: `sum(global_workspace_pod_total$selector)`},
				{Name: "platform_workspace_pod_running", Expr: `sum(global_pod_phase$selector_phase_Running)`},
				{Name: "platform_workspace_pod_succeeded", Expr: `sum(global_pod_phase$selector_phase_Succeeded)`},
				{Name: "platform_workspace_pod_failed", Expr: `sum(global_pod_phase$selector_phase_Failed)`},
				{Name: "platform_workspace_pod_pending", Expr: `sum(global_pod_phase$selector_phase_Pending)`},
				{Name: "platform_workspace_pod_unknown", Expr: `sum(global_pod_phase$selector_phase_Unknown)`},
				{Name: "platform_workspace_pod_oomkilled", Expr: `sum(global_workspace_pod_oomkilled_total$selector)`},
				{Name: "platform_workspace_pod_restart", Expr: `sum(global_pod_restart_count$selector)`},
				{Name: "platform_workspace_pod_guaranteed", Expr: `sum(global_pod_qos_class$selector_qos_class_Guaranteed)`},
				{Name: "platform_workspace_pod_burstable", Expr: `sum(global_pod_qos_class$selector_qos_class_Burstable)`},
				{Name: "platform_workspace_pod_besteffort", Expr: `sum(global_pod_qos_class$selector_qos_class_BestEffort)`},
				{Name: "platform_workspace_deployment_total", Expr: `sum(global_workspace_deployment_total$selector)`},
				{Name: "platform_workspace_statefulset_total", Expr: `sum(global_workspace_statefulset_total$selector)`},
				{Name: "platform_workspace_daemonset_total", Expr: `sum(global_workspace_daemonset_total$selector)`},
				{Name: "platform_workspace_job_total", Expr: `sum(global_workspace_job_total$selector)`},
				{Name: "platform_workspace_service_total", Expr: `sum(global_workspace_service_total$selector)`},
				{Name: "platform_workspace_resourcequota_hard", Expr: `sum by (resource) (global_workspace_resourcequota_hard$selector)`},
				{Name: "platform_workspace_resourcequota_used", Expr: `sum by (resource) (global_workspace_resourcequota_used$selector)`},
				{Name: "platform_workspace_resourcequota_usage_percent", Expr: `(sum by (resource) (global_workspace_resourcequota_used$selector) / sum by (resource) (global_workspace_resourcequota_hard$selector))`},
				{Name: "platform_namespace_cpu_used_cores", Expr: `sum(global_namespace_cpu_used_cores$selector)`},
				{Name: "platform_namespace_cpu_requests_cores", Expr: `sum(global_namespace_cpu_requests_cores$selector)`},
				{Name: "platform_namespace_cpu_limits_cores", Expr: `sum(global_namespace_cpu_limits_cores$selector)`},
				{Name: "platform_namespace_cpu_requests_usage_percent", Expr: `(sum(global_namespace_cpu_used_cores$selector) / sum(global_namespace_cpu_requests_cores$selector))`},
				{Name: "platform_namespace_cpu_limits_usage_percent", Expr: `(sum(global_namespace_cpu_used_cores$selector) / sum(global_namespace_cpu_limits_cores$selector))`},
				{Name: "platform_namespace_memory_used_bytes", Expr: `sum(global_namespace_memory_used_bytes$selector)`},
				{Name: "platform_namespace_memory_requests_bytes", Expr: `sum(global_namespace_memory_requests_bytes$selector)`},
				{Name: "platform_namespace_memory_limits_bytes", Expr: `sum(global_namespace_memory_limits_bytes$selector)`},
				{Name: "platform_namespace_memory_requests_usage_percent", Expr: `(sum(global_namespace_memory_used_bytes$selector) / sum(global_namespace_memory_requests_bytes$selector))`},
				{Name: "platform_namespace_memory_limits_usage_percent", Expr: `(sum(global_namespace_memory_used_bytes$selector) / sum(global_namespace_memory_limits_bytes$selector))`},
				{Name: "platform_namespace_resourcequota_hard", Expr: `sum by (resource) (global_namespace_resourcequota_hard$selector)`},
				{Name: "platform_namespace_resourcequota_used", Expr: `sum by (resource) (global_namespace_resourcequota_used$selector)`},
				{Name: "platform_namespace_resourcequota_usage_percent", Expr: `(sum by (resource) (global_namespace_resourcequota_used$selector) / sum by (resource) (global_namespace_resourcequota_hard$selector))`},
				{Name: "platform_namespace_pod_oomkilled", Expr: `sum(global_namespace_pod_oomkilled_total$selector)`},
				{Name: "platform_namespace_pod_waiting", Expr: `sum(global_namespace_pod_waiting_total$selector)`},
				{Name: "platform_namespace_pod_restart_count", Expr: `sum(global_pod_restart_count$selector)`},
				{Name: "platform_namespace_pod_restart_increase_1h", Expr: `sum(increase(global_pod_restart_count$selector[1h]))`},
				{Name: "platform_deployment_total", Expr: `count(global_deployment_info$selector)`},
				{Name: "platform_statefulset_total", Expr: `count(global_statefulset_info$selector)`},
				{Name: "platform_daemonset_total", Expr: `count(global_daemonset_info$selector)`},
				{Name: "platform_job_total", Expr: `count(global_job_info$selector)`},
				{Name: "platform_cronjob_total", Expr: `count(global_cronjob_info$selector)`},
				{Name: "platform_service_total", Expr: `count(global_service_info$selector)`},
			},
		},
		"region": {
			Name:   "region",
			Labels: []string{"fleet"},
			Templates: []metricTemplate{
				{Name: "fleet_cpu_usage_cores", Aliases: []string{"region_cpu_usage_cores"}, Expr: `sum by (fleet) (global_fleet_cpu_usage_cores$selector)`},
				{Name: "fleet_cpu_capacity_cores", Aliases: []string{"region_cpu_capacity_cores"}, Expr: `sum by (fleet) (global_fleet_cpu_capacity_cores$selector)`},
				{Name: "fleet_cpu_usage_percent", Aliases: []string{"region_cpu_usage_percent"}, Expr: `(sum by (fleet) (global_fleet_cpu_usage_cores$selector) / sum by (fleet) (global_fleet_cpu_capacity_cores$selector))`},
				{Name: "fleet_memory_usage_bytes", Aliases: []string{"region_memory_usage_bytes"}, Expr: `sum by (fleet) (global_fleet_memory_usage_bytes$selector)`},
				{Name: "fleet_memory_capacity_bytes", Aliases: []string{"region_memory_capacity_bytes"}, Expr: `sum by (fleet) (global_fleet_memory_capacity_bytes$selector)`},
				{Name: "fleet_memory_usage_percent", Aliases: []string{"region_memory_usage_percent"}, Expr: `(sum by (fleet) (global_fleet_memory_usage_bytes$selector) / sum by (fleet) (global_fleet_memory_capacity_bytes$selector))`},
				{Name: "fleet_storage_usage_bytes", Aliases: []string{"region_storage_usage_bytes"}, Expr: `sum by (fleet) (global_fleet_storage_usage_bytes$selector)`},
				{Name: "fleet_storage_capacity_bytes", Aliases: []string{"region_storage_capacity_bytes"}, Expr: `sum by (fleet) (global_fleet_storage_capacity_bytes$selector)`},
				{Name: "fleet_storage_usage_percent", Aliases: []string{"region_storage_usage_percent"}, Expr: `(sum by (fleet) (global_fleet_storage_usage_bytes$selector) / sum by (fleet) (global_fleet_storage_capacity_bytes$selector))`},
				{Name: "fleet_disk_used_bytes", Aliases: []string{"region_disk_used_bytes"}, Expr: `sum by (fleet) (global_fleet_disk_used_bytes$selector)`},
				{Name: "fleet_disk_capacity_bytes", Aliases: []string{"region_disk_capacity_bytes"}, Expr: `sum by (fleet) (global_fleet_disk_capacity_bytes$selector)`},
				{Name: "fleet_disk_usage_percent", Aliases: []string{"region_disk_usage_percent"}, Expr: `(sum by (fleet) (global_fleet_disk_used_bytes$selector) / sum by (fleet) (global_fleet_disk_capacity_bytes$selector))`},
				{Name: "fleet_node_total", Aliases: []string{"region_node_total"}, Expr: `sum by (fleet) (global_fleet_node_total$selector)`},
				{Name: "fleet_node_ready_total", Aliases: []string{"region_node_ready_total"}, Expr: `sum by (fleet) (global_fleet_node_ready_total$selector)`},
				{Name: "fleet_cluster_total", Aliases: []string{"region_cluster_total"}, Expr: `sum by (fleet) (global_fleet_cluster_total$selector)`},
				{Name: "fleet_namespace_total", Aliases: []string{"region_namespace_total"}, Expr: `count by (fleet) (global_namespace_info$selector)`},
				{Name: "fleet_workspace_total", Aliases: []string{"region_workspace_total"}, Expr: `count by (fleet) (count by (fleet, workspace) (global_workspace_namespace_total$selector))`},
				{Name: "fleet_relay_up", Aliases: []string{"region_relay_up", "fleet_adapter_up", "region_adapter_up"}, Expr: `global_fleet_relay_up$selector`},
				{Name: "fleet_freshness_timestamp_seconds", Aliases: []string{"region_freshness_timestamp_seconds"}, Expr: `global_fleet_relay_last_successful_collect_timestamp_seconds$selector`},
			},
		},
		"cluster": {
			Name:   "cluster",
			Labels: []string{"fleet", "cluster"},
			Templates: []metricTemplate{
				{Name: "cluster_cpu_usage_cores", Expr: `sum by (fleet, cluster) (global_cluster_cpu_usage_cores$selector)`},
				{Name: "cluster_cpu_requests_cores", Expr: `sum by (fleet, cluster) (global_cluster_cpu_requests_cores$selector)`},
				{Name: "cluster_cpu_limits_cores", Expr: `sum by (fleet, cluster) (global_cluster_cpu_limits_cores$selector)`},
				{Name: "cluster_cpu_capacity_cores", Expr: `sum by (fleet, cluster) (global_cluster_cpu_capacity_cores$selector)`},
				{Name: "cluster_cpu_usage_percent", Expr: `(sum by (fleet, cluster) (global_cluster_cpu_usage_cores$selector) / sum by (fleet, cluster) (global_cluster_cpu_capacity_cores$selector))`},
				{Name: "cluster_cpu_requests_percent", Expr: `(sum by (fleet, cluster) (global_cluster_cpu_requests_cores$selector) / sum by (fleet, cluster) (global_cluster_cpu_capacity_cores$selector))`},
				{Name: "cluster_cpu_limits_percent", Expr: `(sum by (fleet, cluster) (global_cluster_cpu_limits_cores$selector) / sum by (fleet, cluster) (global_cluster_cpu_capacity_cores$selector))`},
				{Name: "cluster_memory_usage_bytes", Expr: `sum by (fleet, cluster) (global_cluster_memory_usage_bytes$selector)`},
				{Name: "cluster_memory_requests_bytes", Expr: `sum by (fleet, cluster) (global_cluster_memory_requests_bytes$selector)`},
				{Name: "cluster_memory_limits_bytes", Expr: `sum by (fleet, cluster) (global_cluster_memory_limits_bytes$selector)`},
				{Name: "cluster_memory_capacity_bytes", Expr: `sum by (fleet, cluster) (global_cluster_memory_capacity_bytes$selector)`},
				{Name: "cluster_memory_usage_percent", Expr: `(sum by (fleet, cluster) (global_cluster_memory_usage_bytes$selector) / sum by (fleet, cluster) (global_cluster_memory_capacity_bytes$selector))`},
				{Name: "cluster_memory_requests_percent", Expr: `(sum by (fleet, cluster) (global_cluster_memory_requests_bytes$selector) / sum by (fleet, cluster) (global_cluster_memory_capacity_bytes$selector))`},
				{Name: "cluster_memory_limits_percent", Expr: `(sum by (fleet, cluster) (global_cluster_memory_limits_bytes$selector) / sum by (fleet, cluster) (global_cluster_memory_capacity_bytes$selector))`},
				{Name: "cluster_disk_used_bytes", Expr: `sum by (fleet, cluster) (global_cluster_disk_used_bytes$selector)`},
				{Name: "cluster_disk_capacity_bytes", Expr: `sum by (fleet, cluster) (global_cluster_disk_capacity_bytes$selector)`},
				{Name: "cluster_disk_usage_percent", Expr: `(sum by (fleet, cluster) (global_cluster_disk_used_bytes$selector) / sum by (fleet, cluster) (global_cluster_disk_capacity_bytes$selector))`},
				{Name: "cluster_node_total", Expr: `sum by (fleet, cluster) (global_cluster_node_total$selector)`},
				{Name: "cluster_node_ready_total", Expr: `sum by (fleet, cluster) (global_cluster_node_ready_total$selector)`},
				{Name: "cluster_ready", Expr: `sum by (fleet, cluster) (global_cluster_ready$selector)`},
				{Name: "cluster_pod_total", Expr: `sum by (fleet, cluster) (global_cluster_pod_total$selector)`},
				{Name: "cluster_pod_capacity", Expr: `sum by (fleet, cluster) (global_cluster_pod_capacity$selector)`},
				{Name: "cluster_pod_usage_percent", Expr: `(sum by (fleet, cluster) (global_cluster_pod_total$selector) / sum by (fleet, cluster) (global_cluster_pod_capacity$selector))`},
				{Name: "cluster_running_pod_total", Expr: `sum by (fleet, cluster) (global_cluster_running_pod_total$selector)`},
				{Name: "cluster_workload_total", Expr: `sum by (fleet, cluster) (global_cluster_workload_total$selector)`},
				{Name: "cluster_pod_phase", Expr: `sum by (fleet, cluster, phase) (global_pod_phase$selector)`},
			},
		},
		"node": {
			Name:   "node",
			Labels: []string{"fleet", "cluster", "node"},
			Templates: []metricTemplate{
				{Name: "node_cpu_usage_cores", Expr: `sum by (fleet, cluster, node, node_role) (global_node_cpu_usage_cores$selector)`},
				{Name: "node_cpu_allocatable_cores", Expr: `sum by (fleet, cluster, node, node_role) (global_node_cpu_allocatable_cores$selector)`},
				{Name: "node_memory_usage_bytes", Expr: `sum by (fleet, cluster, node, node_role) (global_node_memory_usage_bytes$selector)`},
				{Name: "node_memory_allocatable_bytes", Expr: `sum by (fleet, cluster, node, node_role) (global_node_memory_allocatable_bytes$selector)`},
				{Name: "node_pod_total", Expr: `sum by (fleet, cluster, node, node_role) (global_node_pod_total$selector)`},
				{Name: "node_pod_capacity", Expr: `sum by (fleet, cluster, node, node_role) (global_node_pod_capacity$selector)`},
				{Name: "node_ready", Expr: `sum by (fleet, cluster, node, node_role) (global_node_ready$selector)`},
			},
		},
		"workspace": {
			Name:   "workspace",
			Labels: []string{"fleet", "workspace"},
			Templates: []metricTemplate{
				{Name: "workspace_cpu_used_cores", Expr: `sum by (fleet, workspace) (global_workspace_cpu_used_cores$selector)`},
				{Name: "workspace_cpu_requests_cores", Expr: `sum by (fleet, workspace) (global_workspace_cpu_requests_cores$selector)`},
				{Name: "workspace_cpu_limits_cores", Expr: `sum by (fleet, workspace) (global_workspace_cpu_limits_cores$selector)`},
				{Name: "workspace_cpu_requests_usage_percent", Expr: `(sum by (fleet, workspace) (global_workspace_cpu_used_cores$selector) / sum by (fleet, workspace) (global_workspace_cpu_requests_cores$selector))`},
				{Name: "workspace_cpu_limits_usage_percent", Expr: `(sum by (fleet, workspace) (global_workspace_cpu_used_cores$selector) / sum by (fleet, workspace) (global_workspace_cpu_limits_cores$selector))`},
				{Name: "workspace_memory_used_bytes", Expr: `sum by (fleet, workspace) (global_workspace_memory_used_bytes$selector)`},
				{Name: "workspace_memory_requests_bytes", Expr: `sum by (fleet, workspace) (global_workspace_memory_requests_bytes$selector)`},
				{Name: "workspace_memory_limits_bytes", Expr: `sum by (fleet, workspace) (global_workspace_memory_limits_bytes$selector)`},
				{Name: "workspace_memory_requests_usage_percent", Expr: `(sum by (fleet, workspace) (global_workspace_memory_used_bytes$selector) / sum by (fleet, workspace) (global_workspace_memory_requests_bytes$selector))`},
				{Name: "workspace_memory_limits_usage_percent", Expr: `(sum by (fleet, workspace) (global_workspace_memory_used_bytes$selector) / sum by (fleet, workspace) (global_workspace_memory_limits_bytes$selector))`},
				{Name: "workspace_pvc_requested_bytes", Expr: `sum by (fleet, workspace) (global_workspace_pvc_requested_bytes$selector)`},
				{Name: "workspace_pvc_used_bytes", Expr: `sum by (fleet, workspace) (global_workspace_pvc_used_bytes$selector)`},
				{Name: "workspace_pvc_total", Expr: `sum by (fleet, workspace) (global_workspace_pvc_total$selector)`},
				{Name: "workspace_pvc_requested_bytes_by_storage_type", Expr: `sum by (fleet, workspace, storage_type) (global_workspace_pvc_requested_bytes$selector)`},
				{Name: "workspace_pvc_used_bytes_by_storage_type", Expr: `sum by (fleet, workspace, storage_type) (global_workspace_pvc_used_bytes$selector)`},
				{Name: "workspace_pvc_total_by_storage_type", Expr: `sum by (fleet, workspace, storage_type) (global_workspace_pvc_total$selector)`},
				{Name: "workspace_pvc_requested_usage_percent", Expr: `(sum by (fleet, workspace) (global_workspace_pvc_used_bytes$selector) / sum by (fleet, workspace) (global_workspace_pvc_requested_bytes$selector))`},
				{Name: "workspace_resourcequota_hard", Expr: `sum by (fleet, workspace, resource) (global_workspace_resourcequota_hard$selector)`},
				{Name: "workspace_resourcequota_used", Expr: `sum by (fleet, workspace, resource) (global_workspace_resourcequota_used$selector)`},
				{Name: "workspace_resourcequota_usage_percent", Expr: `(sum by (fleet, workspace, resource) (global_workspace_resourcequota_used$selector) / sum by (fleet, workspace, resource) (global_workspace_resourcequota_hard$selector))`},
				{Name: "workspace_cluster_total", Expr: `count by (fleet, workspace) (count by (fleet, cluster, workspace) (global_namespace_info$selector))`},
				{Name: "workspace_cluster_namespace_total", Expr: `count by (fleet, cluster, workspace) (global_namespace_info$selector)`},
				{Name: "workspace_pod_total", Expr: `sum by (fleet, workspace) (global_workspace_pod_total$selector)`},
				{Name: "workspace_running_pod_total", Expr: `sum by (fleet, workspace) (global_workspace_running_pod_total$selector)`},
				{Name: "workspace_workload_total", Expr: `sum by (fleet, workspace) (global_workspace_workload_total$selector)`},
				{Name: "workspace_namespace_total", Expr: `sum by (fleet, workspace) (global_workspace_namespace_total$selector)`},
				{Name: "workspace_cluster_cpu_used_cores", Expr: `sum by (fleet, cluster, workspace) (global_workspace_cpu_used_cores$selector)`},
				{Name: "workspace_cluster_memory_used_bytes", Expr: `sum by (fleet, cluster, workspace) (global_workspace_memory_used_bytes$selector)`},
				{Name: "workspace_cluster_pvc_requested_bytes", Expr: `sum by (fleet, cluster, workspace) (global_workspace_pvc_requested_bytes$selector)`},
				{Name: "workspace_cluster_pvc_used_bytes", Expr: `sum by (fleet, cluster, workspace) (global_workspace_pvc_used_bytes$selector)`},
				{Name: "workspace_cluster_pvc_total", Expr: `sum by (fleet, cluster, workspace) (global_workspace_pvc_total$selector)`},
				{Name: "workspace_cluster_pvc_requested_bytes_by_storage_type", Expr: `sum by (fleet, cluster, workspace, storage_type) (global_workspace_pvc_requested_bytes$selector)`},
				{Name: "workspace_cluster_pvc_used_bytes_by_storage_type", Expr: `sum by (fleet, cluster, workspace, storage_type) (global_workspace_pvc_used_bytes$selector)`},
				{Name: "workspace_cluster_pvc_total_by_storage_type", Expr: `sum by (fleet, cluster, workspace, storage_type) (global_workspace_pvc_total$selector)`},
				{Name: "workspace_cluster_pod_total", Expr: `sum by (fleet, cluster, workspace) (global_workspace_pod_total$selector)`},
				{Name: "workspace_cluster_workload_total", Expr: `sum by (fleet, cluster, workspace) (global_workspace_workload_total$selector)`},
				{Name: "workspace_deployment_total", Expr: `sum by (fleet, workspace) (global_workspace_deployment_total$selector)`},
				{Name: "workspace_statefulset_total", Expr: `sum by (fleet, workspace) (global_workspace_statefulset_total$selector)`},
				{Name: "workspace_daemonset_total", Expr: `sum by (fleet, workspace) (global_workspace_daemonset_total$selector)`},
				{Name: "workspace_job_total", Expr: `sum by (fleet, workspace) (global_workspace_job_total$selector)`},
				{Name: "workspace_cronjob_total", Expr: `sum by (fleet, workspace) (global_workspace_cronjob_total$selector)`},
				{Name: "workspace_service_total", Expr: `sum by (fleet, workspace) (global_workspace_service_total$selector)`},
				{Name: "workspace_route_total", Expr: `sum by (fleet, workspace) (global_ingress_info$selector_without_workspace * on(fleet, cluster, namespace) group_left(workspace) max by (fleet, cluster, namespace, workspace) (global_namespace_info$selector))`},
				{Name: "workspace_cluster_route_total", Expr: `sum by (fleet, cluster, workspace) (global_ingress_info$selector_without_workspace * on(fleet, cluster, namespace) group_left(workspace) max by (fleet, cluster, namespace, workspace) (global_namespace_info$selector))`},
				{Name: "workspace_pod_phase", Expr: `sum by (fleet, workspace, phase) (global_pod_phase$selector)`},
			},
		},
		"namespace": {
			Name:   "namespace",
			Labels: []string{"fleet", "cluster", "workspace", "namespace"},
			Templates: []metricTemplate{
				{Name: "namespace_info", Expr: `global_namespace_info$selector`},
				{Name: "namespace_cpu_used_cores", Expr: `sum by (fleet, cluster, workspace, namespace) (global_namespace_cpu_used_cores$selector)`},
				{Name: "namespace_cpu_requests_cores", Expr: `sum by (fleet, cluster, workspace, namespace) (global_namespace_cpu_requests_cores$selector)`},
				{Name: "namespace_cpu_limits_cores", Expr: `sum by (fleet, cluster, workspace, namespace) (global_namespace_cpu_limits_cores$selector)`},
				{Name: "namespace_cpu_requests_usage_percent", Expr: `(sum by (fleet, cluster, workspace, namespace) (global_namespace_cpu_used_cores$selector) / sum by (fleet, cluster, workspace, namespace) (global_namespace_cpu_requests_cores$selector))`},
				{Name: "namespace_cpu_limits_usage_percent", Expr: `(sum by (fleet, cluster, workspace, namespace) (global_namespace_cpu_used_cores$selector) / sum by (fleet, cluster, workspace, namespace) (global_namespace_cpu_limits_cores$selector))`},
				{Name: "namespace_memory_used_bytes", Expr: `sum by (fleet, cluster, workspace, namespace) (global_namespace_memory_used_bytes$selector)`},
				{Name: "namespace_memory_requests_bytes", Expr: `sum by (fleet, cluster, workspace, namespace) (global_namespace_memory_requests_bytes$selector)`},
				{Name: "namespace_memory_limits_bytes", Expr: `sum by (fleet, cluster, workspace, namespace) (global_namespace_memory_limits_bytes$selector)`},
				{Name: "namespace_memory_requests_usage_percent", Expr: `(sum by (fleet, cluster, workspace, namespace) (global_namespace_memory_used_bytes$selector) / sum by (fleet, cluster, workspace, namespace) (global_namespace_memory_requests_bytes$selector))`},
				{Name: "namespace_memory_limits_usage_percent", Expr: `(sum by (fleet, cluster, workspace, namespace) (global_namespace_memory_used_bytes$selector) / sum by (fleet, cluster, workspace, namespace) (global_namespace_memory_limits_bytes$selector))`},
				{Name: "namespace_pvc_requested_bytes", Expr: `sum by (fleet, cluster, workspace, namespace) (global_namespace_pvc_requested_bytes$selector)`},
				{Name: "namespace_pvc_used_bytes", Expr: `sum by (fleet, cluster, workspace, namespace) (global_namespace_pvc_used_bytes$selector)`},
				{Name: "namespace_pvc_requested_bytes_by_storage_type", Expr: `sum by (fleet, cluster, workspace, namespace, storage_type) (global_namespace_pvc_requested_bytes$selector)`},
				{Name: "namespace_pvc_used_bytes_by_storage_type", Expr: `sum by (fleet, cluster, workspace, namespace, storage_type) (global_namespace_pvc_used_bytes$selector)`},
				{Name: "namespace_pvc_requested_usage_percent", Expr: `(sum by (fleet, cluster, workspace, namespace) (global_namespace_pvc_used_bytes$selector) / sum by (fleet, cluster, workspace, namespace) (global_namespace_pvc_requested_bytes$selector))`},
				{Name: "namespace_resourcequota_hard", Expr: `sum by (fleet, cluster, workspace, namespace, resource) (global_namespace_resourcequota_hard$selector)`},
				{Name: "namespace_resourcequota_used", Expr: `sum by (fleet, cluster, workspace, namespace, resource) (global_namespace_resourcequota_used$selector)`},
				{Name: "namespace_resourcequota_usage_percent", Expr: `(sum by (fleet, cluster, workspace, namespace, resource) (global_namespace_resourcequota_used$selector) / sum by (fleet, cluster, workspace, namespace, resource) (global_namespace_resourcequota_hard$selector))`},
				{Name: "namespace_pod_total", Expr: `sum by (fleet, cluster, workspace, namespace) (global_namespace_pod_total$selector)`},
				{Name: "namespace_running_pod_total", Expr: `sum by (fleet, cluster, workspace, namespace) (global_namespace_running_pod_total$selector)`},
				{Name: "namespace_workload_total", Expr: `sum by (fleet, cluster, workspace, namespace) (global_namespace_workload_total$selector)`},
				{Name: "namespace_pod_phase", Expr: `sum by (fleet, cluster, workspace, namespace, phase) (global_pod_phase$selector)`},
				{Name: "namespace_pod_oomkilled_total", Expr: `sum by (fleet, cluster, workspace, namespace) (global_namespace_pod_oomkilled_total$selector)`},
				{Name: "namespace_pod_waiting_total", Expr: `sum by (fleet, cluster, workspace, namespace, reason) (global_namespace_pod_waiting_total$selector)`},
				{Name: "namespace_pod_restart_count", Expr: `sum by (fleet, cluster, workspace, namespace) (global_pod_restart_count$selector)`},
				{Name: "namespace_pod_restart_increase_1h", Expr: `sum by (fleet, cluster, workspace, namespace) (increase(global_pod_restart_count$selector[1h]))`},
			},
		},
		"workload": {
			Name:   "workload",
			Labels: []string{"fleet", "cluster", "workspace", "namespace"},
			Templates: []metricTemplate{
				{Name: "pod_info", Expr: `global_pod_info$selector`},
				{Name: "pod_phase", Expr: `global_pod_phase$selector`},
				{Name: "pod_qos_class", Expr: `global_pod_qos_class$selector`},
				{Name: "pod_restart_count", Expr: `global_pod_restart_count$selector`},
				{Name: "deployment_info", Expr: `global_deployment_info$selector`},
				{Name: "statefulset_info", Expr: `global_statefulset_info$selector`},
				{Name: "daemonset_info", Expr: `global_daemonset_info$selector`},
				{Name: "job_info", Expr: `global_job_info$selector`},
				{Name: "cronjob_info", Expr: `global_cronjob_info$selector`},
				{Name: "service_info", Expr: `global_service_info$selector`},
				{Name: "ingress_info", Expr: `global_ingress_info$selector`},
			},
		},
		"component": {
			Name:   "component",
			Labels: []string{"fleet", "cluster"},
			Components: map[string][]metricTemplate{
				"etcd": {
					{Name: "etcd_up", Expr: `sum by (fleet, cluster) (global_etcd_up$selector)`},
					{Name: "etcd_has_leader", Expr: `sum by (fleet, cluster) (global_etcd_has_leader$selector)`},
					{Name: "etcd_backend_commit_duration_seconds_p99", Expr: `avg by (fleet, cluster) (global_etcd_backend_commit_duration_seconds_p99$selector)`},
					{Name: "etcd_request_failures_rate", Expr: `sum by (fleet, cluster) (global_etcd_request_failures_rate$selector)`},
				},
				"apiserver": {
					{Name: "apiserver_request_qps", Expr: `sum by (fleet, cluster) (global_apiserver_request_qps$selector)`},
					{Name: "apiserver_request_duration_seconds_p99", Expr: `avg by (fleet, cluster) (global_apiserver_request_duration_seconds_p99$selector)`},
					{Name: "apiserver_request_errors_rate", Expr: `sum by (fleet, cluster) (global_apiserver_request_errors_rate$selector)`},
				},
				"scheduler": {
					{Name: "scheduler_schedule_attempts_rate", Expr: `sum by (fleet, cluster) (global_scheduler_schedule_attempts_rate$selector)`},
					{Name: "scheduler_e2e_scheduling_duration_seconds_p99", Expr: `avg by (fleet, cluster) (global_scheduler_e2e_scheduling_duration_seconds_p99$selector)`},
					{Name: "scheduler_schedule_failures_rate", Expr: `sum by (fleet, cluster) (global_scheduler_schedule_failures_rate$selector)`},
				},
			},
		},
		"alert": {
			Name:   "alert",
			Labels: []string{"fleet", "cluster", "workspace", "namespace", "severity", "alertstate", "alertname", "rule_group", "rule_id", "rule_level", "rule_type", "alerttype"},
			Templates: []metricTemplate{
				{Name: "alert_total", Expr: `sum by (fleet, severity, alertstate) (global_alerts$selector)`},
				{Name: "cluster_alert_total", Expr: `sum by (fleet, cluster, severity, alertstate) (global_alerts$selector)`},
				{Name: "namespace_alert_total", Expr: `sum by (fleet, cluster, namespace, severity, alertstate) (global_alerts$selector)`},
				{Name: "rule_alert_total", Expr: `sum by (fleet, rule_group, rule_id, severity, alertstate) (global_alerts$selector)`},
				{Name: "alertname_total", Expr: `sum by (fleet, alertname, severity, alertstate) (global_alerts$selector)`},
				{Name: "alerts", Expr: `global_alerts$selector`},
			},
		},
	}
}

func (h *Handlers) RegionMetrics(w http.ResponseWriter, r *http.Request) {
	h.handleResourceMetrics(w, r, "region")
}

func (h *Handlers) PlatformMetrics(w http.ResponseWriter, r *http.Request) {
	h.handleResourceMetrics(w, r, "platform")
}

func (h *Handlers) ClusterMetrics(w http.ResponseWriter, r *http.Request) {
	h.handleResourceMetrics(w, r, "cluster")
}

func (h *Handlers) NodeMetrics(w http.ResponseWriter, r *http.Request) {
	h.handleResourceMetrics(w, r, "node")
}

func (h *Handlers) WorkspaceMetrics(w http.ResponseWriter, r *http.Request) {
	h.handleResourceMetrics(w, r, "workspace")
}

func (h *Handlers) NamespaceMetrics(w http.ResponseWriter, r *http.Request) {
	h.handleResourceMetrics(w, r, "namespace")
}

func (h *Handlers) WorkloadMetrics(w http.ResponseWriter, r *http.Request) {
	h.handleResourceMetrics(w, r, "workload")
}

func (h *Handlers) ComponentMetrics(w http.ResponseWriter, r *http.Request) {
	h.handleResourceMetrics(w, r, "component")
}

func (h *Handlers) AlertMetrics(w http.ResponseWriter, r *http.Request) {
	h.handleResourceMetrics(w, r, "alert")
}

func (h *Handlers) handleResourceMetrics(w http.ResponseWriter, r *http.Request, resource string) {
	sets := builtInMetricSets()
	set, ok := sets[resource]
	if !ok {
		errorResponse(w, http.StatusNotFound, response.StatusHealthy, "unknown metrics resource")
		return
	}

	q, err := parseMetricsQuery(r)
	if err != nil {
		errorResponse(w, http.StatusBadRequest, response.StatusHealthy, err.Error())
		return
	}

	templates, err := selectMetricTemplates(set, q)
	if err != nil {
		errorResponse(w, http.StatusBadRequest, response.StatusHealthy, err.Error())
		return
	}

	results := make([]MetricResult, 0, len(templates))
	for i := range templates {
		tmpl := &templates[i]
		autoRouteWorkspaceMetric(tmpl, q.selector)
		result := MetricResult{MetricName: tmpl.Name}
		if err := validateMetricTemplateSelector(*tmpl, q.selector); err != nil {
			result.Error = err.Error()
			results = append(results, result)
			continue
		}
		expr := renderMetricTemplateExpr(tmpl.Expr, q.selector)
		if q.isRange() {
			series, err := h.client.RangeQuery(r.Context(), expr, q.start, q.end, q.step)
			if err != nil {
				result.Error = err.Error()
			} else {
				result.Data = seriesMetricData(series)
			}
		} else {
			samples, err := h.client.InstantQueryAt(r.Context(), expr, q.time)
			if err != nil {
				result.Error = err.Error()
			} else {
				if resource == "alert" && tmpl.Name == "alert_total" {
					samples = fillAlertTotalSeverityBuckets(samples, q.selector)
				}
				result.Data = samplesMetricData(samples)
			}
		}
		results = append(results, result)
	}

	totalItems := sortAndPageMetricResults(results, q)
	resp := MetricsResponse{
		Base:       response.OKBase(),
		Results:    results,
		TotalItems: totalItems,
	}
	if q.sortMetric != "" && !q.isRange() {
		resp.Page = q.page
		resp.TotalPages = pageCount(totalItems, q.limit)
	}
	response.JSON(w, http.StatusOK, resp)
}

var workspaceScopeAutoRoute = map[string]string{
	"platform_pod_total":         `sum(global_workspace_pod_total$selector_without_namespace)`,
	"platform_running_pod_total": `sum(global_workspace_running_pod_total$selector_without_namespace)`,
	"platform_workload_total":    `sum(global_workspace_workload_total$selector_without_namespace)`,
}

// autoRouteWorkspaceMetric rewrites a RejectBusinessScope metric to use the
// workspace-attributed source series when a workspaces selector is present.
// When the route applies, the metric's Expr is replaced and RejectBusinessScope
// is cleared so workspace-scoped queries succeed without a separate metric name.
// Namespace-only selectors (without workspaces) are not routed and still reject.
func autoRouteWorkspaceMetric(tmpl *metricTemplate, selector map[string][]string) {
	if !tmpl.RejectBusinessScope || len(selector["workspace"]) == 0 {
		return
	}
	newExpr, ok := workspaceScopeAutoRoute[tmpl.Name]
	if !ok {
		return
	}
	tmpl.Expr = newExpr
	tmpl.RejectBusinessScope = false
}

func validateMetricTemplateSelector(tmpl metricTemplate, selector map[string][]string) error {
	if !tmpl.RejectBusinessScope {
		return nil
	}
	if len(selector["workspace"]) == 0 && len(selector["namespace"]) == 0 {
		return nil
	}
	message := tmpl.BusinessScopeRejectError
	if message == "" {
		message = "metric uses cluster physical capacity and does not support workspace or namespace selectors"
	}
	return errors.New(message)
}

func renderMetricTemplateExpr(expr string, selector map[string][]string) string {
	effectiveSelector := selectorForMetricExpr(expr, selector)
	replacements := map[string]map[string][]string{
		"$selector_phase_Running":        {"phase": {"Running"}},
		"$selector_phase_Succeeded":      {"phase": {"Succeeded"}},
		"$selector_phase_Failed":         {"phase": {"Failed"}},
		"$selector_phase_Pending":        {"phase": {"Pending"}},
		"$selector_phase_Unknown":        {"phase": {"Unknown"}},
		"$selector_qos_class_Guaranteed": {"qos_class": {"Guaranteed"}},
		"$selector_qos_class_Burstable":  {"qos_class": {"Burstable"}},
		"$selector_qos_class_BestEffort": {"qos_class": {"BestEffort"}},
	}
	for token, fixedLabels := range replacements {
		if strings.Contains(expr, token) {
			expr = strings.ReplaceAll(expr, token, matchers(mergeSelectorLabels(effectiveSelector, fixedLabels)))
		}
	}
	if strings.Contains(expr, "$selector_without_workspace") {
		expr = strings.ReplaceAll(expr, "$selector_without_workspace", matchers(selectorWithoutLabels(effectiveSelector, "workspace")))
	}
	if strings.Contains(expr, "$selector_without_namespace") {
		expr = strings.ReplaceAll(expr, "$selector_without_namespace", matchers(selectorWithoutLabels(effectiveSelector, "namespace")))
	}
	return strings.ReplaceAll(expr, "$selector", matchers(effectiveSelector))
}

func selectorForMetricExpr(expr string, selector map[string][]string) map[string][]string {
	if len(selector["storage_type"]) == 0 || strings.Contains(expr, "_pvc_") || strings.Contains(expr, "storage_type") {
		return selector
	}
	return selectorWithoutLabels(selector, "storage_type")
}

func mergeSelectorLabels(selector, fixed map[string][]string) map[string][]string {
	out := make(map[string][]string, len(selector)+len(fixed))
	for k, v := range selector {
		out[k] = append([]string(nil), v...)
	}
	for k, v := range fixed {
		out[k] = append([]string(nil), v...)
	}
	return out
}

func selectorWithoutLabels(selector map[string][]string, labels ...string) map[string][]string {
	drop := make(map[string]struct{}, len(labels))
	for _, label := range labels {
		drop[label] = struct{}{}
	}
	out := make(map[string][]string, len(selector))
	for key, values := range selector {
		if _, ok := drop[key]; ok {
			continue
		}
		out[key] = append([]string(nil), values...)
	}
	return out
}

func (h *Handlers) TargetMetadata(w http.ResponseWriter, r *http.Request) {
	start, end, err := parseMetadataWindow(r)
	if err != nil {
		errorResponse(w, http.StatusBadRequest, response.StatusHealthy, err.Error())
		return
	}
	values, err := h.client.LabelValues(r.Context(), "__name__", metricMatchesFromRequest(r), start, end)
	if err != nil {
		errorResponse(w, http.StatusBadGateway, response.StatusAdapterFailure, err.Error())
		return
	}
	data := make([]prometheus.Metadata, 0, len(values))
	for _, value := range values {
		data = append(data, prometheus.Metadata{Metric: value})
	}
	response.JSON(w, http.StatusOK, MetadataResponse{Base: response.OKBase(), Data: data})
}

func (h *Handlers) TargetLabelValues(w http.ResponseWriter, r *http.Request) {
	label := r.URL.Query().Get("label")
	if label == "" {
		errorResponse(w, http.StatusBadRequest, response.StatusHealthy, "label query parameter is required")
		return
	}
	start, end, err := parseMetadataWindow(r)
	if err != nil {
		errorResponse(w, http.StatusBadRequest, response.StatusHealthy, err.Error())
		return
	}
	values, err := h.client.LabelValues(r.Context(), label, metricMatchesFromRequest(r), start, end)
	if err != nil {
		errorResponse(w, http.StatusBadGateway, response.StatusAdapterFailure, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, LabelValuesResponse{Base: response.OKBase(), Data: values})
}

func (h *Handlers) TargetLabelSets(w http.ResponseWriter, r *http.Request) {
	metric := r.URL.Query().Get("metric")
	if metric == "" {
		errorResponse(w, http.StatusBadRequest, response.StatusHealthy, "metric query parameter is required")
		return
	}
	start, end, err := parseMetadataWindow(r)
	if err != nil {
		errorResponse(w, http.StatusBadRequest, response.StatusHealthy, err.Error())
		return
	}
	series, err := h.client.Series(r.Context(), []string{metric + matchers(selectorFromMetricsRequest(r))}, start, end)
	if err != nil {
		errorResponse(w, http.StatusBadGateway, response.StatusAdapterFailure, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, LabelSetsResponse{Base: response.OKBase(), Data: series})
}

func parseMetricsQuery(r *http.Request) (metricsQuery, error) {
	q := r.URL.Query()
	mq := metricsQuery{
		selector:     selectorFromMetricsRequest(r),
		metricFilter: q.Get("metrics_filter"),
		component:    q.Get("component"),
		workloadKind: q.Get("workload_kind"),
		sortMetric:   q.Get("sort_metric"),
		sortType:     q.Get("sort_type"),
		page:         parseLimit(q.Get("page"), 1),
		limit:        parseLimit(q.Get("limit"), 5),
	}

	if mq.sortType != "asc" {
		mq.sortType = "desc"
	}

	startRaw := q.Get("start")
	endRaw := q.Get("end")
	timeRaw := q.Get("time")
	if timeRaw != "" && (startRaw != "" || endRaw != "") {
		return mq, fmt.Errorf("'time' and 'start/end' are mutually exclusive")
	}
	if startRaw != "" || endRaw != "" {
		if startRaw == "" || endRaw == "" {
			return mq, fmt.Errorf("both start and end are required for range query")
		}
		start, err := parseUnixTime(startRaw)
		if err != nil {
			return mq, fmt.Errorf("invalid start: %w", err)
		}
		end, err := parseUnixTime(endRaw)
		if err != nil {
			return mq, fmt.Errorf("invalid end: %w", err)
		}
		if !start.Before(end) {
			return mq, fmt.Errorf("start must be before end")
		}
		mq.start = start
		mq.end = end
		step := q.Get("step")
		if step == "" {
			mq.step = defaultMetricsStep
		} else {
			d, err := time.ParseDuration(step)
			if err != nil || d <= 0 {
				return mq, fmt.Errorf("invalid step")
			}
			mq.step = d
		}
		return mq, nil
	}
	if timeRaw != "" {
		ts, err := parseUnixTime(timeRaw)
		if err != nil {
			return mq, fmt.Errorf("invalid time: %w", err)
		}
		mq.time = ts
	} else {
		mq.time = time.Now()
	}
	return mq, nil
}

func selectorFromMetricsRequest(r *http.Request) map[string][]string {
	q := r.URL.Query()
	selector := map[string][]string{}
	if values := parseFleetSelector(q.Get("fleets"), q.Get("regions")); len(values) > 0 {
		selector["fleet"] = values
	}
	if values := parseCSV(q.Get("clusters")); len(values) > 0 {
		selector["cluster"] = values
	}
	if values := parseCSV(q.Get("nodes")); len(values) > 0 {
		selector["node"] = values
	}
	if values := parseCSV(q.Get("workspaces")); len(values) > 0 {
		selector["workspace"] = values
	}
	if values := parseCSV(q.Get("namespaces")); len(values) > 0 {
		selector["namespace"] = values
	}
	if values := parseCSV(q.Get("storage_types") + "," + q.Get("storage_type")); len(values) > 0 {
		selector["storage_type"] = values
	}
	if values := parseCSV(q.Get("workloads")); len(values) > 0 {
		selector["workload"] = values
	}
	if values := parseCSV(q.Get("severities")); len(values) > 0 {
		selector["severity"] = values
	}
	if values := parseCSV(q.Get("alertstates")); len(values) > 0 {
		selector["alertstate"] = values
	}
	if values := parseCSV(q.Get("alertnames")); len(values) > 0 {
		selector["alertname"] = values
	}
	if values := parseCSV(q.Get("rule_groups")); len(values) > 0 {
		selector["rule_group"] = values
	}
	if values := parseCSV(q.Get("rule_ids")); len(values) > 0 {
		selector["rule_id"] = values
	}
	if values := parseCSV(q.Get("rule_levels")); len(values) > 0 {
		selector["rule_level"] = values
	}
	if values := parseCSV(q.Get("rule_types")); len(values) > 0 {
		selector["rule_type"] = values
	}
	if values := parseCSV(q.Get("alerttypes")); len(values) > 0 {
		selector["alerttype"] = values
	}
	return selector
}

func selectMetricTemplates(set metricTemplateSet, q metricsQuery) ([]metricTemplate, error) {
	templates := set.Templates
	if len(set.Components) > 0 {
		if q.component == "" {
			return nil, fmt.Errorf("component query parameter is required")
		}
		var ok bool
		templates, ok = set.Components[q.component]
		if !ok {
			return nil, fmt.Errorf("unknown component %q", q.component)
		}
	}
	filter := q.metricFilter
	if filter == "" && set.Name == "workload" && q.workloadKind != "" {
		switch q.workloadKind {
		case "pod":
			filter = "pod_info|pod_phase|pod_qos_class|pod_restart_count"
		case "deployment", "statefulset", "daemonset", "job", "cronjob", "service", "ingress":
			filter = q.workloadKind + "_info"
		default:
			return nil, fmt.Errorf("unknown workload_kind %q", q.workloadKind)
		}
	}
	if filter == "" && set.Name == "alert" {
		filter = "alert_total|cluster_alert_total|namespace_alert_total|rule_alert_total|alertname_total"
	}
	if filter == "" {
		filter = ".*"
	}
	if !strings.HasPrefix(filter, "^") && !strings.HasSuffix(filter, "$") {
		filter = "^(" + filter + ")$"
	}
	re, err := regexp.Compile(filter)
	if err != nil {
		return nil, fmt.Errorf("invalid metrics_filter: %w", err)
	}
	selected := make([]metricTemplate, 0, len(templates))
	for _, tmpl := range templates {
		if metricTemplateMatches(re, tmpl) {
			selected = append(selected, tmpl)
		}
	}
	if q.metricFilter != "" && len(selected) == 0 {
		return nil, fmt.Errorf("unknown metrics_filter %q", q.metricFilter)
	}
	return selected, nil
}

func metricTemplateMatches(re *regexp.Regexp, tmpl metricTemplate) bool {
	if re.MatchString(tmpl.Name) {
		return true
	}
	for _, alias := range tmpl.Aliases {
		if re.MatchString(alias) {
			return true
		}
	}
	return false
}

func (q metricsQuery) isRange() bool {
	return !q.start.IsZero()
}

func parseUnixTime(raw string) (time.Time, error) {
	sec, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return time.Time{}, err
	}
	return time.Unix(sec, 0), nil
}

func fillAlertTotalSeverityBuckets(samples []prometheus.Sample, selector map[string][]string) []prometheus.Sample {
	fleets := selector["fleet"]
	if len(fleets) == 0 {
		fleetSet := map[string]struct{}{}
		for _, sample := range samples {
			if fleet := sample.Metric["fleet"]; fleet != "" {
				fleetSet[fleet] = struct{}{}
			}
		}
		for fleet := range fleetSet {
			fleets = append(fleets, fleet)
		}
		sort.Strings(fleets)
	}
	if len(fleets) == 0 {
		return samples
	}

	severities := selector["severity"]
	if len(severities) == 0 {
		severities = alertSeverityBuckets
	}
	states := selector["alertstate"]
	if len(states) == 0 {
		states = alertStateBuckets
	}

	seen := make(map[string]struct{}, len(samples))
	for _, sample := range samples {
		key := strings.Join([]string{sample.Metric["fleet"], sample.Metric["severity"], sample.Metric["alertstate"]}, "\xff")
		seen[key] = struct{}{}
	}
	for _, fleet := range fleets {
		for _, severity := range severities {
			for _, state := range states {
				key := strings.Join([]string{fleet, severity, state}, "\xff")
				if _, ok := seen[key]; ok {
					continue
				}
				samples = append(samples, prometheus.Sample{
					Metric: map[string]string{
						"fleet":      fleet,
						"severity":   severity,
						"alertstate": state,
					},
					Value: 0,
				})
			}
		}
	}
	return samples
}

func samplesMetricData(samples []prometheus.Sample) MetricData {
	values := make([]MetricValue, 0, len(samples))
	for _, sample := range samples {
		ts := sample.Timestamp
		if ts.IsZero() {
			ts = time.Now()
		}
		point := MetricPoint{float64(ts.Unix()), strconv.FormatFloat(sample.Value, 'f', -1, 64)}
		values = append(values, MetricValue{Metric: sample.Metric, Value: &point})
	}
	return MetricData{ResultType: "vector", Result: values}
}

func seriesMetricData(series []prometheus.Series) MetricData {
	values := make([]MetricValue, 0, len(series))
	for _, item := range series {
		points := make([]MetricPoint, 0, len(item.Points))
		for _, p := range item.Points {
			points = append(points, MetricPoint{float64(p.Timestamp.Unix()), strconv.FormatFloat(p.Value, 'f', -1, 64)})
		}
		values = append(values, MetricValue{Metric: item.Metric, Values: points})
	}
	return MetricData{ResultType: "matrix", Result: values}
}

func sortAndPageMetricResults(results []MetricResult, q metricsQuery) int {
	sortMetric := canonicalResultMetricName(results, q.sortMetric)
	if q.sortMetric == "" || q.isRange() {
		total := 0
		for _, result := range results {
			if len(result.Data.Result) > total {
				total = len(result.Data.Result)
			}
		}
		return total
	}

	var order []string
	for _, result := range results {
		if result.MetricName != sortMetric || result.Data.ResultType != "vector" {
			continue
		}
		sort.SliceStable(result.Data.Result, func(i, j int) bool {
			iv := metricPointValue(result.Data.Result[i].Value)
			jv := metricPointValue(result.Data.Result[j].Value)
			if q.sortType == "asc" {
				return iv < jv
			}
			return iv > jv
		})
		for _, value := range result.Data.Result {
			order = append(order, metricIdentity(value.Metric))
		}
		break
	}
	if len(order) == 0 {
		return 0
	}

	ordinal := make(map[string]int, len(order))
	for i, key := range order {
		ordinal[key] = i
	}
	for i := range results {
		sort.SliceStable(results[i].Data.Result, func(a, b int) bool {
			ai, aok := ordinal[metricIdentity(results[i].Data.Result[a].Metric)]
			bi, bok := ordinal[metricIdentity(results[i].Data.Result[b].Metric)]
			if !aok {
				ai = len(ordinal)
			}
			if !bok {
				bi = len(ordinal)
			}
			return ai < bi
		})
	}

	total := len(order)
	start := (q.page - 1) * q.limit
	end := start + q.limit
	if start > total {
		start = total
	}
	if end > total {
		end = total
	}
	allowed := make(map[string]struct{}, end-start)
	for _, key := range order[start:end] {
		allowed[key] = struct{}{}
	}
	for i := range results {
		values := results[i].Data.Result[:0]
		for _, value := range results[i].Data.Result {
			if _, ok := allowed[metricIdentity(value.Metric)]; ok {
				values = append(values, value)
			}
		}
		results[i].Data.Result = values
	}
	return total
}

func canonicalResultMetricName(results []MetricResult, metric string) string {
	if metric == "" {
		return ""
	}
	for _, result := range results {
		if result.MetricName == metric {
			return metric
		}
		if strings.HasPrefix(metric, "region_") && result.MetricName == "fleet_"+strings.TrimPrefix(metric, "region_") {
			return result.MetricName
		}
	}
	return metric
}

func metricPointValue(point *MetricPoint) float64 {
	if point == nil {
		return 0
	}
	raw, _ := (*point)[1].(string)
	value, _ := strconv.ParseFloat(raw, 64)
	return value
}

func metricIdentity(labels map[string]string) string {
	keys := make([]string, 0, len(labels))
	for key := range labels {
		if key == "__name__" || key == "phase" || key == "node_role" {
			continue
		}
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+"="+labels[key])
	}
	return strings.Join(parts, ",")
}

func pageCount(total, limit int) int {
	if total == 0 || limit <= 0 {
		return 0
	}
	pages := total / limit
	if total%limit != 0 {
		pages++
	}
	return pages
}

func parseMetadataWindow(r *http.Request) (time.Time, time.Time, error) {
	q := r.URL.Query()
	if q.Get("start") == "" && q.Get("end") == "" {
		end := time.Now()
		return end.Add(-1 * time.Hour), end, nil
	}
	if q.Get("start") == "" || q.Get("end") == "" {
		return time.Time{}, time.Time{}, fmt.Errorf("both start and end are required")
	}
	start, err := parseUnixTime(q.Get("start"))
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	end, err := parseUnixTime(q.Get("end"))
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	if !start.Before(end) {
		return time.Time{}, time.Time{}, fmt.Errorf("start must be before end")
	}
	return start, end, nil
}

func metricMatchesFromRequest(r *http.Request) []string {
	metric := r.URL.Query().Get("metric")
	if metric == "" {
		return nil
	}
	return []string{metric + matchers(selectorFromMetricsRequest(r))}
}
