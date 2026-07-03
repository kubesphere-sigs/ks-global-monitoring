# Region Adapter Specification

## 1. Purpose

This document is the consolidated implementation specification for the Region Adapter in phase 1.

It combines the previous module-design and metric-contract documents into one place so that implementation can proceed without switching between multiple files.

## 2. Runtime Role

The Region Adapter is a Region-side component that:

- reads pre-aggregated monitoring metrics from the Region unified monitoring query layer
- converts them into the Global metric contract
- exposes them as Prometheus metrics
- reports its own health and collection status

The recommended implementation is:

- for multi-cluster Regions, KubeSphere global monitoring acts as the required Region-level query layer
- Host-side Region monitoring is treated primarily as a unified query frontend
- a lightweight Go adapter queries fixed validated PromQL expressions from the unified query layer and exposes the final summary metrics on `/metrics`
- existing Region Vector Aggregator scrapes the adapter and remote_writes summary metrics to Global Prometheus through plugin-provided Secret configuration

## 3. Design Goals

- reuse existing Region monitoring as much as possible
- reuse KubeSphere Region global monitoring as the default data source for multi-cluster Regions
- keep adapter logic thin
- avoid recalculating raw metrics in Go when PromQL can already do it
- isolate Global integration logic from Prometheus configuration
- make future metric additions low-risk

## 4. Non-Goals

- not a replacement for Region monitoring stack
- not a full raw metrics exporter
- not a generic observability pipeline
- not a long-term storage system

## 5. Runtime Position

```text
Region Monitoring Stack
  -> Region Global Monitoring query layer
  -> Region Adapter queries fixed validated PromQL expressions from the unified query layer
  -> Region Adapter exposes final /metrics
  -> Existing Region Vector Aggregator scrapes adapter metrics
  -> Existing Region Vector Aggregator remote_writes to Global Prometheus
```

## 6. High-Level Module Layout

Recommended modules:

1. `config`
2. `prometheus_client`
3. `collector`
4. `transformer`
5. `exporter`
6. `scheduler`
7. `self_metrics`
8. `health`

## 7. Module Responsibilities

### 7.1 config

Responsibilities:

- load Region identity
- load query list or metric group definitions
- load collection interval and timeout settings
- load adapter listener settings
- optionally load Vector Aggregator integration hints

Suggested config fields:

- `region`
- `query_backend_type`
- `prometheus_base_url`
- `query_timeout`
- `collect_interval`
- `listen_address`
- `metrics_path`
- `metric_groups`

### 7.2 prometheus_client

Responsibilities:

- call the Region unified monitoring query API
- query precomputed `global_*` metrics where available
- query validated fixed expressions where rules are not the best phase-1 fit
- support instant query for current snapshots
- optionally support range query if future requirements need it

Recommended API surface:

- `Query(ctx, expr string) ([]Sample, error)`
- `QueryMetricGroup(ctx, group MetricGroup) ([]Sample, error)`

The client should not embed business logic beyond API invocation and basic response parsing.

Phase-1 backend rule:

- for multi-cluster Regions, the backend must be KubeSphere global monitoring
- direct per-member Prometheus querying is not a supported phase-1 architecture

### 7.3 collector

Responsibilities:

- define which metric groups are collected in one cycle
- call Prometheus client for each required metric group
- group results by page-oriented domain
- enforce collection ordering if needed

Suggested metric groups:

- `platform_overview`
- `cluster_resources`
- `node_summary`
- `compute_node_summary`
- `control_plane`
- `workspace_usage`
- `namespace_usage`
- `resource_listing`
- `adapter_status`

### 7.4 transformer

Responsibilities:

- normalize Prometheus samples into the Global metric contract
- validate required labels
- inject static Region metadata if missing
- filter unexpected or high-cardinality labels
- map internal query names to final metric names if needed

Transformation rules:

- keep metric names stable
- ensure all required labels are present
- drop unsupported dimensions
- reject malformed records rather than exposing ambiguous data

Phase-1 label normalization notes:

- `region` must be injected by the adapter from configuration because Region unified monitoring query results do not provide a `region` label
- `cluster` is preserved from the source query result as the only Region-internal topology dimension for phase 1

### 7.5 exporter

Responsibilities:

- expose transformed metrics on `/metrics`
- keep the latest successfully collected snapshot in memory
- export adapter self metrics together with summary metrics
- ensure metrics are safe for Prometheus scraping

Recommended behavior:

- only publish the latest valid collection result
- preserve previous valid values if a single collection cycle fails
- expose collection freshness so stale data can be detected

Export model:

- use Prometheus exposition format
- let existing Region Vector Aggregator scrape the adapter
- let existing Region Vector Aggregator handle Remote Write to Global

### 7.6 scheduler

Responsibilities:

- run collection cycles periodically
- avoid overlapping runs
- support jitter to avoid synchronized bursts across Regions

Recommended cycle:

- `30s` to `60s`

Recommended protections:

- single-flight execution per adapter instance
- per-cycle timeout
- cycle duration self-metrics

### 7.7 self_metrics

Responsibilities:

- expose adapter operational metrics on `/metrics`
- help troubleshoot adapter health and performance

Minimum self metrics:

- `global_region_adapter_up`
- `global_region_adapter_last_collect_timestamp_seconds`
- `global_region_adapter_last_successful_collect_timestamp_seconds`
- `global_region_adapter_collection_duration_seconds`
- `global_region_adapter_query_failure_total`
- `global_region_adapter_exported_series_total`

### 7.8 health

Responsibilities:

- expose `/healthz`
- expose `/readyz`
- reflect whether configuration is loaded, Prometheus is reachable, and last successful collection is within freshness threshold

Suggested health semantics:

- healthy: configuration loaded and recent successful cycle exists
- degraded: config loaded but recent collection failed
- unhealthy: cannot initialize or cannot reach Region monitoring for sustained time

For phase 1, inability to reach the Region global monitoring query layer in a multi-cluster Region should be treated as an adapter dependency failure.

## 8. Execution Flow

One adapter cycle should be:

1. scheduler starts a cycle
2. collector queries configured metric groups
3. transformer validates and normalizes samples
4. exporter updates the in-memory metrics snapshot
5. self metrics are updated
6. health state is refreshed

## 9. Why Go Adapter Is Still Needed

Prometheus CR resources alone can calculate summary metrics, but they are weak at:

- adapter operational health
- result normalization
- stable summary exposition
- future metric contract changes

In addition, for multi-cluster Regions the adapter should rely on KubeSphere global monitoring as the Region aggregation source instead of rebuilding aggregation by querying every member cluster independently.

Therefore, the adapter should remain a small Go service even if metric computation is primarily implemented through fixed PromQL queries.

## 10. What Should Be Implemented In Go Adapter

The default phase-1 implementation should keep metric production in the Adapter through fixed PromQL queries plus normalization and exposition logic.

### Put In Go Adapter

- query orchestration
- fixed PromQL expression execution
- validation
- label normalization
- in-memory summary exposition
- adapter self-metrics
- health endpoints

## 11. Error Handling Strategy

Failures should be classified into:

- query failure
- transform failure
- export update failure

Recommended behavior:

- query failure: fail current group, mark cycle degraded
- transform failure: drop invalid records, count them, fail cycle if threshold exceeded
- export update failure: keep last valid snapshot and mark freshness degradation

## 12. Deployment Recommendation

Recommended deployment shape:

- one adapter deployment per Region
- one replica in phase 1 unless HA is required
- separate configuration per Region
- per-metric-group configuration that points to fixed query expressions
- a Secret for existing Vector Aggregator to load scrape and Remote Write configuration
- adapter service exposure for existing Vector Aggregator scraping

Phase-1 prerequisite:

- for multi-cluster Regions, enable KubeSphere global monitoring before deploying the adapter

Recommended runtime properties:

- low CPU and memory footprint
- stateless process
- no long-term local storage

### 12.1 Vector Aggregator DNS Resolution

The plugin-provided Secret that extends the existing Vector Aggregator must
declare a `prometheus_remote_write` sink pointing at Global Prometheus. In the
validated deployment environment we observed that Vector fails to resolve both
Kubernetes Service endpoints and literal IP endpoints when the Vector pod's
`/etc/resolv.conf` contains the default `options ndots:5`.

Root cause: Vector's HTTP client (Rust reqwest/hyper) applies the search-domain
logic from `resolv.conf` to host names that contain fewer than five dots. This
causes names such as
`global-monitoring-prometheus.kubesphere-logging-system.svc` and even numeric
IPs such as `172.31.17.28` to be expanded with the Pod search domains. The
resulting NXDOMAIN failures appear in Vector logs as:

```text
error trying to connect: dns error: failed to lookup address information: Name or service not known
```

Recommended fixes (choose one per environment):

- Patch the Vector Aggregator StatefulSet/DaemonSet `dnsConfig` to use
  `options ndots: 2` (or `1`) and restart the pods.
- Use a fully qualified domain name ending with a trailing dot for Service
  endpoints, e.g. `global-monitoring-prometheus.kubesphere-logging-system.svc.cluster.local.`.
- For cross-cluster NodePort or load-balancer endpoints that must use an IP,
  lower `ndots` is the only reliable fix because trailing dots are not valid
  for IP addresses.

This DNS behavior must be accounted for in the Region Adapter plugin packaging
and deployment validation steps.

## 13. Security Considerations

- do not embed secrets directly in code
- use TLS for Vector Aggregator sender to Global Prometheus communication
- restrict what metrics are exposed
- avoid leaking user or tenant sensitive identifiers beyond required labels

## 14. Common Labels

All metrics should use a controlled label set.

Required common labels:

- `region`
- `cluster`

Optional labels depending on metric scope:

- `workspace`
- `namespace`
- `component`
- `node_role`
- `resource_type`
- `rank_type`

Rules:

- use stable names, not display aliases
- do not use pod UID, container ID, request ID, or other high-cardinality labels

## 15. Adapter Self Metrics

These metrics are required for data validity and troubleshooting.

- `global_region_adapter_up`
  - type: gauge
  - meaning: adapter process health
  - labels: `region`

- `global_region_adapter_last_collect_timestamp_seconds`
  - type: gauge
  - meaning: unix timestamp of the last collection attempt
  - labels: `region`

- `global_region_adapter_last_successful_collect_timestamp_seconds`
  - type: gauge
  - meaning: unix timestamp of the last successful collection
  - labels: `region`

- `global_region_adapter_query_failure_total`
  - type: counter
  - meaning: total query failures
  - labels: `region`

- `global_region_adapter_exported_series_total`
  - type: gauge
  - meaning: total series currently exposed by the adapter
  - labels: `region`

## 16. Summary Metric Contract

### 16.1 Region-Level Metrics

Required for Region overview and global overview pages.

- `global_region_cpu_usage_cores`
- `global_region_cpu_requests_cores`
- `global_region_cpu_limits_cores`
- `global_region_cpu_capacity_cores`
- `global_region_memory_usage_bytes`
- `global_region_memory_requests_bytes`
- `global_region_memory_limits_bytes`
- `global_region_memory_capacity_bytes`
- `global_region_storage_usage_bytes`
- `global_region_storage_capacity_bytes`
- `global_region_node_total`
- `global_region_node_ready_total`
- `global_region_cluster_total`

Minimum labels:

- `region`

### 16.2 Cluster-Level Metrics

Required for cluster list, resource ranking, and cross-Region aggregation.

- `global_cluster_cpu_usage_cores`
- `global_cluster_cpu_requests_cores`
- `global_cluster_cpu_limits_cores`
- `global_cluster_cpu_capacity_cores`
- `global_cluster_memory_usage_bytes`
- `global_cluster_memory_requests_bytes`
- `global_cluster_memory_limits_bytes`
- `global_cluster_memory_capacity_bytes`
- `global_cluster_storage_usage_bytes`
- `global_cluster_storage_capacity_bytes`
- `global_cluster_node_total`
- `global_cluster_node_ready_total`
- `global_cluster_pod_total`
- `global_cluster_running_pod_total`
- `global_cluster_workload_total`

Minimum labels:

- `region`
- `cluster`

### 16.4 Node-Level Metrics

Required for cluster node and compute node views.

- `global_node_cpu_usage_cores`
- `global_node_cpu_allocatable_cores`
- `global_node_memory_usage_bytes`
- `global_node_memory_allocatable_bytes`
- `global_node_pod_total`
- `global_node_pod_capacity`
- `global_node_ready`

Minimum labels:

- `region`
- `cluster`
- `node`

Recommended labels:

- `node_role`
  - values such as `worker`, `control-plane`, `compute`

### 16.5 Compute Node Metrics

State for phase 1: **TBD / deferred**.

No GPU or AI-specific node labels were observed in the validated environment, and the exact business meaning of "compute node" is still unresolved. Therefore `global_compute_*` metrics are out of scope for phase 1 unless requirements change.

If "compute node" is later confirmed to refer to GPU or AI compute nodes, the adapter should expose:

- `global_compute_node_total`
- `global_compute_node_ready_total`
- `global_compute_gpu_total`
- `global_compute_gpu_allocatable`
- `global_compute_gpu_used`

Minimum labels:

- `region`
- `cluster`

### 16.6 Alert Current Metrics

Required only for current alert classification views. The adapter emits a
Global-compatible copy of Prometheus `ALERTS`; it does not represent
Alertmanager state, alert rules, silences, acknowledgements, notifications, or
alert history.

- `global_alerts`

Minimum labels:

- `fleet`
- `severity`
- `alertstate`

Rules:

- only `ALERTS{alertstate=~"pending|firing",severity!=""}` is copied
- all non-empty source alert labels are preserved, including high-cardinality
  labels such as `alertname`, `rule_id`, `rule_group`, `pod`, `container`,
  `uid`, `instance`, and `job`
- `severity` and `alertstate` values are preserved from the source alerts;
  `critical/error/warning/info` map to `紧急/重要/警告/提醒` in the product UI

### 16.7 Control Plane Metrics

Required by the phase-1 monitoring tabs.

#### etcd

- `global_etcd_up`
- `global_etcd_has_leader`
- `global_etcd_backend_commit_duration_seconds_p99`
- `global_etcd_request_failures_total`

Minimum labels:

- `region`
- `cluster`
- `component="etcd"`

#### API Server

- `global_apiserver_request_qps`
- `global_apiserver_request_duration_seconds_p99`
- `global_apiserver_request_errors_total`

Minimum labels:

- `region`
- `cluster`
- `component="apiserver"`

#### Scheduler

- `global_scheduler_schedule_attempts_total`
- `global_scheduler_e2e_scheduling_duration_seconds_p99`
- `global_scheduler_schedule_failures_total`

Minimum labels:

- `region`
- `cluster`
- `component="scheduler"`

### 16.8 Workspace-Level Metrics

Required because phase-1 includes workspace or enterprise-space resource usage views.

- `global_workspace_cpu_used_cores`
- `global_workspace_memory_used_bytes`
- `global_workspace_pvc_requested_bytes`
- `global_workspace_pvc_used_bytes`
- `global_workspace_pod_total`
- `global_workspace_running_pod_total`
- `global_workspace_workload_total`
- `global_workspace_namespace_total`
- `global_workspace_pvc_total`
- `global_workspace_resourcequota_hard`
- `global_workspace_resourcequota_used`

Minimum labels:

- `region`
- `workspace`

Optional if workspace spans multiple clusters:

- `cluster`

Additional label for workspace quota metrics:

- `resource`

### 16.9 Namespace or Project-Level Metrics

Required because phase-1 includes namespace management, project permissions, and resource usage views.

- `global_namespace_cpu_used_cores`
- `global_namespace_memory_used_bytes`
- `global_namespace_pvc_requested_bytes`
- `global_namespace_pvc_used_bytes`
- `global_namespace_pod_total`
- `global_namespace_running_pod_total`
- `global_namespace_workload_total`

Minimum labels:

- `region`
- `workspace`
- `namespace`

Optional labels:

- `cluster`

### 16.10 Ranking Metrics

Phase-1 explicitly requires CPU and memory top 10 and resource usage ranking.

The adapter can satisfy this in one of two ways:

#### Option A: Expose Base Metrics Only

Expose cluster, workspace, and namespace usage metrics. Global computes top-N using PromQL.

This is the preferred option because:

- metric semantics stay clean
- ranking remains query-time and flexible

#### Option B: Expose Precomputed Ranking Candidates

If query performance becomes a problem, the adapter can also expose:

- `global_rank_candidate_cpu_usage`
- `global_rank_candidate_memory_usage`

Labels:

- `region`
- `cluster`
- `workspace`
- `namespace`
- `rank_type`

Phase-1 recommendation:

- start with Option A

## 17. Minimum Required Dataset

If the team needs a strict minimum set to start implementation, the adapter must at least provide:

### Platform Monitoring Minimum

- Region CPU and memory usage/capacity
- cluster CPU and memory usage/capacity
- cluster node totals and ready totals
- cluster pod totals and running pod totals
- node CPU and memory usage
- etcd summary metrics
- API Server summary metrics
- scheduler summary metrics
- adapter status metrics

### Business Resource Minimum

- workspace CPU, memory, PVC requested/used
- workspace pod count
- workspace pod OOMKilled count
- workspace workload count
- namespace CPU, memory, PVC requested/used
- namespace pod count
- namespace workload count

## 18. Data That Should Not Be Exposed In Phase 1

Do not expose:

- per-pod raw resource time series (CPU, memory) — use aggregate pod count and workload counts instead
- per-container raw time series
- full workload raw resource time series
- business application custom metrics
- logs, traces, and events as monitoring metrics
- alert rules, silences, acknowledgements, notifications, or alert history
- namespace-level hard quota metrics without stable namespace identity

The resource listing group (`global_namespace_info`, `global_pod_info`, `global_pod_phase`,
`global_pod_qos_class`, `global_pod_restart_count`, `global_deployment_info`, `global_statefulset_info`,
`global_daemonset_info`, `global_job_info`, `global_cronjob_info`, `global_pvc_info`,
`global_service_info`, `global_ingress_info`) is permitted. These are info-metrics
(value=1 or status-value) carrying identity and status labels, not raw resource time
series. They enable Global namespace, pod, workload, and object-count views without
exposing per-pod resource consumption. `global_pod_restart_count` must carry
`workspace` via the namespace workspace mapping so workspace-level platform
metrics can aggregate restart counts without ambiguous ownership.

The alert summary group (`global_alerts`) is permitted. It exposes current
Prometheus `ALERTS` samples with all source alert labels so the Global API can
derive classification counts at query time.

## 19. Phase-1 Implementation Sequence

1. define final `global_*` summary metric names
2. ensure KubeSphere global monitoring is enabled for multi-cluster Regions
3. implement thin Go adapter query and exposition loop
4. validate adapter `/metrics` output in Region
5. provide Vector Aggregator Secret configuration for scrape and Remote Write
6. implement Global Prometheus receiver and API queries

## 20. Final Recommendation

The best phase-1 implementation is not pure Prometheus CR and not heavy custom code. It is:

- a thin Go Region Adapter for collection, normalization, and exposition
- Adapter-side fixed validated PromQL queries against the Region unified query layer
- existing Vector Aggregator for scrape and Remote Write delivery

This keeps the Region dependency surface simple and keeps integration where an application service is more appropriate.

## 21. Completion Criteria

This section defines what counts as "done" for the Region Adapter module. Every criterion must be verifiable. An item is complete only when the corresponding test or check passes in the target environment.

### 21.1 Go Program — Functional Requirements

All of the following must work in a running adapter instance:

- [ ] Config loading reads region identity, query backend URL, collection interval, and listen address from configuration file or environment
- [ ] Prometheus client successfully queries the Region unified monitoring query layer using fixed PromQL expressions
- [ ] Collector executes all configured phase-1 metric groups in each collection cycle
- [ ] Transformer normalizes labels correctly: injects `region` from config and drops high-cardinality labels for resource metrics; `global_alerts` preserves source alert labels
- [ ] Exporter exposes `/metrics` with valid Prometheus exposition format and correct `global_*` metric names
- [ ] Resource listing group produces `global_namespace_info`, `global_pod_info`, `global_pod_phase`, `global_pod_qos_class`, `global_pod_restart_count`, `global_deployment_info`, `global_statefulset_info`, `global_daemonset_info`, `global_job_info`, `global_cronjob_info`, `global_pvc_info`, `global_service_info`, and `global_ingress_info` metrics with correct identity labels
- [ ] Alert summary group produces `global_alerts` with `severity`, `alertstate`, and all non-empty source alert labels
- [ ] Scheduler runs periodic collection cycles with single-flight protection (no overlapping cycles)
- [ ] Self-metrics are present and semantically correct on `/metrics`
- [ ] `/healthz` and `/readyz` endpoints respond with the correct HTTP status and body

### 21.2 Go Program — Testing

- [ ] Unit tests for config loading (valid config, missing fields, invalid values)
- [ ] Unit tests for query response parsing (valid Prometheus response, empty response, error response)
- [ ] Unit tests for label transformation and normalization (correct injection, fallback behavior, invalid label rejection)
- [ ] Unit tests for metric group collection (group execution, partial failure handling)
- [ ] Integration test: `/metrics` returns valid Prometheus exposition format that Prometheus can scrape
- [ ] Integration test: `/healthz` returns healthy state; `/readyz` returns ready state

### 21.3 Plugin Packaging

- [ ] Plugin directory structure matches existing KubeSphere extension patterns from the reference repositories
- [ ] Plugin includes Secret configuration that extends Vector Aggregator to scrape the adapter `/metrics` endpoint
- [ ] Plugin includes Secret configuration that extends Vector Aggregator to remote_write summary metrics to Global Prometheus
- [ ] Plugin can be deployed to a Region and the existing Vector Aggregator successfully discovers and scrapes the adapter

### 21.4 Verification in Target Environment

- [ ] Adapter starts and runs without error given valid configuration
- [ ] After one collection cycle, `/metrics` contains non-empty `global_*` metrics with correct labels
- [ ] After adapter restart, self-metrics reset and collection resumes correctly
- [ ] When Region unified monitoring is unavailable, adapter reports degraded health state
- [ ] Adapter CPU/memory footprint is within expected range (low-resource, stateless process)
