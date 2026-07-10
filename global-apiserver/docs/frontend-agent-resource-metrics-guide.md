# Frontend Agent Resource Metrics Guide

This guide is for agents that implement Global Monitoring frontend pages.
Use it together with `openapi.json`:

- `openapi.json` defines exact HTTP paths, parameters, schemas, and examples.
- This guide explains which API to choose, how to combine parameters, and how
  to compose API results into page data.

## 1. API Selection Rules

Use resource metrics APIs as the default integration path for new monitoring
pages:

- `GET /platform_metrics` for aggregate platform cards and all-selected-scope
  trend charts.
- `GET /region_metrics` for Fleet-level summary cards and lists. The endpoint
  name is retained for compatibility.
- `GET /cluster_metrics` for cluster resource cards, cluster tables, and
  cluster rankings.
- `GET /node_metrics` for node tables and node-level resource cards.
- `GET /workspace_metrics` for workspace overview cards, workspace tables, and
  workspace rankings.
- `GET /namespace_metrics` for project/namespace tables, cards, and namespace
  rankings.
- `GET /component_metrics` for etcd, kube-apiserver, and scheduler panels.
- `GET /workload_metrics` for phase-1 workload identity and status lists.
- `GET /alert_metrics` for current global alert counts, severity buckets, and
  optional current alert sample lists.

Use metadata APIs for filter options and identity discovery:

- `GET /targets/labelvalues` when only one dimension is needed, such as all
  clusters or all workspaces.
- `GET /targets/labelsets` when the UI must preserve real identity
  combinations, especially `fleet + cluster + workspace + namespace`.
- `GET /targets/metadata` only for diagnostics or checking whether expected
  `global_*` metrics exist.

Compatibility/BFF APIs such as `/overview`, `/platform-overview`, `/clusters`,
`/nodes`, `/workspaces`, `/namespaces`, `/rankings`, and `/workspace-overview`
remain available for existing pages. Do not choose them for new page work
unless the page explicitly needs that shaped legacy payload.

## 2. Base Path And Request Model

Canonical API prefix:

```text
/kapis/global-monitoring.kubesphere.io/v1alpha1
```

The server also accepts stripped paths such as `/cluster_metrics` when an
upstream KubeSphere API Server removes the prefix before forwarding.

All business APIs are query-only `GET` routes. Do not send PromQL from the
frontend. The API queries Global Prometheus summary metrics and returns shaped
resource-level results.

## 3. Common Parameters

Selectors are comma-separated query parameters:

| Parameter | Meaning | Notes |
| --- | --- | --- |
| `fleets` | Fleet/Region selector | Canonical selector. Prefer this over `regions`. |
| `regions` | Hidden compatibility alias for `fleets` | Use only for backward compatibility. |
| `clusters` | Cluster selector | Matches the `cluster` label. |
| `nodes` | Node selector | Matches the `node` label. |
| `workspaces` | Workspace selector | Matches the `workspace` label. |
| `namespaces` | Namespace selector | Namespace names are not globally unique. |
| `storage_types` | PVC storage type selector | Matches `storage_type` on PVC metrics only. |
| `storage_type` | Compatibility alias for `storage_types` | Use `storage_types` in new UI. |
| `workloads` | Workload selector | Used by workload metrics only. |

Rules:

- Omit a selector to query all values for that dimension.
- Pass multiple values as `a,b,c`.
- The server trims, de-duplicates, and sorts selector values.
- `regions` is merged with `fleets` before trimming, de-duplication, and
  sorting. Prefer sending only `fleets` in new UI.
- Resource metrics APIs and metadata APIs use the same selector parsing.
- `storage_types` only affects PVC metrics; CPU, memory, pod, workload, quota,
  and topology metrics ignore it so one mixed request can drive the resource
  usage panel.
- Namespace identity is `fleet + cluster + workspace + namespace`; never treat
  namespace name alone as a globally unique key.

Metric and component parameters:

| Parameter | Meaning |
| --- | --- |
| `metrics_filter` | Selects named server-side metric templates. It is not PromQL. |
| `component` | Required for `/component_metrics`; one of `etcd`, `apiserver`, `scheduler`. |
| `workload_kind` | Narrows `/workload_metrics` default metric selection. It is not injected as a label matcher. |

Alert parameters for `/alert_metrics`:

| Parameter | Meaning |
| --- | --- |
| `severities` | Alert severity label selector. Values are preserved from source alerts. |
| `alertstates` | Prometheus alert state selector, usually `pending` or `firing`. |
| `alertnames` | Source `alertname` label selector. |
| `rule_groups` | Source `rule_group` label selector. |
| `rule_ids` | Source `rule_id` label selector. |
| `rule_levels` | Source `rule_level` label selector. |
| `rule_types` | Source `rule_type` label selector. |
| `alerttypes` | Source `alerttype` label selector. |

Time parameters:

| Parameter | Meaning |
| --- | --- |
| `time` | Unix seconds for an instant query at a specific time. |
| `start` | Unix seconds for range query start. |
| `end` | Unix seconds for range query end. |
| `step` | Range query step, Go duration format such as `30s`, `1m`, `5m`. |

Time rules:

- If no `time`, `start`, or `end` is provided, the server queries the current
  instant.
- `time` is mutually exclusive with `start/end`.
- `start` and `end` must be supplied together.
- `start` must be before `end`.
- Default range `step` is `10m`.

Sorting and pagination parameters:

| Parameter | Meaning |
| --- | --- |
| `sort_metric` | Metric name used to sort instant vector results. |
| `sort_type` | `asc` or `desc`; any value other than `asc` becomes `desc`. |
| `page` | Page number; default `1`. |
| `limit` | Page size; default `5`. |

Sorting rules:

- Sorting and pagination apply only to instant vector results.
- Range queries return matrix data and are not sorted or paged.
- `sort_metric` should be included in `metrics_filter`.
- When multiple metrics are requested, the API sorts by `sort_metric` and
  applies the same resource identity window to the other returned metrics.

## 4. Response Composition Model

Resource metrics APIs return named metric results:

```json
{
  "status": "healthy",
  "updatedAt": 1782098089,
  "results": [
    {
      "metric_name": "cluster_cpu_usage_cores",
      "data": {
        "resultType": "vector",
        "result": [
          {
            "metric": {
              "fleet": "f1",
              "cluster": "host"
            },
            "value": [1782098089, "12.5"]
          }
        ]
      }
    }
  ],
  "total_item": 1
}
```

Frontend composition rules:

- Treat `results[].metric_name` as the field name.
- `/region_metrics` may accept deprecated `region_*` metric filters, but
  `results[].metric_name` is still the canonical `fleet_*` name.
- For instant values, read `data.result[].value`.
- For time series, read `data.result[].values`.
- The numeric value is returned as a string. Convert it to number before math
  or chart rendering.
- Timestamps are Unix seconds.
- Use the labels in `metric` as the resource identity key.
- Join multiple metric results by the endpoint identity:
  - Region: `fleet`
  - Cluster: `fleet + cluster`
  - Node: `fleet + cluster + node`
  - Workspace: `fleet + workspace`
  - Workspace ResourceQuota: `fleet + workspace + resource`
  - Namespace: `fleet + cluster + workspace + namespace`
  - Component: usually `fleet + cluster`
  - Alert counts: use the grouping labels returned by the selected alert
    metric, such as `fleet + severity + alertstate` or
    `fleet + cluster + severity + alertstate`
  - Raw alerts: preserve the full returned label set and do not merge by
    `alertname` alone
- Some metrics add extra grouping labels such as `phase` or `node_role`.
  Preserve those labels for distributions or display, but do not use them to
  merge unrelated resources.
- ResourceQuota metrics add `resource`, for example `requests.cpu`,
  `limits.memory`, or `requests.storage`. Include `resource` when joining
  hard, used, and usage-percent quota values.
- `status` is the API/business status, not a replacement for HTTP status.
- A metric can contain `error` inside `results[]`; handle partial failures by
  showing the available metrics and surfacing the failed metric state.

## 5. Unit And Display Conventions

| Suffix | Meaning | Frontend display |
| --- | --- | --- |
| `_cores` | CPU cores | Number with reasonable precision. |
| `_bytes` | Bytes | Format as KiB/MiB/GiB/TiB. |
| `_percent` | Ratio value from `0` to `1`, compatible with the existing monitoring API. Values can exceed `1` when usage is over the denominator. | Multiply by `100`, append `%`, and clamp display only if needed. |
| `_total` | Count | Integer-style count. |
| `_seconds` | Duration seconds | Duration formatting. |
| `_timestamp_seconds` | Unix seconds timestamp | Time or relative freshness. |
| `_up`, `_ready` | Boolean-like gauge | `1` means healthy/ready, `0` means unhealthy/not ready. |

## 6. Metric Catalog For Page Work

Use `metrics_filter` to request only the metrics a page needs. `metrics_filter`
matches named server-side metric templates. It accepts exact names joined with
`|`, or a regex such as `cluster_.*`.

Unknown or removed metric filters return `400`. Removed workspace/namespace
storage filters such as `workspace_storage_used_bytes` and
`namespace_storage_used_bytes` are not compatibility aliases; use PVC metrics
instead.

### Platform Metrics

Endpoint: `/platform_metrics`

Common metrics:

- `platform_cpu_usage_cores`
- `platform_cpu_capacity_cores`
- `platform_cpu_usage_percent`
- `platform_memory_usage_bytes`
- `platform_memory_capacity_bytes`
- `platform_memory_usage_percent`
- `platform_storage_usage_bytes`
- `platform_storage_capacity_bytes`
- `platform_storage_usage_percent`
- `platform_node_total`
- `platform_node_ready_total`
- `platform_cluster_total`
- `platform_pod_total`
- `platform_running_pod_total`
- `platform_workload_total`
- `platform_workspace_total`
- `platform_namespace_total`
- `platform_workspace_namespace_total`
- `platform_workspace_cpu_used_cores`
- `platform_workspace_cpu_usage` (alias of `platform_workspace_cpu_used_cores`)
- `platform_workspace_cpu_requests_cores`
- `platform_workspace_cpu_limits_cores`
- `platform_workspace_cpu_limit` (alias of `platform_workspace_cpu_limits_cores`)
- `platform_workspace_cpu_requests_usage_percent`
- `platform_workspace_cpu_limits_usage_percent`
- `platform_workspace_memory_used_bytes`
- `platform_workspace_memory_usage` (alias of `platform_workspace_memory_used_bytes`)
- `platform_workspace_memory_requests_bytes`
- `platform_workspace_memory_limits_bytes`
- `platform_workspace_memory_limit` (alias of `platform_workspace_memory_limits_bytes`)
- `platform_workspace_memory_requests_usage_percent`
- `platform_workspace_memory_limits_usage_percent`
- `platform_workspace_pvc_used_bytes`
- `platform_workspace_pvc_usage` (alias of `platform_workspace_pvc_used_bytes`)
- `platform_workspace_pvc_requested_bytes`
- `platform_workspace_pvc_limit` (alias of `platform_workspace_pvc_requested_bytes`)
- `platform_workspace_pvc_used_bytes_by_storage_type`
- `platform_workspace_pvc_requested_bytes_by_storage_type`
- `platform_workspace_fleet_total`
- `platform_workspace_cluster_total`
- `platform_workspace_route_total`
- `platform_workspace_pvc_total`
- `platform_workspace_pvc_total_by_storage_type`
- `platform_workspace_pod_total`
- `platform_workspace_pod_running`
- `platform_workspace_pod_succeeded`
- `platform_workspace_pod_failed`
- `platform_workspace_pod_pending`
- `platform_workspace_pod_unknown`
- `platform_workspace_pod_oomkilled`
- `platform_workspace_pod_restart`
- `platform_workspace_pod_guaranteed`
- `platform_workspace_pod_burstable`
- `platform_workspace_pod_besteffort`
- `platform_workspace_deployment_total`
- `platform_workspace_statefulset_total`
- `platform_workspace_daemonset_total`
- `platform_workspace_job_total`
- `platform_workspace_service_total`
- `platform_workspace_resourcequota_hard`
- `platform_workspace_resourcequota_used`
- `platform_workspace_resourcequota_usage_percent`
- `platform_namespace_cpu_used_cores`
- `platform_namespace_cpu_requests_cores`
- `platform_namespace_cpu_limits_cores`
- `platform_namespace_cpu_requests_usage_percent`
- `platform_namespace_cpu_limits_usage_percent`
- `platform_namespace_memory_used_bytes`
- `platform_namespace_memory_requests_bytes`
- `platform_namespace_memory_limits_bytes`
- `platform_namespace_memory_requests_usage_percent`
- `platform_namespace_memory_limits_usage_percent`
- `platform_namespace_resourcequota_hard`
- `platform_namespace_resourcequota_used`
- `platform_namespace_resourcequota_usage_percent`
- `platform_namespace_pod_oomkilled`
- `platform_namespace_pod_waiting`
- `platform_namespace_pod_restart_count`
- `platform_namespace_pod_restart_increase_1h`

Use `platform_cpu_usage_percent` for the all-selected-scope CPU usage trend.
The server calculates it as aggregated CPU usage divided by aggregated CPU
capacity; do not average Region or cluster percentages in the frontend.

`/platform_metrics` treats all selector parameters as filters only. It first
filters source series by selectors such as `fleets`, `clusters`, `workspaces`,
`namespaces`, and `storage_types`, then returns the selected scope as one
platform aggregate. `platform_workspace_*` metrics therefore do not group by
`fleet`, `workspace`, or `storage_type`; use `/workspace_metrics`,
`/cluster_metrics`, or `/namespace_metrics` when a page needs dimensional
breakdowns. ResourceQuota platform metrics are the exception:
`platform_workspace_resourcequota_*` and `platform_namespace_resourcequota_*`
return one series per `resource`, because quota hard/used values are not
meaningful without that label.
`platform_workspace_pvc_limit` follows the current compatibility contract and
maps to PVC capacity/pre-reserved bytes, even though the backing metric keeps
the historical `requested` name. It is not a ResourceQuota hard value. Object storage and independent
file-storage metrics are not exposed until Region source metrics provide a
workspace-attributable signal. Do not treat PVC metrics as object storage or
product-level file storage.

**Auto-routing for count metrics:**
`platform_pod_total`, `platform_running_pod_total`, and `platform_workload_total`
automatically switch to workspace-attributed source data when a `workspaces`
selector is provided. For example, `platform_pod_total + workspaces=ws-a` queries
`global_workspace_pod_total` — no need to use `platform_workspace_pod_total`.
Without a workspace selector, these metrics still return cluster-level totals
(including system pods/workloads). When routed, the `namespaces` selector is
stripped from the PromQL because `global_workspace_*` series do not carry a
`namespace` label. A namespace-only filter (without `workspaces`) will still
reject these metrics with a `RejectBusinessScope` error.

Physical capacity metrics such as `platform_cpu_usage_percent` support all
data, Fleet, and cluster selectors. Workspace and namespace selectors should
use the workspace or namespace request/limit percentage metrics instead.
If a request mixes unsupported physical capacity metrics with supported
business-scope metrics, the response can include `results[].error` for the
unsupported metrics while still returning data for the supported metrics.

### Fleet Metrics

Endpoint: `/region_metrics`

Common metrics:

- `fleet_cpu_usage_cores`
- `fleet_cpu_capacity_cores`
- `fleet_cpu_usage_percent`
- `fleet_memory_usage_bytes`
- `fleet_memory_capacity_bytes`
- `fleet_memory_usage_percent`
- `fleet_storage_usage_bytes`
- `fleet_storage_capacity_bytes`
- `fleet_storage_usage_percent`
- `fleet_disk_used_bytes`
- `fleet_disk_capacity_bytes`
- `fleet_disk_usage_percent`
- `fleet_node_total`
- `fleet_node_ready_total`
- `fleet_cluster_total`
- `fleet_namespace_total`
- `fleet_workspace_total`
- `fleet_relay_up`
- `fleet_freshness_timestamp_seconds`

Deprecated `region_*` metric filters are still accepted, but responses return
canonical `fleet_*` metric names. Fleet disk metrics use the same node
filesystem semantics as cluster disk metrics. Fleet storage metrics are the
storage summary metrics delivered by the Region side; Fleet disk metrics are
node filesystem based.

### Cluster Metrics

Endpoint: `/cluster_metrics`

Common metrics:

- `cluster_cpu_usage_cores`
- `cluster_cpu_requests_cores`
- `cluster_cpu_limits_cores`
- `cluster_cpu_capacity_cores`
- `cluster_cpu_usage_percent`
- `cluster_cpu_requests_percent`
- `cluster_cpu_limits_percent`
- `cluster_memory_usage_bytes`
- `cluster_memory_requests_bytes`
- `cluster_memory_limits_bytes`
- `cluster_memory_capacity_bytes`
- `cluster_memory_usage_percent`
- `cluster_memory_requests_percent`
- `cluster_memory_limits_percent`
- `cluster_disk_used_bytes`
- `cluster_disk_capacity_bytes`
- `cluster_disk_usage_percent`
- `cluster_node_total`
- `cluster_node_ready_total`
- `cluster_ready`
- `cluster_pod_total`
- `cluster_pod_capacity`
- `cluster_pod_usage_percent`
- `cluster_running_pod_total`
- `cluster_workload_total`
- `cluster_pod_phase`

### Node Metrics

Endpoint: `/node_metrics`

Common metrics:

- `node_cpu_usage_cores`
- `node_cpu_allocatable_cores`
- `node_memory_usage_bytes`
- `node_memory_allocatable_bytes`
- `node_pod_total`
- `node_pod_capacity`
- `node_ready`

### Workspace Metrics

Endpoint: `/workspace_metrics`

Common metrics:

- `workspace_cpu_used_cores`
- `workspace_cpu_requests_cores`
- `workspace_cpu_limits_cores`
- `workspace_cpu_requests_usage_percent`
- `workspace_cpu_limits_usage_percent`
- `workspace_memory_used_bytes`
- `workspace_memory_requests_bytes`
- `workspace_memory_limits_bytes`
- `workspace_memory_requests_usage_percent`
- `workspace_memory_limits_usage_percent`
- `workspace_pvc_requested_bytes`
- `workspace_pvc_used_bytes`
- `workspace_pvc_total`
- `workspace_pvc_requested_bytes_by_storage_type`
- `workspace_pvc_used_bytes_by_storage_type`
- `workspace_pvc_total_by_storage_type`
- `workspace_pvc_requested_usage_percent`
- `workspace_resourcequota_hard`
- `workspace_resourcequota_used`
- `workspace_resourcequota_usage_percent`
- `workspace_cluster_total`
- `workspace_cluster_namespace_total`
- `workspace_pod_total`
- `workspace_running_pod_total`
- `workspace_workload_total`
- `workspace_namespace_total`
- `workspace_cluster_cpu_used_cores`
- `workspace_cluster_memory_used_bytes`
- `workspace_cluster_pvc_requested_bytes`
- `workspace_cluster_pvc_used_bytes`
- `workspace_cluster_pvc_total`
- `workspace_cluster_pvc_requested_bytes_by_storage_type`
- `workspace_cluster_pvc_used_bytes_by_storage_type`
- `workspace_cluster_pvc_total_by_storage_type`
- `workspace_cluster_pod_total`
- `workspace_cluster_workload_total`
- `workspace_deployment_total`
- `workspace_statefulset_total`
- `workspace_daemonset_total`
- `workspace_job_total`
- `workspace_cronjob_total`
- `workspace_service_total`
- `workspace_route_total`
- `workspace_cluster_route_total`
- `workspace_pod_phase`

For storage-style workspace views, use PVC metrics:
`workspace_pvc_requested_bytes`, `workspace_pvc_used_bytes`, and
`workspace_pvc_requested_usage_percent`. The `requested` name is retained for
API compatibility; its value is PVC capacity/pre-reserved bytes. Do not request removed
`workspace_storage_*` filters.

Use `workspace_cluster_total` for the number of clusters containing a
workspace. Use `workspace_cluster_namespace_total` when the UI needs the actual
`fleet + cluster + workspace` rows; the `cluster` label in each result tells
which clusters contain that workspace.

Cluster-split workspace metrics are grouped by `fleet + cluster + workspace`.
They are intended for workspace drill-down cards that need to show each
cluster's contribution without calling `/workspace-overview`.

`workspace_route_total` and `workspace_cluster_route_total` are backed by the
Global `global_ingress_info` contract joined with namespace workspace
ownership. Global Relay generates `global_ingress_info` from Region Ingress
source metrics, such as `kube_ingress_created`, so frontend code must keep
using the Global API metric names and must not depend on Region source metric
names. The Ingress series itself does not carry a `workspace` label, so route
totals are attributed through `global_namespace_info`.

### Namespace Metrics

Endpoint: `/namespace_metrics`

Common metrics:

- `namespace_info`
- `namespace_cpu_used_cores`
- `namespace_cpu_requests_cores`
- `namespace_cpu_limits_cores`
- `namespace_cpu_requests_usage_percent`
- `namespace_cpu_limits_usage_percent`
- `namespace_memory_used_bytes`
- `namespace_memory_requests_bytes`
- `namespace_memory_limits_bytes`
- `namespace_memory_requests_usage_percent`
- `namespace_memory_limits_usage_percent`
- `namespace_pvc_requested_bytes`
- `namespace_pvc_used_bytes`
- `namespace_pvc_requested_bytes_by_storage_type`
- `namespace_pvc_used_bytes_by_storage_type`
- `namespace_pvc_requested_usage_percent`
- `namespace_resourcequota_hard`
- `namespace_resourcequota_used`
- `namespace_resourcequota_usage_percent`
- `namespace_pod_total`
- `namespace_running_pod_total`
- `namespace_workload_total`
- `namespace_pod_phase`
- `namespace_pod_oomkilled_total`
- `namespace_pod_waiting_total`
- `namespace_pod_restart_count`
- `namespace_pod_restart_increase_1h`

For storage-style namespace/project views, use PVC metrics:
`namespace_pvc_requested_bytes`, `namespace_pvc_used_bytes`, and
`namespace_pvc_requested_usage_percent`. The `requested` name is retained for
API compatibility; its value is PVC capacity/pre-reserved bytes. Do not request removed
`namespace_storage_*` filters.

Namespace traffic metrics are not part of phase 1.

Namespace ResourceQuota metrics are available when the Region query layer
provides `kube_resourcequota{type="hard|used"}` and namespace workspace
ownership labels. Use `namespace_resourcequota_*` for per-namespace rows and
`platform_namespace_resourcequota_*` for selected-scope overview cards. Pod
operation counters can be summarized with `namespace_pod_oomkilled_total`,
`namespace_pod_waiting_total`, `namespace_pod_restart_count`, and
`namespace_pod_restart_increase_1h`; the waiting metric keeps the `reason`
label from kube-state-metrics.

### Workload Metrics

Endpoint: `/workload_metrics`

Common metrics:

- `pod_info`
- `pod_phase`
- `pod_qos_class`
- `pod_restart_count`
- `deployment_info`
- `statefulset_info`
- `daemonset_info`
- `job_info`
- `cronjob_info`
- `service_info`
- `ingress_info`

For `workload_kind=pod`, the default metric selection is:

```text
pod_info|pod_phase|pod_qos_class|pod_restart_count
```

For `workload_kind=deployment`, `statefulset`, `daemonset`, `job`, `cronjob`,
`service`, or `ingress`, the default metric selection is `<kind>_info`.

`workload_kind` only chooses the default metric templates when
`metrics_filter` is omitted. It is not added as a Prometheus label matcher.

Workload metrics are for identity and status list views only. Do not build full
pod/container resource time-series pages from them.

### Component Metrics

Endpoint: `/component_metrics`

`component=etcd` metrics:

- `etcd_up`
- `etcd_has_leader`
- `etcd_backend_commit_duration_seconds_p99`
- `etcd_request_failures_rate`

`component=apiserver` metrics:

- `apiserver_request_qps`
- `apiserver_request_duration_seconds_p99`
- `apiserver_request_errors_rate`

`component=scheduler` metrics:

- `scheduler_schedule_attempts_rate`
- `scheduler_e2e_scheduling_duration_seconds_p99`
- `scheduler_schedule_failures_rate`

### Alert Metrics

Endpoint: `/alert_metrics`

Use this endpoint for current alert summaries. It is not an Alertmanager or
alert-center API.

Common metrics:

- `alert_total`
- `cluster_alert_total`
- `namespace_alert_total`
- `rule_alert_total`
- `alertname_total`
- `alerts`

Default metric selection:

```text
alert_total|cluster_alert_total|namespace_alert_total|rule_alert_total|alertname_total
```

For global alert total and severity cards:

```text
/alert_metrics?metrics_filter=alert_total
```

For only current firing alerts:

```text
/alert_metrics?alertstates=firing&metrics_filter=alert_total
```

`alert_total` is grouped by `fleet + severity + alertstate`. Sum all returned
values for the global count, and group by `severity` for different levels.
When the target Fleet is known, missing `critical`, `error`, `warning`, and
`info` buckets are filled with zero values so severity cards remain stable.

`alerts` returns raw current `global_alerts` samples and is returned only when
selected with `metrics_filter=alerts`.

## 7. Page Composition Recipes

### Region Overview

Use `/region_metrics` for high-level Fleet cards:

```text
/region_metrics?metrics_filter=fleet_cpu_usage_cores|fleet_cpu_usage_percent|fleet_memory_usage_bytes|fleet_memory_usage_percent|fleet_cluster_total|fleet_namespace_total|fleet_workspace_total
```

For per-Region health/freshness:

```text
/region_metrics?metrics_filter=fleet_relay_up|fleet_freshness_timestamp_seconds
```

Compose one row/card per `fleet`.

### Platform Overview

Use core APIs instead of page-specific BFF APIs when building new UI:

```text
/platform_metrics?metrics_filter=platform_cpu_usage_cores|platform_cpu_capacity_cores|platform_cpu_usage_percent|platform_memory_usage_bytes|platform_memory_capacity_bytes|platform_memory_usage_percent|platform_cluster_total|platform_namespace_total|platform_workspace_total
/cluster_metrics?metrics_filter=cluster_cpu_usage_cores|cluster_memory_usage_bytes&sort_metric=cluster_cpu_usage_cores&limit=5
/platform_metrics?metrics_filter=platform_cpu_usage_percent&start=<start>&end=<end>&step=5m
```

Use the first call for summary cards, the second for Top lists, and the third
for aggregate trend charts. For `platform_cpu_usage_percent`, the server
calculates `sum(cpu usage) / sum(cpu capacity)`.

### Cluster List Or Cluster Resource Page

For table rows:

```text
/cluster_metrics?metrics_filter=cluster_cpu_usage_percent|cluster_memory_usage_percent|cluster_disk_usage_percent|cluster_node_total|cluster_node_ready_total|cluster_pod_total|cluster_pod_capacity
```

For top CPU clusters:

```text
/cluster_metrics?metrics_filter=cluster_cpu_usage_percent|cluster_memory_usage_percent&sort_metric=cluster_cpu_usage_percent&sort_type=desc&page=1&limit=10
```

Compose one row per `fleet + cluster`.

### Node List

For node table rows in a selected cluster:

```text
/node_metrics?clusters=<cluster>&metrics_filter=node_cpu_usage_cores|node_cpu_allocatable_cores|node_memory_usage_bytes|node_memory_allocatable_bytes|node_pod_total|node_pod_capacity|node_ready
```

Compose one row per `fleet + cluster + node`. Preserve `node_role` for display
or filtering if returned.

### Workspace Overview

For workspace-level cards:

```text
/workspace_metrics?workspaces=<workspace>&metrics_filter=workspace_cpu_used_cores|workspace_memory_used_bytes|workspace_pvc_used_bytes|workspace_pod_total|workspace_namespace_total|workspace_workload_total
```

For namespace breakdown under the workspace:

```text
/namespace_metrics?workspaces=<workspace>&metrics_filter=namespace_cpu_used_cores|namespace_memory_used_bytes|namespace_pod_total|namespace_workload_total&sort_metric=namespace_cpu_used_cores&page=1&limit=10
```

Compose workspace cards by `fleet + workspace`. Compose namespace rows by
`fleet + cluster + workspace + namespace`.

Workspace ResourceQuota data is available from `/workspace_metrics` with
`workspace_resourcequota_hard`, `workspace_resourcequota_used`, and
`workspace_resourcequota_usage_percent`, or from the `quota` object on
`/workspaces` and `/workspace-overview`. The quota object is keyed by resource,
for example `requests.cpu`, `limits.memory`, or `requests.storage`. Do not infer
quota from request/limit metrics.

### Namespace / Project Table

Use:

```text
/namespace_metrics?fleets=<fleet>&workspaces=<workspace>&metrics_filter=namespace_cpu_used_cores|namespace_cpu_requests_cores|namespace_cpu_requests_usage_percent|namespace_memory_used_bytes|namespace_memory_requests_bytes|namespace_memory_requests_usage_percent|namespace_pvc_used_bytes|namespace_pvc_requested_bytes|namespace_resourcequota_hard|namespace_resourcequota_used|namespace_resourcequota_usage_percent|namespace_pod_total|namespace_pod_oomkilled_total|namespace_pod_waiting_total|namespace_pod_restart_count|namespace_pod_restart_increase_1h&sort_metric=namespace_cpu_used_cores&page=1&limit=10
```

Compose one row per `fleet + cluster + workspace + namespace`.
Quota rows include the `resource` label, and waiting rows include the `reason`
label, so render those as per-resource or per-reason breakdowns instead of
blindly merging them into a single scalar cell.

### CPU And Memory Rankings

Cluster CPU usage percent:

```text
/cluster_metrics?metrics_filter=cluster_cpu_usage_percent&sort_metric=cluster_cpu_usage_percent&sort_type=desc&limit=10
```

Workspace memory absolute usage:

```text
/workspace_metrics?metrics_filter=workspace_memory_used_bytes&sort_metric=workspace_memory_used_bytes&sort_type=desc&limit=10
```

Namespace CPU requests usage percent:

```text
/namespace_metrics?metrics_filter=namespace_cpu_requests_usage_percent&sort_metric=namespace_cpu_requests_usage_percent&sort_type=desc&limit=10
```

For cluster usage percentages, the denominator is cluster capacity. For
workspace and namespace request/limit usage percentages, the denominator is
requests or limits. Workspace quota usage percentages use ResourceQuota hard
values as the denominator.

### Control Plane Page

Call the component endpoint once per component:

```text
/component_metrics?component=etcd&metrics_filter=etcd_.*
/component_metrics?component=apiserver&metrics_filter=apiserver_.*
/component_metrics?component=scheduler&metrics_filter=scheduler_.*
```

Use `fleets` and `clusters` selectors when the page is scoped to one Region or
cluster.

### Workload And Pod Status Lists

Pod list/status data:

```text
/workload_metrics?workload_kind=pod&workspaces=<workspace>&namespaces=<namespace>
```

Deployment list:

```text
/workload_metrics?workload_kind=deployment&workspaces=<workspace>
```

For combined workload list pages, request the needed identity metrics:

```text
/workload_metrics?metrics_filter=deployment_info|statefulset_info|daemonset_info|job_info|cronjob_info
```

Preserve source labels. Do not merge objects that have the same name but
different `fleet`, `cluster`, `workspace`, or `namespace`.

### Trend Charts

Use `start`, `end`, and `step` on the same resource endpoint used for the
instant value.

Example cluster CPU trend:

```text
/cluster_metrics?clusters=<cluster>&metrics_filter=cluster_cpu_usage_percent&start=<unix_start>&end=<unix_end>&step=1m
```

The response `resultType` is `matrix`. Render each item in `data.result` as one
series, using `metric` labels for the legend.

## 8. Filter Option Recipes

List fleets:

```text
/targets/labelvalues?label=fleet&metric=global_cluster_cpu_usage_cores
```

List clusters:

```text
/targets/labelvalues?label=cluster&metric=global_cluster_cpu_usage_cores
```

List nodes in a cluster:

```text
/targets/labelvalues?label=node&metric=global_node_cpu_usage_cores&clusters=<cluster>
```

List workspaces:

```text
/targets/labelvalues?label=workspace&metric=global_workspace_cpu_used_cores
```

List valid namespace identities:

```text
/targets/labelsets?metric=global_namespace_cpu_used_cores
```

List valid namespace identities in one workspace:

```text
/targets/labelsets?metric=global_namespace_cpu_used_cores&workspaces=<workspace>
```

Use `labelsets` for namespace pickers when the selected value must include
`fleet`, `cluster`, and `workspace`. Do not construct namespace identities by
combining separate `labelvalues` results.

Metadata APIs query existing series in Global Prometheus. Empty results can
mean either no matching resource or delayed/missing metric delivery.
They also honor the same `fleets`/hidden `regions` alias merging used by
resource metrics APIs.

For alert filters:

```text
/targets/labelvalues?label=severity&metric=global_alerts
/targets/labelvalues?label=alertname&metric=global_alerts
```

## 9. Implementation Checklist For Frontend Agents

Before coding a page:

1. Identify the page resource level: Region, cluster, node, workspace,
   namespace, component, workload, or alert summary.
2. Choose the matching resource metrics endpoint.
3. Choose the minimum `metrics_filter` set needed by the page.
4. Add selectors from the current page scope.
5. Use instant query for cards/tables/rankings.
6. Use range query only for trend charts.
7. Use `sort_metric + page + limit` only for instant table/ranking requests.
8. Join metric results by the correct resource identity labels.
9. Convert numeric strings to numbers before formatting.
10. Preserve source labels in all lists; never merge resources by display name
    alone.

## 10. Phase-1 Boundaries

Do not implement frontend behavior that assumes unavailable data:

- No full raw pod/container resource time series in Global.
- No logs, traces, alert center management, alert rules, silences,
  notifications, or event history. Current alert counts and current alert
  samples are available through `/alert_metrics`.
- Namespace-level quota display is available only when Region source metrics
  expose `kube_resourcequota` and namespace workspace labels. If the source
  metrics are missing, namespace quota API calls return empty vectors.
- No compute/GPU node summary until the definition and detection rule are
  resolved.
- No namespace ingress/egress traffic until a stable source exists.
- No custom ingestion API in Global API Server.

Global API Server currently does not implement API-layer auth/authz. Frontend
access should rely on the upstream gateway or platform access-control layer.
