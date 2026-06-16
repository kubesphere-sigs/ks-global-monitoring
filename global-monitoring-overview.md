# Global Monitoring Overview

## 1. Purpose

This document is the consolidated phase-1 overview for KubeSphere Global monitoring.

It combines the previously separated context and architecture materials into one place so that a new engineer or agent can understand:

- why this work exists
- what phase 1 must deliver
- which architecture decisions are already fixed
- how Region and Global responsibilities are split
- what the main risks and constraints are

## 2. Project Background

This project is about adding a new Global layer above multiple Region KubeSphere instances.

Current baseline:

- KubeSphere already supports multi-cluster management.
- A customer requires an additional Global layer above multiple Region KubeSphere deployments.
- Global is not a replacement for each Region KubeSphere control plane.
- Global is a higher-level governance and management plane.

Terminology used in this design:

- `Global`: the unified management plane above multiple Region KubeSphere instances
- `Region`: one KubeSphere deployment
- `Zone`: the member Kubernetes clusters managed inside a Region KubeSphere

## 3. What Needs To Be Built

The current implementation task is phase-1 monitoring support for Global.

The owner of this task is responsible for understanding and implementing the monitoring-related architecture and interfaces required by the Global layer.

## 4. Phase-1 Scope

Phase 1 is limited to monitoring panels and summary views.

Included:

- Region overview
- Zone resource monitoring
- cluster and node summaries
- compute node summaries
- etcd monitoring
- API server monitoring
- scheduler monitoring
- CPU and memory ranking views
- resource usage summaries
- workspace or enterprise-space resource usage
- namespace or project level resource usage summary

Not included:

- alert center
- logs
- traces
- full raw pod-level observability
- cross-region runtime orchestration

Pod-related support is needed only as aggregated statistics, not as full pod-level raw monitoring streams.

Additional phase-1 prerequisite:

- for multi-cluster Regions, KubeSphere global monitoring must be enabled
- the Region Adapter depends on the Region-level unified monitoring query layer rather than directly querying each member cluster Prometheus
- phase-1 monitoring implementation focuses on used resource data and aggregated statistics only, and does not include hard quota data

## 5. Requirement Interpretation

The requirement documents indicate that Global should support:

- centralized monitoring visibility
- cluster resource usage views
- workspace, enterprise-space, and project resource usage views
- control plane monitoring views
- ranking pages such as CPU top 10 and memory top 10

This means phase-1 monitoring needs aggregated platform and business resource data, not a full cross-region raw metrics platform.

## 6. Main Architecture Discussions

Several architecture options were discussed.

### Option A: Global directly pulls monitoring data from all Regions

Concerns:

- poor scalability when the number of Regions becomes large
- configuration and connection management complexity
- query latency depends on all Regions
- poor stability for Global dashboard pages

Conclusion:

- not selected as the main phase-1 architecture

### Option B: Regions push raw metrics to Global and Global computes everything

Pros:

- less reliance on direct per-request fan-out from Global

Concerns:

- Global becomes a heavy monitoring computation platform
- storage and query scope can easily grow too large

Conclusion:

- not selected in raw-metrics form

### Option C: Region computes required summary metrics and exports them for delivery to Global

Pros:

- lower coupling with Global runtime queries
- avoids full cross-region raw metrics centralization
- reuses existing Region monitoring stack
- reuses KubeSphere Region global monitoring capability
- fits phase-1 summary-oriented monitoring scope

Conclusion:

- selected

## 7. Final Architecture Decision

The final agreed architecture is:

- each Region keeps its existing monitoring stack and raw metrics storage
- for multi-cluster Regions, KubeSphere global monitoring on Host acts primarily as the Region-level unified monitoring query layer
- a new Region-side adapter/plugin calculates the monitoring data required by Global from that Region-level unified query layer
- the adapter exposes calculated monitoring metrics in Prometheus format
- the existing Region Vector Aggregator loads plugin-provided Secret configuration, scrapes the adapter metrics, and remote_writes them to Global Prometheus
- Global provides an API Server for frontend access
- Global provides a Prometheus instance to store summary metrics and support query and aggregation

High-level role split:

- Region keeps raw monitoring and local detailed observability
- Region global monitoring provides Region-internal unified query capability
- Region Adapter performs the final Global-facing summary production
- Global stores summary metrics and provides global monitoring APIs

## 8. High-Level Architecture

```text
+-------------------+           +-------------------+
| Region A                                  | Region B
| KubeSphere                                | KubeSphere
| Monitoring Stack + Region Global Monitor  | Monitoring Stack + Region Global Monitor
| + Adapter Plugin (/metrics)               | + Adapter Plugin (/metrics)
| + Existing Vector Aggregator              | + Existing Vector Aggregator
+-------------------+                       +-------------------+
          |                                          |
          | remote_write summary metrics             | remote_write summary metrics
          v                                          v
    +------------------------------------------------+
    | Global                                         |
    |                                                |
    |  +------------------+                          |
    |  | Global API Server|                          |
    |  | - frontend APIs  |                          |
    |  | - authz/filter   |                          |
    |  | - query/aggregate|                          |
    |  +--------+---------+                          |
    |           |                                    |
    |           v                                    |
    |  +------------------+                          |
    |  | Prometheus       |                          |
    |  | - store summary  |                          |
    |  | - PromQL query   |                          |
    |  | - summary metric store|                     |
    |  +------------------+                          |
    +------------------------------------------------+
```

## 9. Goals

- reuse the existing Region monitoring system as much as possible
- reuse KubeSphere Region global monitoring as the mandatory data source for multi-cluster Region aggregation in phase 1
- avoid direct Global fan-out querying to dozens of Regions during page rendering
- avoid storing full raw metrics from all Regions in Global
- support phase-1 monitoring pages and summaries defined in the requirement documents
- keep Global as a summary aggregation plane, not a replacement for Region monitoring

## 10. Non-Goals

- no global raw metrics collection for all pods or containers
- no global logs, traces, or alert center in phase 1
- no cross-region runtime orchestration
- no replacement of Region-local KubeSphere monitoring pages
- no attempt to rebuild Region-internal multi-cluster monitoring aggregation outside KubeSphere global monitoring in phase 1
- no hard quota collection or hard quota display in phase-1 monitoring implementation

## 11. Component Responsibilities

### 11.1 Region Side

Region is responsible for:

- keeping the existing raw monitoring stack
- for multi-cluster Regions, providing KubeSphere global monitoring as the Region-level unified query layer
- calculating summary metrics required by Global through the adapter
- exposing summary metrics for existing Vector Aggregator scrape and Remote Write

Region is not expected to:

- push all raw pod, container, or workload metrics
- replace its own local monitoring functions
- rebuild per-member aggregation inside adapter code

### 11.2 Region Adapter Plugin

Responsibilities:

- read monitoring data from the Region-level unified monitoring query layer
- calculate the summary metrics required by Global
- add stable labels such as `region`, `zone`, `cluster`, `workspace`, `namespace`, `component`
- expose calculated metrics in Prometheus exposition format through `/metrics`
- report adapter health and last successful collection state

Constraints:

- the adapter should not expose all raw metrics
- the adapter should only expose summary metrics required by phase-1 pages
- the adapter should be configurable for query expressions and collection interval
- the adapter should not implement Prometheus Remote Write by itself in phase 1
- the adapter should use fixed validated PromQL queries against the Region unified query layer as the default phase-1 collection path
- for multi-cluster Regions, the adapter depends on KubeSphere global monitoring being enabled

### 11.3 Global API Server

Responsibilities:

- provide monitoring APIs for the Global frontend
- query Prometheus instead of exposing Prometheus directly to frontend
- apply permission filtering by Region, Zone, cluster, workspace, or namespace if needed
- perform lightweight secondary aggregation for page responses
- convert monitoring storage semantics into product-facing response models

Typical API capabilities:

- Region monitoring overview
- Zone resource overview
- control plane monitoring
- cluster list and node summary
- resource usage ranking
- workspace or namespace usage summary
- data freshness and Region status

### 11.4 Global Prometheus

Responsibilities:

- act as the Remote Write receiver for Region summary metrics
- store summary metrics from all Regions
- provide PromQL query capability for Global APIs
- support short-term history queries for charts

Positioning:

- Prometheus in Global stores only summary metrics
- it is not used as a full cross-region raw metrics backend

## 12. Data Flow

1. Region monitoring stack collects raw metrics as it does today.
2. For multi-cluster Regions, Region global monitoring on Host provides the unified query layer across host and member clusters.
3. Region Adapter periodically queries the Region unified monitoring query layer using fixed validated PromQL expressions.
4. Region Adapter calculates the final Global-required summary metrics.
5. Region Adapter exposes summary metrics on `/metrics`.
6. Existing Region Vector Aggregator loads plugin-provided Secret configuration and scrapes adapter metrics.
7. Existing Region Vector Aggregator remote_writes the scraped summary metrics to Global Prometheus.
8. Global Prometheus stores the metrics.
9. Global API Server queries Prometheus and performs lightweight aggregation.
10. Frontend queries Global API Server.

## 13. Push and Delivery Model

Use a push-based transport model, but do not use Prometheus Pushgateway as the main architecture for persistent monitoring metrics.

Phase-1 recommendation:

- adapter exposes metrics in Prometheus format
- existing Region Vector Aggregator scrapes only adapter-produced summary metrics through Secret-based configuration
- existing Region Vector Aggregator uses Remote Write to send summary metrics to Global Prometheus
- Global Prometheus Remote Write Receiver must be enabled in supported mode

## 14. Aggregation Boundary

### Region Adapter Computes

- Region-level summary extraction based on Region global monitoring results
- Zone and cluster resource summaries
- workspace and namespace usage summaries
- control plane metric extraction
- ranking candidates
- health and freshness metadata

### Global Computes

- cross-Region aggregation
- global top N
- query-time filtering and sorting
- time-window query responses
- final API response shaping

This keeps Global from becoming a full monitoring computation backend while still supporting Global-level views.

## 15. Metric Scope Boundary

Global should store and query:

- Region summary metrics
- Zone summary metrics
- cluster summary metrics
- node summary metrics
- control plane summary metrics
- workspace and namespace resource usage summary
- ranking input metrics
- freshness and push health metrics

Global should not store in phase 1:

- all pod-level raw metrics
- all container-level raw metrics
- all workload-level raw metrics
- full logs and traces
- alert rules and alert history

## 16. Required Phase-1 Pages And Views

Phase-1 must support at least:

- Region overview
- CPU top 10
- memory top 10
- Zone physical resource monitoring
- etcd monitoring
- API server monitoring
- scheduler monitoring
- resource usage ranking
- cluster list
- cluster node summary
- compute node summary
- workspace or enterprise-space resource usage
- namespace or project level resource usage summary

## 17. Data Freshness and Status Model

Global should explicitly expose status, not just "no data".

At minimum:

- `region_connected`
- `monitoring_enabled`
- `adapter_up`
- `last_scrape_or_collection_timestamp`
- `data_freshness_seconds`
- `remote_write_success_total`
- `remote_write_failure_total`

Recommended frontend states:

- healthy
- disconnected
- monitoring_not_enabled
- adapter_failure
- data_delayed
- no_permission

## 18. Prometheus Design Notes

Recommended guidance:

- use only summary metrics from Region adapters
- keep retention short in phase 1, such as 7 to 15 days
- keep labels stable and low-cardinality
- avoid unbounded labels such as pod UID or container ID in Global metrics
- prefer existing Vector Aggregator Secret-based delivery rather than modifying existing monitoring plugins or implementing Remote Write inside adapter code

## 19. Why This Architecture Was Chosen

This design was chosen because it provides a practical balance:

- it reduces invasive changes to the existing Region monitoring path
- it reuses the existing KubeSphere Region global monitoring unified query capability instead of rebuilding Region-internal aggregation
- it avoids Global needing to query many Regions synchronously for every page
- it keeps Global focused on summary visibility and global monitoring entry points
- it limits storage scope in Global to the metrics required by phase 1

## 20. Risks and Mitigations

### Risk 1: Metric Definition Mismatch

If Region adapter calculations and Global page semantics are not aligned, results will be inconsistent.

Mitigation:

- define a strict phase-1 metric contract before implementation
- validate all summary definitions against Region global monitoring query results

### Risk 2: High Label Cardinality

If adapter exposes overly detailed labels, Global Prometheus storage and query costs will increase rapidly.

Mitigation:

- expose only summary metrics
- limit labels to stable business dimensions

### Risk 3: Adapter Query Pressure On Region Monitoring

If adapter runs too many expensive queries, Region-local monitoring may be impacted.

Mitigation:

- use periodic queries with bounded scope
- use preconfigured query templates
- cache or pre-aggregate where possible

### Risk 4: Stale Dashboards

Mitigation:

- track freshness and health metrics
- surface stale-data state in Global UI

### Risk 5: Remote Write Resource Pressure

Remote Write adds sender overhead and increases memory usage on the sending side.

Mitigation:

- send only `global_*` summary metrics
- use write relabeling if needed to ensure only adapter metrics are forwarded
- keep retention and cardinality tightly controlled in Global

## 21. Key Implementation Notes

When continuing this project, assume the following decisions are already made:

- push-based summary architecture is selected
- Region adapter/plugin is required
- phase-1 multi-cluster Region support requires KubeSphere global monitoring
- Global API Server is required
- Global Prometheus is required
- phase-1 scope is monitoring panels only
- pod-related data is needed only as aggregated usage and count summaries

Do not re-open these questions unless requirements change:

- whether Global should pull all Region data live
- whether Pushgateway should be the primary architecture
- whether Global should ingest all raw metrics
- whether a multi-cluster Region can skip KubeSphere global monitoring in phase 1
- whether phase 1 should include logs, traces, or alerts

## 22. Related Implementation Documents

- `region-adapter-spec.md`
- `global-query-api-design.md`
