# Reference

This document gathers reference material that supports the design and implementation documents but is not part of the active architecture or spec.

## 1. Reference Repositories

These repositories are reference material only. They can be consulted to understand existing KubeSphere monitoring capabilities, extension structure, and plugin packaging patterns. They are not required runtime dependencies of this project.

- ordinary monitoring plugin reference:
  `/Users/zhangpeng/GolandProjects/github.com/Gentleelephant/extensions/whizard-monitoring`
- global monitoring plugin reference:
  `/Users/zhangpeng/GolandProjects/github.com/Gentleelephant/extensions/whizard-monitoring-pro`

## 2. Existing Platform Assumptions

For the selected phase-1 monitoring design:

- Global Relay is the default and only Region-to-Global summary-metrics delivery path
- Global Relay runs as a per-Region Ruler deployment and remote_writes results to Global Prometheus
- Global Prometheus is the only metrics receiver
- Global API Server is a query-only layer

## 3. Prometheus Design Notes

Recommended guidance for the Global Prometheus deployment:

- use only summary metrics from Global Relay
- keep retention short in phase 1, such as 7 to 15 days
- keep labels stable and low-cardinality
- avoid unbounded labels such as pod UID or container ID in Global metrics
- rely on Global Relay remote_write and receiver-side relabeling rather than modifying existing monitoring plugins

## 4. Component Implementation READMEs

- `global-apiserver/README.md`: current Global API Server build/run notes and implemented endpoints

## 5. Data Freshness and Status Details

The following statuses and signals are defined in [architecture.md](architecture.md#8-data-freshness-and-status-model). See that document for the full description.

### Logical Statuses

- `healthy`
- `disconnected`
- `monitoring_not_enabled`
- `relay_failure` / `collection_failure`
- `data_delayed`

### Observable Signals

Exposed through Global Relay compatibility/runtime metrics.

## 6. Open Questions

The following technical details remain unresolved at the design level. Do not silently invent answers for these — either mark as TBD in the relevant document or ask the user.

- namespace-level quota metric source, if namespace quota is later required
- exact workspace-to-namespace mapping source
- exact compute-node or GPU-node definition

## 7. Current Region Query-Layer Findings

The currently validated Region query layer provides these metrics needed by the
Global Relay path:

- `kube_pod_container_resource_requests`
- `kube_pod_container_resource_limits`
- `kubelet_volume_stats_used_bytes`
- `kubelet_volume_stats_capacity_bytes`
- `kube_node_status_capacity{resource="pods"}`
- `node:node_filesystem_used_bytes:sum`
- `node:node_filesystem_bytes_total:sum`
- `kubesphere_resourcequota_hard`
- `kubesphere_resourcequota_used`
- `kube_ingress_created`

Current phase-1 implications:

- application route counts should use Region Ingress metrics exposed by the
  existing Region query layer; `kube_ingress_created` has been validated for
  this purpose
- `kube_ingress_info` may be absent in Region environments where
  `kube-state-metrics` denylist rules suppress it, so Global Relay rules must
  not depend on `kube_ingress_info` as the only route source
- this project should adapt Global Relay recording rules to available Region
  query-layer metrics instead of requiring changes to existing Region
  monitoring component configuration
- namespace/workspace persistent storage fields should use PVC capacity/used semantics; the existing `requested` field and metric names are retained for API compatibility
- emptyDir, hostPath, container writable layer, and other ephemeral storage are
  not included in PVC metrics; they require separate ephemeral/container
  filesystem metrics if needed later
- cluster disk fields should use node filesystem used/total semantics
- namespace ingress/egress traffic is not included in phase 1 because the
  current Region query layer does not expose a stable namespace-level traffic
  source
- workspace quota fields should use KubeSphere ResourceQuota CRD metrics; these
  metrics carry `cluster`, `workspace`, and `resource`, but not `namespace`

## 8. Workspace Metric Auto-Routing Decision

Introduced to eliminate the confusing dual-metric-name pattern for workspace-attributable count metrics
(`platform_pod_total` vs `platform_workspace_pod_total`).

### Problem

`platform_pod_total` (from `global_cluster_pod_total`) and `platform_workspace_pod_total`
(from `global_workspace_pod_total`) represent different data: cluster-scoped total pods vs
workspace-attributed pods. But API users naturally expect `platform_pod_total + workspaces=ws-a`
to return the workspace-scoped count, not an error.

### Chosen approach (Phase 1 — API Server query layer)

A `workspaceScopeAutoRoute` map in the API Server rewrites three `RejectBusinessScope` metrics
to their workspace-attributed source when a `workspaces` selector is present:

| Platform metric | Routed expression |
|----------------|------------------|
| `platform_pod_total` | `sum(global_workspace_pod_total$selector_without_namespace)` |
| `platform_running_pod_total` | `sum(global_workspace_running_pod_total$selector_without_namespace)` |
| `platform_workload_total` | `sum(global_workspace_workload_total$selector_without_namespace)` |

The `$selector_without_namespace` token strips `namespace` from the generated PromQL because
`global_workspace_*` series do not carry a `namespace` label.

Rules:
- Trigger: `workspaces` selector is non-empty.
- Namespace-only filtering (without workspaces) still returns RejectBusinessScope error.
- Non-routable physical capacity metrics (`platform_cpu_usage_percent`, `platform_node_total`, etc.) continue to reject workspace/namespace selectors.

Implementation files:
- `global-apiserver/internal/handlers/metrics.go`: `workspaceScopeAutoRoute` map and `autoRouteWorkspaceMetric` function
- `docs/api/global-query-api-design.md`: API documentation
- `global-apiserver/docs/frontend-agent-resource-metrics-guide.md`: frontend usage guide

### Deferred approach (Future — Global Relay unified source)
An alternative is to have Global Relay emit a single `global_*` series carrying
both cluster and workspace labels, eliminating the dual-series pattern at the
storage level. This would remove the need for query-layer auto-routing but
requires Global Relay recording rule changes and storage migration.
See [global-query-api-design.md](../api/global-query-api-design.md#future-direction)
for the trade-off outline.

### Scope

Auto-routed metrics (3):
- `platform_pod_total`
- `platform_running_pod_total`
- `platform_workload_total`

Non-routable (retain RejectBusinessScope, 14):
- `platform_cpu_usage_cores`, `platform_cpu_capacity_cores`, `platform_cpu_usage_percent`
- `platform_memory_usage_bytes`, `platform_memory_capacity_bytes`, `platform_memory_usage_percent`
- `platform_storage_usage_bytes`, `platform_storage_capacity_bytes`, `platform_storage_usage_percent`
- `platform_node_total`, `platform_node_ready_total`
- `platform_cluster_total`
- `platform_pod_total` (already counted above — note: auto-routed)
- `platform_running_pod_total`, `platform_workload_total`

Note: `platform_pod_total`, `platform_running_pod_total`, and `platform_workload_total` are the ONLY
RejectBusinessScope metrics that can be workspace-attributed. All others (node count, capacity, cluster count)
are physical cluster properties and cannot meaningfully be split by workspace.
