# Global Query API Design

## 1. Purpose

This document defines the phase-1 Global monitoring query API.

The API is query-only:

- Global does not provide a custom metrics ingest API
- Region-side summary metrics are produced by Global Relay and delivered through Remote Write
- Global API Server queries Global Prometheus and shapes product responses

## 2. Design Rules

- all business routes are exposed under `/kapis/global-monitoring.kubesphere.io/v1alpha1`
- the same routes also accept stripped paths such as `/overview` and `/workspaces` when an upstream KubeSphere API Server removes the `/kapis/global-monitoring.kubesphere.io/v1alpha1` prefix before forwarding
- business routes are query-only; no path-scoped `fleet`, `workspace`, or `namespace` identifiers
- filters are expressed with comma-separated query parameters
- responses stay page-oriented and do not expose PromQL directly
- this phase does not implement API-layer auth/authz logic

## 3. Common Query Parameters

Supported selectors:

- `fleets=f1,f2`
- `workspaces=ws1,ws2`
- `namespaces=ns1,ns2`
- `clusters=c1,c2`
- `nodes=n1,n2`

Other common parameters:

- `limit`
- `time_range`
- `step`

Rules:

- omitting a selector means that dimension is not filtered
- multi-value selectors are comma-separated
- the server normalizes selectors by trimming blanks, de-duplicating, and sorting
- namespace identity remains `fleet + workspace + cluster + namespace`; same namespace names in different clusters or fleets are not auto-merged

## 4. API Surface

### 4.1 Core Resource Metrics APIs

The long-term API contract follows the WhizardTelemetry monitoring API model:
stable resource-level metrics endpoints plus named metric selection. New
monitoring panels should be added by registering metrics in the server-side
template registry, not by adding a page-specific route.

Current page work should treat these resource metrics APIs as the primary
integration path. Compatibility page APIs remain available as fallback/BFF
routes, but they should preserve the same metric semantics as the resource
metrics APIs.

`/platform_metrics` is the aggregate resource metrics endpoint for charts and
cards that need one value or one time series across the selected scope. For
example, all-Region CPU usage ratio is computed as
`sum(global_cluster_cpu_usage_cores) / sum(global_cluster_cpu_capacity_cores)`,
not as an average of per-Region ratios. `*_percent` names are kept for
compatibility with existing monitoring APIs, but their values use the existing
monitoring convention of `0~1` ratios rather than `0~100` percentage points.
`platform_workspace_*` and `platform_namespace_*` metrics keep the platform
aggregate shape: selectors filter the source series, and the response is
aggregated across the selected scope. ResourceQuota platform metrics are the
exception: `platform_workspace_resourcequota_*` and
`platform_namespace_resourcequota_*` return one series per `resource` so quota
hard/used values remain interpretable.

### Workspace-scoped metric auto-routing

Introduced to eliminate the confusing dual-metric-name pattern for workspace-attributable count metrics.
The following `platform_*` metrics auto-route to `global_workspace_*` source series when a `workspaces` selector is provided:

| Platform metric | Without workspace selector | With workspace selector |
|----------------|---------------------------|------------------------|
| `platform_pod_total` | queries `global_cluster_pod_total` (all pods including system) | queries `global_workspace_pod_total` (workspace-attributed pods only) |
| `platform_running_pod_total` | queries `global_cluster_running_pod_total` | queries `global_workspace_running_pod_total` |
| `platform_workload_total` | queries `global_cluster_workload_total` (all workloads including system) | queries `global_workspace_workload_total` (workspace-attributed workloads only) |

**Rules:**
- Auto-routing triggers when the `workspaces` selector is non-empty.
- When routing, the `namespaces` selector is stripped from the generated PromQL because `global_workspace_*` series do not carry a `namespace` label.
- If only `namespaces` is present (without `workspaces`), the metric still returns a `RejectBusinessScope` error.
- These three metrics do not expose a duplicate `platform_workspace_*` name. The same metric name always works: without workspace filtering it returns cluster scope; with workspace filtering it returns workspace scope.

Non-auto-routed physical capacity metrics (`platform_cpu_usage_percent`, `platform_node_total`, etc.) continue to reject workspace and namespace selectors.

### Future direction

The auto-routing pattern can be extended to more metrics if Global Relay emits additional workspace-attributed `global_workspace_*` series. An alternative long-term approach is to emit a unified `global_*` series carrying a `workspace` label from Global Relay directly, eliminating the dual-series pattern at the storage level. See `docs/design/reference.md` for the trade-off analysis.

Core routes:

- `GET /platform_metrics`
- `GET /region_metrics`
- `GET /cluster_metrics`
- `GET /node_metrics`
- `GET /workspace_metrics`
- `GET /namespace_metrics`
- `GET /workload_metrics`
- `GET /component_metrics`
- `GET /alert_metrics`

Metadata routes:

- `GET /targets/metadata`
- `GET /targets/labelvalues`
- `GET /targets/labelsets`

Common resource metrics parameters:

- `fleets`
- `clusters`
- `nodes`
- `workspaces`
- `namespaces`
- `workloads`
- `workload_kind` for narrowing `/workload_metrics` default metric selection; it
  is not injected as a Prometheus label matcher
- `component=etcd|apiserver|scheduler` for `/component_metrics`
- `severities` and `alertstates` for `/alert_metrics`; these map to
  Prometheus `severity` and `alertstate` labels
- `metrics_filter`
- `time`
- `start`
- `end`
- `step`
- `sort_metric`
- `sort_type`
- `page`
- `limit`

Rules:

- `fleets` is the canonical Fleet selector. `regions` is retained as a
  backward-compatible hidden alias. Both selectors are de-duplicated and mapped
  to the existing `fleet` label while the storage label remains unchanged for
  compatibility.
- `metrics_filter` selects named metrics in the endpoint's template set.
- `time` is mutually exclusive with `start/end/step`.
- `sort_metric`, `sort_type`, `page`, and `limit` apply to instant vector
  responses only.
- The API still queries only Global Prometheus and still depends on `global_*`
  summary metrics.

### 4.2 Compatibility Page APIs

Implemented routes:

- `GET /overview`
- `GET /platform-overview`
- `GET /fleets`
- `GET /clusters`
- `GET /nodes`
- `GET /control-plane`
- `GET /rankings`
- `GET /workspace-overview`
- `GET /workspaces`
- `GET /namespaces`
- `GET /pods`
- `GET /deployments`
- `GET /statefulsets`
- `GET /daemonsets`
- `GET /workloads`
- `GET /status`

Health routes remain:

- `GET /healthz`
- `GET /readyz`

The routes above are retained as compatibility/BFF APIs for existing pages.
They must not become the extension mechanism for new monitoring functionality.
New metrics should be added to the resource metrics template registry and then
consumed through the resource metrics APIs. Compatibility handlers may shape
responses for old clients, but should reuse the same Global Prometheus metric
definitions as the resource metrics APIs.

Removed from the current design:

- `/fleets/{fleet}/...`
- `/workspaces/{workspace}/...`
- `/namespaces/{namespace}/...`
- `/clusters/{cluster}/nodes`
- `/nodes/{node}`

## 5. Endpoint Semantics

### 5.0 Resource Metrics APIs

`GET /cluster_metrics`

Returns named cluster metrics grouped by `fleet + cluster`.

Typical use:

- `/cluster_metrics?fleets=f1,f2&metrics_filter=cluster_cpu_usage_cores|cluster_memory_usage_bytes`
- `/cluster_metrics?metrics_filter=cluster_cpu_usage_cores&sort_metric=cluster_cpu_usage_cores&limit=5`
- `/cluster_metrics?metrics_filter=cluster_cpu_usage_percent|cluster_memory_usage_percent&sort_metric=cluster_cpu_usage_percent&limit=5`

Cluster metric templates include absolute usage, requests, limits, capacity,
and usage percentage fields for CPU, memory, disk, and pod capacity where the
required denominator is available in Global Prometheus.

`GET /workspace_metrics`

Returns named workspace metrics grouped by `fleet + workspace`.

Typical use:

- `/workspace_metrics?workspaces=system-workspace&metrics_filter=workspace_.*`

Workspace metric templates include CPU/memory used, requests, limits, PVC
capacity/used, workspace ResourceQuota hard/used values, object totals, pod
phase, and request/limit usage percentages. Request/limit percentage metrics
use workspace requests or limits as the denominator. Quota percentage metrics
use workspace ResourceQuota hard values as the denominator.

`GET /namespace_metrics`

Returns named namespace metrics grouped by `fleet + cluster + workspace + namespace`.

Typical use:

- `/namespace_metrics?fleets=f1&workspaces=ws1&metrics_filter=namespace_cpu_used_cores|namespace_memory_used_bytes`
- `/namespace_metrics?workspaces=ws1&metrics_filter=namespace_cpu_used_cores|namespace_cpu_requests_usage_percent&sort_metric=namespace_cpu_requests_usage_percent&page=1&limit=10`

Namespace metric templates include namespace identity, CPU/memory used,
requests, limits, PVC capacity/used, pod/workload totals, pod phase, and
request/limit usage percentages. Namespace ingress and egress traffic remain
unsupported until a stable Region-side namespace traffic source exists.

`GET /node_metrics`

Returns named node metrics grouped by `fleet + cluster + node`.

Typical use:

- `/node_metrics?clusters=host&metrics_filter=node_.*`

`GET /component_metrics`

Returns built-in control plane component metrics.

Typical use:

- `/component_metrics?component=etcd&metrics_filter=etcd_.*`
- `/component_metrics?component=apiserver&metrics_filter=apiserver_.*`
- `/component_metrics?component=scheduler&metrics_filter=scheduler_.*`

`GET /workload_metrics`

Returns phase-1 workload identity and status metrics. It must not expose full
raw pod or container time series.

Typical use:

- `/workload_metrics?workload_kind=deployment&metrics_filter=deployment_info`
- `/workload_metrics?workload_kind=pod`

For `workload_kind=pod`, the default metric selection includes `pod_info`,
`pod_phase`, `pod_qos_class`, and `pod_restart_count`.

`GET /alert_metrics`

Returns current alert count summaries and, when explicitly requested, raw
current alert samples. This endpoint is for monitoring summary views only. It
does not expose Alertmanager state, alert rules, silences, acknowledgements,
notifications, alert history, or full alert center workflows.

Typical use:

- `/alert_metrics?metrics_filter=alert_total`
- `/alert_metrics?alertstates=firing&metrics_filter=alert_total`
- `/alert_metrics?fleets=f1&severities=critical,warning&alertstates=firing&metrics_filter=cluster_alert_total`
- `/alert_metrics?alertnames=Watchdog&metrics_filter=alerts`

Alert metric templates include:

- `alert_total`, grouped by `fleet + severity + alertstate`
- `cluster_alert_total`, grouped by `fleet + cluster + severity + alertstate`
- `namespace_alert_total`, grouped by `fleet + cluster + namespace + severity + alertstate`
- `rule_alert_total`, grouped by `fleet + rule_group + rule_id + severity + alertstate`
- `alertname_total`, grouped by `fleet + alertname + severity + alertstate`
- `alerts`, raw `global_alerts` samples with all source `ALERTS` labels,
  returned only when selected with `metrics_filter`

`alertstate` preserves Prometheus alert state values such as `pending` and
`firing`. `severity` preserves the source alert label value; the API server does
not translate it. Missing `critical/error/warning/info` buckets are returned as
zero for `alert_total` when the target fleet is known, so frontend severity
cards can stay stable.

### 5.0.1 Target Metadata APIs

The target metadata APIs are discovery helpers for UI filters and diagnostics.
They query Global Prometheus series metadata for existing `global_*` summary
metrics. They do not query Kubernetes resources directly and should not be
treated as an inventory source independent of metrics storage.

Common rules:

- `metric` should be a concrete `global_*` metric name, such as
  `global_cluster_cpu_usage_cores`, `global_node_cpu_usage_cores`, or
  `global_namespace_cpu_used_cores`.
- `fleets`, `regions`, `clusters`, `nodes`, `workspaces`, `namespaces`, and
  `workloads` are converted to Prometheus label matchers. `regions` is a
  backward-compatible alias for `fleets`; both map to the `fleet` label.
- a single selector value becomes an equality matcher, for example
  `clusters=host` becomes `cluster="host"`.
- multiple selector values become a regex matcher, for example
  `clusters=host,c1` becomes `cluster=~"c1|host"`.
- `start` and `end` define the metadata lookup window and must be supplied
  together. If both are omitted, the default window is the last hour.
- returned data depends on series that exist in Global Prometheus during the
  selected time window. Missing or stale remote-write data may produce empty
  results even when Kubernetes resources still exist.

`GET /targets/metadata`

Lists metric names from Global Prometheus. It is mainly useful for diagnostics,
dynamic metric selection, or checking whether expected `global_*` metrics have
arrived.

Typical use:

- `/targets/metadata`
- `/targets/metadata?metric=global_cluster_cpu_usage_cores&fleets=f1`

When `metric` and selectors are supplied, the server queries metric names that
match the rendered expression, for example:

- request:
  `/targets/metadata?metric=global_cluster_cpu_usage_cores&fleets=f1`
- Prometheus lookup:
  `/api/v1/label/__name__/values?match[]=global_cluster_cpu_usage_cores{fleet="f1"}`

`GET /targets/labelvalues`

Lists distinct values for one label among series that match the selected
metric and selectors. It is used when the UI needs values for one filter
dimension, such as available clusters, nodes, workspaces, or namespaces.

Required parameters:

- `label`: the label name to discover, such as `fleet`, `cluster`, `node`,
  `workspace`, `namespace`, or `workload`.

Typical use:

- list clusters:
  `/targets/labelvalues?label=cluster&metric=global_cluster_cpu_usage_cores`
- list nodes in one cluster:
  `/targets/labelvalues?label=node&metric=global_node_cpu_usage_cores&clusters=host`
- list namespaces in one cluster:
  `/targets/labelvalues?label=namespace&metric=global_namespace_cpu_used_cores&clusters=host`
- list namespaces in one workspace:
  `/targets/labelvalues?label=namespace&metric=global_namespace_cpu_used_cores&workspaces=ws-a`

The selected `metric` must contain the requested `label`. For example,
`label=node` should be used with node-level metrics such as
`global_node_cpu_usage_cores`; using `label=node` with a cluster-level metric
such as `global_cluster_cpu_usage_cores` may return an empty list because that
metric does not carry the `node` label.

Internally, a request such as:

- `/targets/labelvalues?label=namespace&metric=global_namespace_cpu_used_cores&clusters=host`

is converted to:

- `/api/v1/label/namespace/values?match[]=global_namespace_cpu_used_cores{cluster="host"}`

Use `/targets/labelvalues` when only a single dimension is needed. It is a good
fit for cascading filter options, for example selecting `cluster` first and
then listing `namespace` values under that cluster.

`GET /targets/labelsets`

Lists complete label sets for series that match a selected metric and
selectors. It is used when the caller needs valid label combinations, not just
values from one label.

Required parameters:

- `metric`: the metric name used as the Prometheus series match expression.

Typical use:

- list namespace identities:
  `/targets/labelsets?metric=global_namespace_cpu_used_cores`
- list namespace identities in one cluster:
  `/targets/labelsets?metric=global_namespace_cpu_used_cores&clusters=host`
- list node identities in one Fleet:
  `/targets/labelsets?metric=global_node_cpu_usage_cores&fleets=f1`

Example response:

```json
{
  "status": "healthy",
  "updatedAt": 1782098089,
  "data": [
    {
      "fleet": "f1",
      "cluster": "host",
      "workspace": "system-workspace",
      "namespace": "kube-system"
    }
  ]
}
```

The server removes the Prometheus `__name__` label from returned label sets.

Use `/targets/labelsets` when a page must preserve real identity combinations,
such as `fleet + cluster + workspace + namespace`. This avoids constructing
invalid combinations from separate label value lists. For example, two clusters
may both have a namespace named `default`; `labelvalues?label=namespace` only
returns `default`, while `labelsets` can show which Fleet and cluster each
namespace belongs to.

### 5.1 Overview

`GET /overview`

Returns one aggregate summary for the current selector set.

Replacement using core APIs:

- `/region_metrics?metrics_filter=region_cpu_usage_cores|region_memory_usage_bytes|region_cluster_total|region_namespace_total|region_workspace_total`
- `/cluster_metrics?metrics_filter=cluster_pod_total|cluster_running_pod_total`

Typical use:

- `/overview?fleets=f1,f2`
- `/overview?fleets=f1&workspaces=ws1`

### 5.1.1 Platform Overview

`GET /platform-overview`

Returns the complete payload for the platform overview page across all data
stored in Global Prometheus. This endpoint does not support business scope
selectors such as `fleets`, `clusters`, `workspaces`, or `namespaces`.

Supported query parameters:

- `time_range` for the CPU usage trend, default `1h`
- `step` for the CPU usage trend, default `5m`
- `limit` for Region and member-cluster Top lists, default `5`

Fields that do not have a stable phase-1 monitoring source, such as global
user count or detailed member-cluster lifecycle buckets, are returned as
`null` instead of inferred values.

Replacement using core APIs:

- `/region_metrics?metrics_filter=region_.*`
- `/cluster_metrics?metrics_filter=cluster_cpu_usage_cores|cluster_memory_usage_bytes&sort_metric=cluster_cpu_usage_cores&limit=5`
- `/cluster_metrics?metrics_filter=cluster_cpu_usage_cores&start=...&end=...&step=5m`

### 5.2 Fleets

`GET /fleets`

Returns discovered fleets, per-fleet cluster, namespace, and workspace counts,
plus freshness or relay status.

`workspaceTotal` is deduplicated from workspace summary metrics currently
visible in Global Prometheus.

Replacement using core APIs:

- `/region_metrics?metrics_filter=region_cluster_total|region_namespace_total|region_workspace_total|region_relay_up|region_freshness_timestamp_seconds`

### 5.3 Clusters

`GET /clusters`

Returns cluster summaries grouped by:

- `fleet + cluster`

Replacement using core APIs:

- `/cluster_metrics?metrics_filter=cluster_.*`

### 5.4 Nodes

`GET /nodes`

Returns node summaries grouped by:

- `fleet + cluster + node`

This is a list endpoint, not a detail endpoint. Single-node views are done through exact query filters.

Replacement using core APIs:

- `/node_metrics?metrics_filter=node_.*`

### 5.6 Control Plane

`GET /control-plane`

Returns etcd, API server, and scheduler summaries for the selected scope.

Replacement using core APIs:

- `/component_metrics?component=etcd&metrics_filter=etcd_.*`
- `/component_metrics?component=apiserver&metrics_filter=apiserver_.*`
- `/component_metrics?component=scheduler&metrics_filter=scheduler_.*`

### 5.7 Rankings

`GET /rankings`

Required parameters:

- `scope=cluster|workspace|namespace`
- `metric=cpu|memory|cpu_usage_percent|memory_usage_percent`

Optional parameters:

- `fleets`
- `limit`

Compatibility ranking keeps `cpu` and `memory` as absolute usage metrics.
Usage-percent ranking is explicit. Cluster usage-percent metrics use capacity
as the denominator. Workspace and namespace usage-percent metrics use requests
as the default denominator; explicit request/limit variants such as
`cpu_requests_usage_percent`, `cpu_limits_usage_percent`,
`memory_requests_usage_percent`, and `memory_limits_usage_percent` are also
supported.

Replacement using core APIs:

- `/cluster_metrics?metrics_filter=cluster_cpu_usage_percent&sort_metric=cluster_cpu_usage_percent&limit=10`
- `/workspace_metrics?metrics_filter=workspace_memory_used_bytes&sort_metric=workspace_memory_used_bytes&limit=10`
- `/namespace_metrics?metrics_filter=namespace_cpu_used_cores&sort_metric=namespace_cpu_used_cores&limit=10`

### 5.8 Workspaces

`GET /workspace-overview`

Returns all data needed by one workspace overview page. The `workspace`
query parameter is required and represents a single workspace. By default the
server aggregates that workspace across all fleets and clusters; `fleets` and
`clusters` remain optional filters for drill-down or troubleshooting.

The response includes topology, resource-count statistics, CPU/memory/PVC
usage, workspace ResourceQuota hard/used values keyed by `resource`, pod phase
distribution, pod QoS distribution, and per-fleet/per-cluster breakdown.

Typical use:

- `/workspace-overview?workspace=system-workspace`

Replacement using core APIs:

- `/workspace_metrics?workspaces=system-workspace&metrics_filter=workspace_.*`
- `/namespace_metrics?workspaces=system-workspace&metrics_filter=namespace_.*`
- `/cluster_metrics?workspaces=system-workspace&metrics_filter=cluster_cpu_usage_cores|cluster_memory_usage_bytes`

`GET /workspaces`

Returns workspace usage summaries grouped by:

- `fleet + workspace`

Workspace summaries include both resource usage and object-count fields needed
for workspace overview cards, including namespace, pod, deployment,
statefulset, daemonset, job, cronjob, service, and route totals. In phase 1,
`routeTotal` is backed by the Global `global_workspace_ingress_total` /
`global_ingress_info` contract. Global Relay generates those metrics from
Region Ingress source metrics, such as `kube_ingress_created`, without
requiring Region monitoring component configuration changes. Workspace
persistent storage uses PVC semantics: `pvcUsedBytes` is backed by PVC used bytes and
`pvcRequestedBytes` keeps its compatibility name but is backed by PVC capacity bytes
from `kubelet_volume_stats_capacity_bytes`. The compatibility
`storageUsedBytes` response field is also populated from PVC used bytes; it is
not a separate metric and does not include `emptyDir`, `hostPath`, container
writable layer, or other ephemeral storage.

Workspace summaries also include a `quota` object keyed by ResourceQuota
`resource`, for example `requests.cpu`, `limits.memory`, and
`requests.storage`. Each entry contains `used`, `hard`, and nullable
`usagePercent`; `usagePercent` is `null` when `hard` is zero.

Typical use:

- `/workspaces?fleets=f1,f2`
- `/workspaces?workspaces=ws1,ws2`

Replacement using core APIs:

- `/workspace_metrics?metrics_filter=workspace_.*`

Platform metrics can also return workspace-grouped rows for pages that use the
platform metrics API as their single integration path:

- `/platform_metrics?metrics_filter=platform_workspace_.*`

These workspace platform metrics cover CPU/memory used and limits, PVC
used/capacity, Fleet/cluster/route/PVC counts, and pod buckets for total,
Running, Succeeded, Failed, Pending, Unknown, OOMKilled, restart count,
Guaranteed, Burstable, and BestEffort. Most metrics are grouped by
`fleet + workspace`; `platform_workspace_fleet_total` is grouped by `workspace`
and counts distinct Fleets containing that workspace. `platform_workspace_pvc_limit`
keeps its compatibility name and maps to PVC capacity/pre-reserved bytes. Object storage and independent file-storage metrics
are intentionally not exposed until the Region source metrics provide a
workspace-attributable signal; PVC metrics must not be used as product-level
file storage.

### 5.9 Namespaces

`GET /namespaces`

Returns namespace usage summaries grouped by:

- `fleet + workspace + cluster + namespace`

Typical use:

- `/namespaces?fleets=f1`
- `/namespaces?fleets=f1&workspaces=ws1`
- `/namespaces?fleets=f1&workspaces=ws1&namespaces=ns1,ns2`
- `/namespaces?workspaces=ws1&sort_metric=namespace_cpu_used_cores&sort_type=desc&page=1&limit=10`

Replacement using core APIs:

- `/namespace_metrics?metrics_filter=namespace_.*`

Namespace summaries include CPU and memory usage, requests, and limits, PVC
capacity/used bytes, namespace ResourceQuota hard/used summaries, and pod
operational aggregates such as OOMKilled, waiting, and restart counts. The
compatibility endpoint supports sorting by the same namespace metric names used
by `/namespace_metrics`, including computed request/limit and quota usage
percentage fields. Namespace ingress and egress traffic are not part of phase 1
because the current Region query layer does not provide a stable namespace-level
traffic source.

Namespace quota fields are supported when the Region query layer exposes
`kube_resourcequota{type="hard|used"}` with `cluster`, `namespace`, `resource`,
and workspace ownership can be joined from `kube_namespace_labels`. If those
source metrics are absent, `/namespace_metrics` and `/platform_metrics` return
empty vectors for the namespace quota templates instead of synthesizing values.

### 5.10 Resource Lists

List endpoints:

- `GET /pods`
- `GET /deployments`
- `GET /statefulsets`
- `GET /daemonsets`
- `GET /workloads`

These endpoints support multi-fleet queries but do not merge different source objects into one. Each returned item preserves its source labels such as `fleet`, `workspace`, `namespace`, and `cluster`.

Replacement using core APIs:

- `/workload_metrics?metrics_filter=pod_info|pod_phase|pod_qos_class|pod_restart_count`
- `/workload_metrics?metrics_filter=deployment_info`
- `/workload_metrics?metrics_filter=statefulset_info`
- `/workload_metrics?metrics_filter=daemonset_info`
- `/workload_metrics?metrics_filter=workload_.*`

## 6. Response Shape Rules

Three handler styles are used:

- aggregate endpoints: `sum(...)`
- grouped summary endpoints: `sum by (...)`
- list endpoints: query identity metrics, de-duplicate, enrich labels, then shape JSON

Required source dimensions in responses:

- `fleet`
- `workspace` where applicable
- `namespace` where applicable
- `cluster`
## 7. PromQL Expectations

The API relies on `global_*` summary metrics already stored in Global Prometheus.

Expected group keys:

- clusters: `fleet,cluster`
- workspaces: `fleet,workspace`
- namespaces: `fleet,workspace,namespace`
- nodes: `fleet,cluster,node`

Workspace overview also expects `global_pod_qos_class` grouped by
`fleet,cluster,workspace,namespace,pod,qos_class` and
`global_workspace_pvc_total` grouped by `fleet,cluster,workspace`.

For resource list APIs, `global_namespace_info` is used as the namespace-to-workspace mapping source when resource identity metrics do not themselves carry `workspace`.

## 8. Completion Criteria

- [ ] query-only routes are registered and old path-scoped routes are removed
- [ ] multi-value selector parsing is implemented for fleet/workspace/namespace/cluster/node
- [ ] `/overview?fleets=f1,f2` returns correct aggregated data
- [ ] `/workspace-overview?workspace=ws1` returns one page payload aggregated across fleets and clusters
- [ ] `/workspaces` returns summaries grouped by `fleet+workspace`
- [ ] `/namespaces` returns summaries grouped by `fleet+workspace+namespace`
- [ ] `/nodes`, `/pods`, `/workloads` preserve source labels and do not cross-merge objects
- [ ] OpenAPI, Postman, README, and tests reflect the query-only design
