# Recording Rules Draft For Region Adapter Metrics

## 1. Purpose

This document provides a draft mapping from phase-1 Global metrics to Region-side recording rules.

It is a starting point, not a final production-ready rule file. Actual metric names in Region monitoring may differ depending on the KubeSphere and Prometheus stack version.

The goal is to identify:

- which metrics should be precomputed in Region Prometheus
- which dimensions should be preserved
- which metrics should be queried by the Region Adapter

Phase-1 prerequisite:

- for multi-cluster Regions, KubeSphere global monitoring must be enabled
- the recording rules in this document should be evaluated from the Region unified monitoring query layer, not from direct per-member fan-out logic implemented in the adapter

## 2. Rule Design Principles

- compute summaries in Region, not in Global
- depend on Region global monitoring for multi-cluster Region aggregation
- preserve only stable labels
- avoid high-cardinality outputs
- make outputs directly useful for Global phase-1 pages
- prefer base usage summaries over precomputed top-N lists

## 3. Common Label Conventions

Expected labels in recording rule outputs:

- `region`
- `zone`
- `cluster`

Optional labels:

- `workspace`
- `namespace`
- `node`
- `node_role`
- `component`

Note:

- `region` may need to be injected by relabeling or by adapter-side normalization if it is not naturally present in Region Prometheus.
- `zone` and `cluster` labels must come from the Region global monitoring query results or associated relabeling rules.

## 4. Data Source Assumption

For phase 1, this rule draft assumes:

- a Region has a unified monitoring query layer provided by KubeSphere global monitoring
- the adapter reads summary results from that unified query layer
- direct adapter-side fan-out to each member cluster Prometheus is out of scope

## 5. Region Overview Rules

### 4.1 Region CPU Usage

Metric:

- `global_region_cpu_usage_cores`

Draft rule idea:

```promql
sum by (region) (
  node_namespace_pod_container:container_cpu_usage_seconds_total:sum_irate
)
```

### 4.2 Region Memory Usage

Metric:

- `global_region_memory_usage_bytes`

Draft rule idea:

```promql
sum by (region) (
  container_memory_working_set_bytes{container!="",pod!=""}
)
```

### 4.3 Region CPU Capacity

Metric:

- `global_region_cpu_capacity_cores`

Draft rule idea:

```promql
sum by (region) (
  kube_node_status_allocatable{resource="cpu",unit="core"}
)
```

### 4.4 Region Memory Capacity

Metric:

- `global_region_memory_capacity_bytes`

Draft rule idea:

```promql
sum by (region) (
  kube_node_status_allocatable{resource="memory",unit="byte"}
)
```

### 4.5 Region Cluster Count

Metric:

- `global_region_cluster_total`

Draft rule idea:

```promql
count by (region) (
  max by (region, cluster) (kube_node_info)
)
```

## 6. Zone Resource Rules

### 5.1 Zone CPU Usage

Metric:

- `global_zone_cpu_usage_cores`

```promql
sum by (region, zone) (
  node_namespace_pod_container:container_cpu_usage_seconds_total:sum_irate
)
```

### 5.2 Zone Memory Usage

Metric:

- `global_zone_memory_usage_bytes`

```promql
sum by (region, zone) (
  container_memory_working_set_bytes{container!="",pod!=""}
)
```

### 5.3 Zone CPU Capacity

Metric:

- `global_zone_cpu_capacity_cores`

```promql
sum by (region, zone) (
  kube_node_status_allocatable{resource="cpu",unit="core"}
)
```

### 5.4 Zone Memory Capacity

Metric:

- `global_zone_memory_capacity_bytes`

```promql
sum by (region, zone) (
  kube_node_status_allocatable{resource="memory",unit="byte"}
)
```

### 5.5 Zone Node Totals

Metrics:

- `global_zone_node_total`
- `global_zone_node_ready_total`

```promql
count by (region, zone) (
  max by (region, zone, node) (kube_node_info)
)
```

```promql
sum by (region, zone) (
  max by (region, zone, node) (kube_node_status_condition{condition="Ready",status="true"})
)
```

## 7. Cluster Resource Rules

### 6.1 Cluster CPU Usage

Metric:

- `global_cluster_cpu_usage_cores`

```promql
sum by (region, zone, cluster) (
  node_namespace_pod_container:container_cpu_usage_seconds_total:sum_irate
)
```

### 6.2 Cluster Memory Usage

Metric:

- `global_cluster_memory_usage_bytes`

```promql
sum by (region, zone, cluster) (
  container_memory_working_set_bytes{container!="",pod!=""}
)
```

### 6.3 Cluster CPU Capacity

Metric:

- `global_cluster_cpu_capacity_cores`

```promql
sum by (region, zone, cluster) (
  kube_node_status_allocatable{resource="cpu",unit="core"}
)
```

### 6.4 Cluster Memory Capacity

Metric:

- `global_cluster_memory_capacity_bytes`

```promql
sum by (region, zone, cluster) (
  kube_node_status_allocatable{resource="memory",unit="byte"}
)
```

### 6.5 Cluster Node Totals

Metrics:

- `global_cluster_node_total`
- `global_cluster_node_ready_total`

```promql
count by (region, zone, cluster) (
  max by (region, zone, cluster, node) (kube_node_info)
)
```

```promql
sum by (region, zone, cluster) (
  max by (region, zone, cluster, node) (kube_node_status_condition{condition="Ready",status="true"})
)
```

### 6.6 Cluster Pod Totals

Metrics:

- `global_cluster_pod_total`
- `global_cluster_running_pod_total`

```promql
count by (region, zone, cluster) (
  max by (region, zone, cluster, namespace, pod) (kube_pod_info)
)
```

```promql
count by (region, zone, cluster) (
  max by (region, zone, cluster, namespace, pod) (kube_pod_status_phase{phase="Running"} == 1)
)
```

### 6.7 Cluster Workload Totals

Metric:

- `global_cluster_workload_total`

Draft rule idea:

```promql
sum by (region, zone, cluster) (
  count by (region, zone, cluster, namespace, workload, workload_type) (
    namespace_workload_pod:kube_pod_owner:relabel
  )
)
```

This may need adaptation depending on what workload helper metrics already exist in the Region monitoring stack.

## 8. Node Summary Rules

### 7.1 Node CPU Usage

Metric:

- `global_node_cpu_usage_cores`

```promql
sum by (region, zone, cluster, node) (
  node_cpu_seconds_total{mode!="idle"}
)
```

This may need conversion to a rate-based expression depending on the installed node exporter rule set.

### 7.2 Node Memory Usage

Metric:

- `global_node_memory_usage_bytes`

```promql
max by (region, zone, cluster, node) (
  node_memory_MemTotal_bytes - node_memory_MemAvailable_bytes
)
```

### 7.3 Node Ready

Metric:

- `global_node_ready`

```promql
max by (region, zone, cluster, node) (
  kube_node_status_condition{condition="Ready",status="true"}
)
```

## 9. Control Plane Rules

### 8.1 etcd Up

Metric:

- `global_etcd_up`

```promql
min by (region, zone, cluster, component) (
  up{job=~".*etcd.*"}
)
```

### 8.2 etcd Has Leader

Metric:

- `global_etcd_has_leader`

```promql
min by (region, zone, cluster, component) (
  etcd_server_has_leader
)
```

### 8.3 API Server QPS

Metric:

- `global_apiserver_request_qps`

```promql
sum by (region, zone, cluster, component) (
  rate(apiserver_request_total[5m])
)
```

### 8.4 API Server P99 Latency

Metric:

- `global_apiserver_request_duration_seconds_p99`

```promql
histogram_quantile(
  0.99,
  sum by (region, zone, cluster, component, le) (
    rate(apiserver_request_duration_seconds_bucket[5m])
  )
)
```

### 8.5 Scheduler Attempts

Metric:

- `global_scheduler_schedule_attempts_total`

```promql
sum by (region, zone, cluster, component) (
  rate(scheduler_schedule_attempts_total[5m])
)
```

### 8.6 Scheduler P99 Latency

Metric:

- `global_scheduler_e2e_scheduling_duration_seconds_p99`

```promql
histogram_quantile(
  0.99,
  sum by (region, zone, cluster, component, le) (
    rate(scheduler_e2e_scheduling_duration_seconds_bucket[5m])
  )
)
```

## 10. Workspace Summary Rules

These are required because phase-1 includes workspace or enterprise-space resource usage views.

Assumption:

- workspace-to-namespace relationships must be derivable from the Region global monitoring dataset or Region metadata exposed to Prometheus-compatible queries

### 9.1 Workspace CPU Used

Metric:

- `global_workspace_cpu_used_cores`

```promql
sum by (region, workspace) (
  node_namespace_pod_container:container_cpu_usage_seconds_total:sum_irate
  * on(namespace) group_left(workspace)
  kube_namespace_labels
)
```

### 9.2 Workspace Memory Used

Metric:

- `global_workspace_memory_used_bytes`

```promql
sum by (region, workspace) (
  container_memory_working_set_bytes{container!="",pod!=""}
  * on(namespace) group_left(workspace)
  kube_namespace_labels
)
```

### 9.3 Workspace Pod Total

Metric:

- `global_workspace_pod_total`

```promql
count by (region, workspace) (
  max by (region, workspace, namespace, pod) (
    kube_pod_info
    * on(namespace) group_left(workspace)
    kube_namespace_labels
  )
)
```

### 9.4 Workspace Running Pod Total

Metric:

- `global_workspace_running_pod_total`

```promql
count by (region, workspace) (
  max by (region, workspace, namespace, pod) (
    (kube_pod_status_phase{phase="Running"} == 1)
    * on(namespace) group_left(workspace)
    kube_namespace_labels
  )
)
```

### 9.5 Workspace Workload Total

Metric:

- `global_workspace_workload_total`

Draft rule idea:

```promql
count by (region, workspace) (
  max by (region, workspace, namespace, workload, workload_type) (
    namespace_workload_pod:kube_pod_owner:relabel
    * on(namespace) group_left(workspace)
    kube_namespace_labels
  )
)
```

## 11. Namespace Summary Rules

### 10.1 Namespace CPU Used

Metric:

- `global_namespace_cpu_used_cores`

```promql
sum by (region, workspace, namespace) (
  node_namespace_pod_container:container_cpu_usage_seconds_total:sum_irate
  * on(namespace) group_left(workspace)
  kube_namespace_labels
)
```

### 10.2 Namespace Memory Used

Metric:

- `global_namespace_memory_used_bytes`

```promql
sum by (region, workspace, namespace) (
  container_memory_working_set_bytes{container!="",pod!=""}
  * on(namespace) group_left(workspace)
  kube_namespace_labels
)
```

### 10.3 Namespace Pod Total

Metric:

- `global_namespace_pod_total`

```promql
count by (region, workspace, namespace) (
  max by (region, workspace, namespace, pod) (
    kube_pod_info
    * on(namespace) group_left(workspace)
    kube_namespace_labels
  )
)
```

### 10.4 Namespace Running Pod Total

Metric:

- `global_namespace_running_pod_total`

```promql
count by (region, workspace, namespace) (
  max by (region, workspace, namespace, pod) (
    (kube_pod_status_phase{phase="Running"} == 1)
    * on(namespace) group_left(workspace)
    kube_namespace_labels
  )
)
```

### 10.5 Namespace Workload Total

Metric:

- `global_namespace_workload_total`

```promql
count by (region, workspace, namespace) (
  max by (region, workspace, namespace, workload, workload_type) (
    namespace_workload_pod:kube_pod_owner:relabel
    * on(namespace) group_left(workspace)
    kube_namespace_labels
  )
)
```

## 12. Ranking Strategy

Phase-1 recommendation:

- do not precompute top-10 lists in Region rules
- instead precompute the base usage metrics needed for ranking
- let Global query Prometheus and compute top-N dynamically

This keeps the rule set simpler and more flexible.

## 13. Areas Requiring Validation In Real Cluster

Before implementation is finalized, validate the following in a real Region environment:

- that KubeSphere global monitoring exposes the required unified query behavior across host and member clusters
- whether `region`, `zone`, and `cluster` labels are already available on required series
- whether `workspace` can be derived reliably from namespace labels
- availability of helper metrics such as workload ownership relabel series
- actual names for control plane latency histograms

## 14. Final Recommendation

Use recording rules for nearly all phase-1 summary metric computation. Keep the Region Adapter thin by having it query these `global_*` rule outputs and expose them to Global through the agreed scrape and Remote Write delivery chain. Hard quota is out of scope for phase-1 monitoring implementation.
