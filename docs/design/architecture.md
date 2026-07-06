# Architecture

This document defines the system architecture for KubeSphere Global monitoring phase 1.

It covers how components interact, where data moves, and what each component owns. It does not repeat implementation details that belong in the component-specific specs.

- For Global Relay implementation: [global-relay-implementation.md](global-relay-implementation.md)
- For Global API spec: [global-query-api-design.md](../api/global-query-api-design.md)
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
| | Global Relay (Thanos Ruler)                              |  |
| | - evaluates recording rules against Region monitoring    |  |
| | - produces global_* summary metrics                      |  |
| | - remote_writes results to Global Prometheus             |  |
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

### 2.1 Global Relay

A per-Region Thanos Ruler deployment.

- evaluates fixed recording rules against the Region unified monitoring query layer
- produces `global_*` summary metrics according to the phase-1 metric contract
- maps stable Region source metrics into that contract when Region metric names
  differ from the Global API-facing `global_*` names
- injects the `region` / `fleet` label from its own configuration
- remote_writes results directly to Global Prometheus
- exposes Ruler runtime metrics so health and freshness remain observable
- depends on KubeSphere global monitoring being enabled for multi-cluster Regions

See [global-relay-implementation.md](global-relay-implementation.md) for rule groups, deployment, and metric contract details.

### 2.2 Global Prometheus

The only metrics receiver in phase 1.

- runs in Remote Write receiver mode
- stores only summary metrics (`global_*`), not full raw pod or container metrics
- provides PromQL query capability for Global API Server
- short retention (7–15 days recommended for phase 1)

### 2.3 Global API Server

A query-only layer that does not accept custom metric ingest.

- provides page-oriented product APIs for the frontend
- exposes query-only routes; scope is expressed with selectors such as `fleets`, `workspaces`, `namespaces`, `clusters`, and `nodes`
- executes PromQL queries against Global Prometheus
- performs lightweight secondary aggregation for response shaping
- does **not** expose Prometheus directly to the frontend

See [global-query-api-design.md](../api/global-query-api-design.md) for endpoint definitions, response models, and query behavior.

## 3. Data Flow

1. Region monitoring stack collects raw metrics as it does today.
2. For multi-cluster Regions, Region global monitoring on Host provides the unified query layer across host and member clusters.
3. Global Relay evaluates fixed recording rules against the unified query layer.
4. Global Relay produces `global_*` summary metrics and injects per-Region identity labels.
   These rules may use Region-native stable source metrics, such as
   `kube_ingress_created`, to produce the unified Global metric contract, such
   as `global_ingress_info`.
5. Global Relay remote_writes summary metrics to Global Prometheus.
6. Global Prometheus stores the metrics.
7. Global API Server queries Global Prometheus using PromQL.
8. Global API Server shapes page-oriented responses from Prometheus query results.
9. Frontend consumes product APIs from Global API Server.

## 4. Aggregation Boundary

### Global Relay Computes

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

Phase 1 uses a push-based transport model through Prometheus Remote Write.

- Global Relay evaluates recording rules inside each Region
- Global Relay remote_writes only `global_*` summary metrics to Global Prometheus
- Global Prometheus Remote Write Receiver must be enabled
- Global Prometheus uses relabel rules to drop any non-`global_*` series at ingestion time

This establishes a clean Region-to-Global data path without modifying existing Region monitoring infrastructure.
Global API Server depends on the `global_*` contract only; for example, route
APIs read `global_ingress_info` and do not depend on whether Global Relay
sourced it from `kube_ingress_created` or another equivalent Region Ingress
metric.

## 7. Topology Label Rules

- `region` / `fleet`: injected by Global Relay from its own configuration (Region unified monitoring query results do not provide this label)
- `cluster`: preserved from the source query result
- `workspace`, `namespace`, `component`: preserved where applicable
- high-cardinality labels (pod UID, container ID, request ID) are never exposed in Global metrics

## 8. Data Freshness and Status Model

Global explicitly exposes status, not just "no data".

The following logical states are surfaced through the API:

- `healthy` — data flowing normally
- `disconnected` — Region not reachable
- `monitoring_not_enabled` — Region global monitoring not enabled
- `relay_failure` / `collection_failure` — Global Relay rule evaluation or remote_write failing
- `data_delayed` — last successful push beyond freshness threshold

Minimum observable signals (from Global Relay compatibility/runtime metrics):

- relay up/down
- last evaluation timestamp
- last successful remote_write timestamp
- rule evaluation duration
- evaluation failure count
- exported series count

## 9. Fixed Architecture Decisions

These decisions are fixed for phase 1 and must not be re-opened without explicit requirement changes:

- Phase 1 targets only monitoring panels and summary views.
- Multi-cluster Regions must enable KubeSphere global monitoring.
- Global Relay is the sole Region-to-Global summary-metrics delivery path.
- Global Relay depends on the Region unified monitoring query layer.
- Region unified monitoring on Host is treated primarily as a query frontend, not assumed to own final raw-metric storage.
- Global Relay is a Ruler-based recording-rule service that evaluates fixed PromQL and remote_writes results to Global Prometheus.
- Global Prometheus is the only metrics receiver.
- Global API Server provides query APIs only, not custom ingest APIs.
- Global stores only summary metrics, not full raw pod or container metrics.
- Phase-1 monitoring implementation focuses on used resource data, aggregated statistics, and workspace ResourceQuota hard/used summaries.
- Namespace-level hard quota remains out of scope until Region source metrics expose namespace identity.
