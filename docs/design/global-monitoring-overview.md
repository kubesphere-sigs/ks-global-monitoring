# Global Monitoring Overview

## 1. Purpose

This document provides the project context for KubeSphere Global monitoring phase 1.

It explains why this work exists, what phase 1 covers, how the architecture was chosen, and what the main risks are.

For the actual architecture, component responsibilities, and data flow, see [architecture.md](architecture.md).

For Global Relay implementation details, see [global-relay-implementation.md](global-relay-implementation.md).

For Global API spec, see [global-query-api-design.md](../api/global-query-api-design.md).

For reference material (repositories, design notes, platform assumptions), see [reference.md](reference.md).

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
- `Cluster`: the member Kubernetes clusters managed inside a Region KubeSphere

Phase-1 implementation rule for topology labels:

- `region` is injected by Global Relay from its own configuration because Region unified monitoring query results do not provide a `region` label
- `cluster` is the only Region-internal topology dimension kept in phase 1

## 3. What Needs To Be Built

The current implementation task is phase-1 monitoring support for Global.

The owner of this task is responsible for understanding and implementing the monitoring-related architecture and interfaces required by the Global layer.

Key delivery streams:

- **Region side**: a Global Relay Ruler deployment per Region that evaluates recording rules against the Region unified monitoring query layer and remote_writes `global_*` summary metrics to Global Prometheus, plus a deployable plugin package
- **Global side**: a Global API Server that provides frontend-facing query APIs, plus a deployment Helm chart including Global Prometheus

## 4. Phase-1 Scope

Phase 1 is limited to monitoring panels and summary views.

Included:

- Region overview
- cluster resource monitoring
- cluster and node summaries
- etcd monitoring
- API server monitoring
- scheduler monitoring
- CPU and memory ranking views
- resource usage summaries
- workspace or enterprise-space resource usage
- workspace ResourceQuota hard/used summaries
- namespace or project level resource usage summary
- namespace, pod, and workload list views (identity and status info, not raw resource time series)
- current alert samples and query-time classification counts for overview cards

Excluded from phase-1 monitoring implementation:

- compute node summaries (definition is TBD / deferred; no GPU/AI node labels observed)
- namespace-level quota data unless the Region source metrics add a namespace dimension

Not included:

- alert center
- logs
- traces
- full raw pod-level observability
- cross-region runtime orchestration

Pod-related resource usage is exposed as aggregated statistics. Pod identity and status info metrics are exposed for list views. Full pod-level raw resource time series are not stored in Global.

Additional phase-1 prerequisite:

- for multi-cluster Regions, KubeSphere global monitoring must be enabled
- Global Relay depends on the Region-level unified monitoring query layer rather than directly querying each member cluster Prometheus
- phase-1 monitoring implementation focuses on used resource data and aggregated statistics, including workspace-level ResourceQuota hard/used summaries
- compute node summaries are out of scope for phase 1 because the definition and detection rule are still TBD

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

In this option, Global Relay evaluates fixed recording rules inside each Region to produce the required `global_*` summary metrics and remote_writes them to Global Prometheus.

- lower coupling with Global runtime queries
- avoids full cross-region raw metrics centralization
- reuses existing Region monitoring stack
- reuses KubeSphere Region global monitoring capability
- fits phase-1 summary-oriented monitoring scope

Conclusion:

- selected

## 7. Goals

- reuse the existing Region monitoring system as much as possible
- reuse KubeSphere Region global monitoring as the mandatory data source for multi-cluster Region aggregation in phase 1
- avoid direct Global fan-out querying to dozens of Regions during page rendering
- avoid storing full raw metrics from all Regions in Global
- support phase-1 monitoring pages and summaries defined in the requirement documents
- keep Global as a summary aggregation plane, not a replacement for Region monitoring

## 8. Non-Goals

- no global raw metrics collection for all pods or containers
- no global logs, traces, or alert center in phase 1; only current `ALERTS`
  samples and query-time classification counts are supported
- no cross-region runtime orchestration
- no replacement of Region-local KubeSphere monitoring pages
- no attempt to rebuild Region-internal multi-cluster monitoring aggregation outside KubeSphere global monitoring in phase 1
- no namespace-level quota display until Region metrics provide namespace-level quota identity

## 9. Required Phase-1 Pages And Views

Phase-1 must support at least:

- Region overview
- CPU top 10
- memory top 10
- cluster physical resource monitoring
- etcd monitoring
- API server monitoring
- scheduler monitoring
- resource usage ranking
- cluster list
- cluster node summary
- workspace or enterprise-space resource usage
- namespace or project level resource usage summary

Deferred / TBD for phase 1:

- compute node summary (definition and detection rule unresolved; no GPU/AI node labels observed)

## 10. Why This Architecture Was Chosen

This design was chosen because it provides a practical balance:

- it reduces invasive changes to the existing Region monitoring path
- it reuses the existing KubeSphere Region global monitoring unified query capability instead of rebuilding Region-internal aggregation
- it avoids Global needing to query many Regions synchronously for every page
- it keeps Global focused on summary visibility and global monitoring entry points
- it limits storage scope in Global to the metrics required by phase 1

## 11. Risks and Mitigations

### Risk 1: Metric Definition Mismatch

If Global Relay recording rules and Global page semantics are not aligned, results will be inconsistent.

Mitigation:

- define a strict phase-1 metric contract before implementation
- validate all summary definitions against Region global monitoring query results

### Risk 2: High Label Cardinality

If Global Relay exposes overly detailed labels, Global Prometheus storage and query costs will increase rapidly.

Mitigation:

- expose only summary metrics
- limit labels to stable business dimensions

### Risk 3: Relay Query Pressure On Region Monitoring

If Global Relay runs too many expensive rules, Region-local monitoring may be impacted.

Mitigation:

- use fixed recording rules with bounded scope
- use preconfigured PromQL templates
- rely on Ruler evaluation intervals and caching where possible

### Risk 4: Stale Dashboards

Mitigation:

- track freshness and health metrics
- surface stale-data state in Global UI

### Risk 5: Remote Write Resource Pressure

Remote Write adds sender overhead and increases memory usage on the sending side.

Mitigation:

- send only `global_*` summary metrics
- use write relabeling on the receiver to ensure only summary metrics are stored
- keep retention and cardinality tightly controlled in Global

## 12. Key Implementation Notes

When continuing this project, assume the following decisions are already made:

- push-based summary architecture is selected
- Global Relay is required for each Region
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
