# Global Relay Implementation

This document describes Global Relay — the sole Region-to-Global summary-metrics path in phase 1.

For the overall architecture and data flow, see [architecture.md](architecture.md).  
For the Global API surface, see [global-query-api-design.md](../api/global-query-api-design.md).

## Role

Global Relay is a per-Region Thanos Ruler deployment that:

- evaluates fixed recording rules against the Region unified monitoring query layer
- produces `global_*` summary metrics according to the phase-1 metric contract
- injects the `fleet` / `region` label from its own configuration
- remote_writes results directly to Global Prometheus
- exposes Ruler runtime metrics so that Region health and data freshness remain observable

## Data Path

```text
Region unified monitoring query layer
  → Global Relay (recording rules)
  → remote_write
  → Global Prometheus
  → Global API Server
```

## Rule Groups

The Global Relay chart renders one rule group per phase-1 view. Each group can be enabled or disabled through `config.ruleGroups`.

| Group | Purpose |
|---|---|
| `platform_overview` | Fleet-level CPU, memory, storage, node, and cluster totals |
| `cluster_resources` | Per-cluster resource usage, capacity, and object counts |
| `node_summary` | Per-node CPU, memory, pod capacity, and readiness |
| `control_plane` | etcd, API server, and scheduler health/latency summaries |
| `workspace_usage` | Workspace aggregated usage, ResourceQuota hard/used, and object totals |
| `namespace_usage` | Namespace aggregated usage, quota, and object totals |
| `resource_listing` | Identity/status metrics for namespace, pod, deployment, statefulset, daemonset listings |
| `alert_summary` | Current `ALERTS` samples for global alert count/classification |

All rules inject the `fleet` label and preserve `cluster`, `workspace`, `namespace`, and other business dimensions. High-cardinality labels such as pod UID or container ID are not exposed.

## Compatibility / Health Metrics

When `config.compatibilityMetricsRules` is enabled, Global Relay produces a small set of synthetic metrics that mirror Ruler health signals. These metrics are consumed by Global API Server to determine Region status.

Current names:

- `global_fleet_relay_up`
- `global_fleet_relay_last_collect_timestamp_seconds`
- `global_fleet_relay_last_successful_collect_timestamp_seconds`
- `global_fleet_relay_query_failure_total`
- `global_fleet_relay_collection_duration_seconds`
- `global_fleet_relay_exported_series_total`

These depend on Region unified monitoring scraping the Global Relay `/metrics` endpoint through the chart-created `ServiceMonitor`.

## Deployment

See [deploy/global-relay/README.md](../../deploy/global-relay/README.md) for the extension package and [deploy/global-relay/charts/global-relay/README.md](../../deploy/global-relay/charts/global-relay/README.md) for the Helm chart parameters.

Required values:

| Value | Meaning |
|---|---|
| `config.fleet` | Globally unique Region/Fleet identity, emitted as the `fleet` label |
| `config.queryEndpoint` | Region unified monitoring query endpoint (Thanos Query / Whizard Gateway) |
| `config.remoteWriteEndpoint` | Global Prometheus `/api/v1/write` endpoint reachable from the Region |
| `config.evaluationInterval` | Recording-rule evaluation interval |

## Verification

1. Confirm rules render without errors:

   ```bash
   helm template global-relay deploy/global-relay/charts/global-relay \
     --set config.fleet=fleet-a \
     --set config.queryEndpoint=http://gateway:9090 \
     --set config.remoteWriteEndpoint=http://global:9090/api/v1/write
   ```

2. Confirm `global_*` metrics arrive in Global Prometheus after deployment.

3. Query compatibility metrics to verify Region health:

   ```promql
   global_fleet_relay_up
   global_fleet_relay_last_successful_collect_timestamp_seconds
   ```

## Metric Contract

Global Relay must produce exactly the `global_*` summary metrics expected by Global API Server. If metric names, label sets, or aggregation semantics change, both the chart and Global API Server must be updated together.

### Route / Ingress Semantics

Phase-1 application route counts are represented as Kubernetes Ingress
identity/count metrics in Global:

- `global_ingress_info` is the Global identity metric for Ingress objects.
- `global_workspace_ingress_total` is the workspace-level route total derived
  from Ingress objects and namespace workspace ownership.

Global Relay must adapt to stable Ingress source metrics already exposed by the
Region unified monitoring query layer. It must not require operators to modify
the Region `kube-state-metrics` configuration. The currently validated source
for route counts is `kube_ingress_created`; some Region environments denylist
`kube_ingress_info`, so `kube_ingress_info` must not be treated as the only
valid source.

Workspace route totals are attributed by joining Ingress identity
(`cluster + namespace + ingress`) with namespace ownership from
`kube_namespace_labels`, then preserving the derived `workspace` label in the
rendered `global_*` metrics.

For the complete phase-1 metric contract, see the recording rules rendered by the chart and the API expectations documented in [global-query-api-design.md](../api/global-query-api-design.md).
