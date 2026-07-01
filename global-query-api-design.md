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

Removed from the current design:

- `/fleets/{fleet}/...`
- `/workspaces/{workspace}/...`
- `/namespaces/{namespace}/...`
- `/clusters/{cluster}/nodes`
- `/nodes/{node}`

## 5. Endpoint Semantics

### 5.1 Overview

`GET /overview`

Returns one aggregate summary for the current selector set.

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

### 5.2 Fleets

`GET /fleets`

Returns discovered fleets, per-fleet cluster, namespace, and workspace counts,
plus freshness or adapter status.

`workspaceTotal` is deduplicated from workspace summary metrics currently
visible in Global Prometheus.

### 5.3 Clusters

`GET /clusters`

Returns cluster summaries grouped by:

- `fleet + cluster`

### 5.4 Nodes

`GET /nodes`

Returns node summaries grouped by:

- `fleet + cluster + node`

This is a list endpoint, not a detail endpoint. Single-node views are done through exact query filters.

### 5.6 Control Plane

`GET /control-plane`

Returns etcd, API server, and scheduler summaries for the selected scope.

### 5.7 Rankings

`GET /rankings`

Required parameters:

- `scope=cluster|workspace|namespace`
- `metric=cpu|memory`

Optional parameters:

- `fleets`
- `limit`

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

### 5.9 Namespaces

`GET /namespaces`

Returns namespace usage summaries grouped by:

- `fleet + workspace + cluster + namespace`

Typical use:

- `/namespaces?fleets=f1`
- `/namespaces?fleets=f1&workspaces=ws1`
- `/namespaces?fleets=f1&workspaces=ws1&namespaces=ns1,ns2`

Namespace summaries include CPU and memory usage, requests, and limits, plus
PVC requested/used bytes. Namespace ingress and egress traffic are not part of
phase 1 because the current Region query layer does not provide a stable
namespace-level traffic source.

### 5.10 Resource Lists

List endpoints:

- `GET /pods`
- `GET /deployments`
- `GET /statefulsets`
- `GET /daemonsets`
- `GET /workloads`

These endpoints support multi-fleet queries but do not merge different source objects into one. Each returned item preserves its source labels such as `fleet`, `workspace`, `namespace`, and `cluster`.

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
