# Global Relay Migration Plan

## Purpose

This document describes a compatibility-first migration path from the current
Region-side `region-adapter + vector-aggregator` path to a new
`Global Relay + remote_write` path.

The goal is strict compatibility:

- preserve all current phase-1 `global_*` business metrics
- preserve the label contract expected by Global API
- preserve Region health and freshness behavior through compatibility metrics
- avoid missing metrics during migration and cutover

This document is a proposal and migration plan. It is not yet the source of
truth for the active architecture.

## Target Data Path

```text
Region unified monitoring query layer
  -> Global Relay
  -> remote_write
  -> Global Prometheus
  -> Global API Server
```

## Compatibility Goal

The migration must be a no-gap replacement for phase-1 monitoring.

Required compatibility guarantees:

- existing Global API queries continue to find the expected `global_*` metrics
- existing metric names remain stable
- required labels remain present
- current label fallback behavior remains intact
- Region status and freshness remain observable after adapter removal

## Covered Metric Scope

The new Ruler mode must preserve the full current phase-1 metric families
defined by the existing adapter query set:

- `global_region_*`
- `global_cluster_*`
- `global_node_*`
- `global_etcd_*`
- `global_apiserver_*`
- `global_scheduler_*`
- `global_workspace_*`
- `global_namespace_*`
- `global_namespace_info`
- `global_pod_info`
- `global_pod_phase`
- `global_pod_restart_count`
- `global_deployment_*`
- `global_statefulset_*`
- `global_daemonset_*`
- `global_job_info`
- `global_cronjob_info`
- `global_pvc_info`
- `global_service_info`
- `global_ingress_info`

This includes both summary metrics and the phase-1 info or status metrics used
by list views.

## Label Compatibility Rules

The current adapter does more than evaluate PromQL. It also normalizes labels.
The Ruler-based path must preserve those rules.

Required rules:

- `region` is injected by recording-rule `labels` using a per-Region rendered
  rule file
- `cluster` is preserved from the source data
- `cluster` is the only Region-internal topology label kept for phase 1
- `node` normalization continues to use `label_replace()` where current queries
  derive node from instance
- workspace joins continue to use `kube_namespace_labels`
- no extra runtime labels such as `job`, `instance`, `endpoint`, or
  implementation-specific Ruler labels may leak into final `global_*` metrics

For info and status metrics, the existing identity labels must remain stable so
that Global namespace, pod, and workload list APIs continue to work unchanged.

## Runtime Compatibility

Adapter removal must not remove Region data-status visibility.

Required runtime compatibility behavior:

- Global Relay runtime metrics must be scraped by the Region monitoring stack
- compatibility metrics must be produced so Global can continue to determine
  Region health, freshness, and failure state
- the new path must preserve the behavior currently backed by adapter status
  signals such as up, last-success timestamp, failure count, and exported-series
  visibility

Default approach:

- recreate adapter-compatible status metrics from Ruler and runtime signals
- keep Global API behavior unchanged by preserving the query contract

## Packaging and Deployment

The new Region-side package should deploy one standalone Global Relay per
Region.

The package must include:

- Ruler Deployment and Service
- recording-rule configuration
- remote-write configuration targeting Global Prometheus
- Region identity values used for `region` injection
- scrape registration so Ruler runtime metrics enter the Region monitoring path

The Global-side contract stays unchanged:

- Global Prometheus remains the only metrics receiver
- Global API Server remains query-only
- no new custom ingest API is added

## Migration Sequence

1. Inventory the full current adapter-produced metric set and treat it as the
   compatibility baseline.
2. Convert the existing adapter PromQL in
   `region-adapter/internal/collector/groups.go` into recording rules.
3. Render rule files per Region so `region` is injected statically.
4. Add compatibility metrics for Region status and freshness.
5. Deploy Global Relay in shadow mode and write into an isolated validation
   receiver.
6. Compare adapter output and Ruler output metric by metric.
7. Fix any metric-name, label, or value-compatibility issues found during
   comparison.
8. Cut over Region by Region only after compatibility validation passes.
9. Retire the adapter and Vector-based Region delivery path after successful
   rollout.

## Validation Requirements

Validation must prove that migration does not create missing metrics or broken
labels.

Required validation:

- `promtool check rules`
- `promtool test rules`
- metric presence validation for all current phase-1 `global_*` metrics
- label equality validation against the current adapter output
- value tolerance checks for rate-based and histogram-derived metrics
- end-to-end API validation for Region overview, clusters, nodes,
  control-plane views, rankings, workspace usage, namespace usage, and resource
  list APIs

Cutover rule:

- no production switch until validation shows zero missing metric names and zero
  missing required labels for the full phase-1 dataset

## Main Risks

- label mismatch between adapter output and rule output
- missing workspace join results
- runtime freshness or failure semantics drifting after adapter removal
- evaluation timing differences for rates and quantiles
- accidental leakage of unwanted labels into final `global_*` metrics

## Decision Rule

This mode is feasible only if compatibility validation demonstrates all of the
following:

- no missing phase-1 metric families
- no missing required labels
- no Global API behavior regression
- no unexplained data freshness regression

If any of those fail, the migration is not considered a no-gap replacement and
must not replace the current default path.
