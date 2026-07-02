# Global Query API Design

## 1. Purpose

This document defines the phase-1 Global monitoring query API.

The API is query-only:

- Global does not provide a custom metrics ingest API
- Region-side summary metrics are still produced by Region Adapter or Global Relay and delivered through Remote Write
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

Core routes:

- `GET /region_metrics`
- `GET /cluster_metrics`
- `GET /node_metrics`
- `GET /workspace_metrics`
- `GET /namespace_metrics`
- `GET /workload_metrics`
- `GET /component_metrics`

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
requested/used, object totals, pod phase, and request/limit usage percentages.
Workspace percentage metrics use workspace requests or limits as the
denominator, not hard quota.

`GET /namespace_metrics`

Returns named namespace metrics grouped by `fleet + cluster + workspace + namespace`.

Typical use:

- `/namespace_metrics?fleets=f1&workspaces=ws1&metrics_filter=namespace_cpu_used_cores|namespace_memory_used_bytes`
- `/namespace_metrics?workspaces=ws1&metrics_filter=namespace_cpu_used_cores|namespace_cpu_requests_usage_percent&sort_metric=namespace_cpu_requests_usage_percent&page=1&limit=10`

Namespace metric templates include namespace identity, CPU/memory used,
requests, limits, PVC requested/used, pod/workload totals, pod phase, and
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
plus freshness or adapter status.

`workspaceTotal` is deduplicated from workspace summary metrics currently
visible in Global Prometheus.

Replacement using core APIs:

- `/region_metrics?metrics_filter=region_cluster_total|region_namespace_total|region_workspace_total|region_adapter_up|region_freshness_timestamp_seconds`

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
usage, pod phase distribution, pod QoS distribution, and per-fleet/per-cluster
breakdown. Hard quota remains out of phase-1 scope and is returned as `null`.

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
`routeTotal` is backed by ingress info metrics. Workspace storage uses PVC
semantics: `storageUsedBytes` and `pvcUsedBytes` are backed by PVC used bytes,
and `pvcRequestedBytes` is backed by PVC requested bytes.

Typical use:

- `/workspaces?fleets=f1,f2`
- `/workspaces?workspaces=ws1,ws2`

Replacement using core APIs:

- `/workspace_metrics?metrics_filter=workspace_.*`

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

Namespace summaries include CPU and memory usage, requests, and limits, plus
PVC requested/used bytes. The compatibility endpoint supports sorting by the
same namespace metric names used by `/namespace_metrics`, including computed
request/limit usage percentage fields. Namespace ingress and egress traffic are
not part of phase 1 because the current Region query layer does not provide a
stable namespace-level traffic source.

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
