# Architecture

This document defines the system architecture for KubeSphere Global monitoring phase 1.

It covers how components interact, where data moves, and what each component owns. It does not repeat implementation details that belong in the component-specific specs.

- For Region Adapter implementation: [region-adapter-spec.md](region-adapter-spec.md)
- For Global API spec: [global-query-api-design.md](global-query-api-design.md)
- For project context and background: [global-monitoring-overview.md](global-monitoring-overview.md)

## 1. High-Level Architecture

```text
+----------------------------------------------------------------+
| Region A                                                       |
| +----------------------------------------------------------+  |
| | KubeSphere Monitoring Stack + Region Global Monitoring   |  |
| | (unified query layer for multi-cluster Regions)          |  |
| +----------------------------+-----------------------------+  |
|                              | query fixed PromQL             |
|                              v                                |
| +----------------------------------------------------------+  |
| | Region Adapter (Go)                                      |  |
| | - queries Region global monitoring                       |  |
| | - transforms results into global_* metric contract       |  |
| | - exposes /metrics and health endpoints                  |  |
| +----------------------------+-----------------------------+  |
|                              | scrape                         |
|                              v                                |
| +----------------------------------------------------------+  |
| | Existing Vector Aggregator                               |  |
| | (plugin-owned Secret configuration)                      |  |
| +----------------------------+-----------------------------+  |
|                              | remote_write                   |
+------------------------------+----------------------------------+
                               |
                               v
+----------------------------------------------------------------+
| Global                                                         |
| +-------------------+         +-----------------------------+ |
| | Global API Server |  query  | Global Prometheus           | |
| | - frontend APIs   | <------ | - summary metric store      | |
| | - PromQL queries  |         | - PromQL query engine       | |
| | - response shaping|         | - Remote Write receiver     | |
| +-------------------+         +-----------------------------+ |
+----------------------------------------------------------------+
```

## 2. Component Responsibilities

### 2.1 Region Adapter

A thin Go service running in each Region.

- queries pre-aggregated metrics from the Region unified monitoring query layer using fixed PromQL expressions
- transforms query results into the Global metric contract (injects `region`)
- exposes transformed metrics in Prometheus exposition format on `/metrics`
- reports its own health and collection status
- depends on KubeSphere global monitoring being enabled for multi-cluster Regions
- does **not** implement Remote Write itself — relies on Vector Aggregator for delivery

See [region-adapter-spec.md](region-adapter-spec.md) for module layout, metric contract, and deployment.

### 2.2 Vector Aggregator (Existing)

Reused as-is; the plugin provides a Secret configuration to extend its behavior.

- scrapes the adapter `/metrics` endpoint
- remote_writes summary metrics to Global Prometheus
- existing Vector plugins are not modified

### 2.3 Global Prometheus

The only metrics receiver in phase 1.

- runs in Remote Write receiver mode
- stores only summary metrics (`global_*`), not full raw pod or container metrics
- provides PromQL query capability for Global API Server
- short retention (7–15 days recommended for phase 1)

### 2.4 Global API Server

A query-only layer that does not accept custom metric ingest.

- provides page-oriented product APIs for the frontend
- exposes query-only routes; scope is expressed with selectors such as `fleets`, `workspaces`, `namespaces`, `clusters`, and `nodes`
- executes PromQL queries against Global Prometheus
- performs lightweight secondary aggregation for response shaping
- does **not** expose Prometheus directly to the frontend

See [global-query-api-design.md](global-query-api-design.md) for endpoint definitions, response models, and query behavior.

## 3. Data Flow

1. Region monitoring stack collects raw metrics as it does today.
2. For multi-cluster Regions, Region global monitoring on Host provides the unified query layer across host and member clusters.
3. Region Adapter periodically queries the unified query layer using fixed validated PromQL expressions.
4. Region Adapter transforms results, normalizes labels, and updates its in-memory metrics snapshot.
5. Region Adapter exposes the snapshot on `/metrics`.
6. Existing Vector Aggregator (via plugin-provided Secret config) scrapes `/metrics`.
7. Vector Aggregator remote_writes summary metrics to Global Prometheus.
8. Global Prometheus stores the metrics.
9. Global API Server queries Global Prometheus using PromQL.
10. Global API Server shapes page-oriented responses from Prometheus query results.
11. Frontend consumes product APIs from Global API Server.

## 4. Aggregation Boundary

### Region Adapter Computes

- Region-level summary extraction from Region global monitoring query results
- Node summary extraction
- Control plane metric extraction (etcd, API server, scheduler)
- Workspace and namespace usage extraction
- Ranking candidate metrics (CPU, memory usage)
- Health and freshness metadata

### Global Computes

- Cross-Region aggregation (summing across Regions)
- Global top-N rankings
- Query-time filtering, multi-fleet selector handling, and sorting
- Time-window query responses
- Final API response shaping and model conversion

## 5. Metric Scope Boundary

Stored in Global:

- Region summary metrics
- Cluster summary metrics
- Node summary metrics
- Control plane summary metrics (etcd, API server, scheduler)
- Workspace and namespace resource usage summaries
- Ranking input metrics
- Resource identity and status info metrics (namespace, pod, deployment, statefulset, daemonset listing)
- Current `ALERTS` samples and query-time alert classification counts
- Freshness and push health metrics

Not stored in Global in phase 1:

- All pod-level raw resource time series (CPU, memory, disk per pod)
- All container-level raw metrics
- All workload-level raw resource time series
- Logs, traces, and events
- Alertmanager state, alert rules, silences, acknowledgements, notifications, and alert history
- Namespace-level hard quota metrics without stable namespace identity

## 6. Push and Delivery Model

Phase 1 uses a push-based transport model, but not Prometheus Pushgateway.

- adapter exposes metrics in Prometheus exposition format on `/metrics`
- existing Vector Aggregator (via Secret config) scrapes only adapter-produced summary metrics
- Vector Aggregator uses Remote Write to send summary metrics to Global Prometheus
- Global Prometheus Remote Write Receiver must be enabled

This avoids modifying existing monitoring infrastructure while establishing a clean Region-to-Global data path.

## 7. Topology Label Rules

- `region`: injected by the adapter from its own configuration (Region unified monitoring query results do not provide this label)
- `cluster`: preserved from the source query result
- `workspace`, `namespace`, `component`: preserved where applicable
- high-cardinality labels (pod UID, container ID, request ID) are never exposed in Global metrics

## 8. Data Freshness and Status Model

Global explicitly exposes status, not just "no data".

The following logical states are surfaced through the API:

- `healthy` — data flowing normally
- `disconnected` — Region not reachable
- `monitoring_not_enabled` — Region global monitoring not enabled
- `adapter_failure` — adapter process or collection failing
- `data_delayed` — last successful collection beyond freshness threshold

Minimum observable signals (from adapter self-metrics):

- adapter up/down
- last collection timestamp
- last successful collection timestamp
- collection duration
- query failure count
- exported series count

## 9. Fixed Architecture Decisions

These decisions are fixed for phase 1 and must not be re-opened without explicit requirement changes:

- Phase 1 targets only monitoring panels and summary views.
- Multi-cluster Regions must enable KubeSphere global monitoring.
- Region Adapter depends on the Region unified monitoring query layer.
- Region unified monitoring on Host is treated primarily as a query frontend, not assumed to own final raw-metric storage.
- Region Adapter is a thin Go service.
- Phase-1 default path is Adapter-side fixed PromQL queries against the Region unified monitoring query layer.
- Existing Vector Aggregator scrapes the adapter through plugin-provided Secret configuration.
- Existing Vector Aggregator remote_writes summary metrics to Global Prometheus.
- Global Prometheus is the only metrics receiver.
- Global API Server provides query APIs only, not custom ingest APIs.
- Global stores only summary metrics, not full raw pod or container metrics.
- Phase-1 monitoring implementation focuses on used resource data, aggregated statistics, and workspace ResourceQuota hard/used summaries.
- Namespace-level hard quota remains out of scope until Region source metrics expose namespace identity.
