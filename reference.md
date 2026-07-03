# Reference

This document gathers reference material that supports the design and implementation documents but is not part of the active architecture or spec.

## 1. Reference Repositories

These repositories are reference material only. They can be consulted to understand existing KubeSphere monitoring capabilities, extension structure, and plugin packaging patterns. They are not required runtime dependencies of this project.

- ordinary monitoring plugin reference:
  `/Users/zhangpeng/GolandProjects/github.com/Gentleelephant/extensions/whizard-monitoring`
- global monitoring plugin reference:
  `/Users/zhangpeng/GolandProjects/github.com/Gentleelephant/extensions/whizard-monitoring-pro`

## 2. Existing Platform Assumptions

The current platform already has Vector-based data pipeline capability.

For the selected phase-1 monitoring design:

- existing Vector Aggregator is reused as the Region-to-Global summary-metrics delivery path
- this is done by providing plugin-owned Secret configuration
- existing Vector plugins are not modified

## 3. Prometheus Design Notes

Recommended guidance for the Global Prometheus deployment:

- use only summary metrics from Region adapters
- keep retention short in phase 1, such as 7 to 15 days
- keep labels stable and low-cardinality
- avoid unbounded labels such as pod UID or container ID in Global metrics
- prefer existing Vector Aggregator Secret-based delivery rather than modifying existing monitoring plugins or implementing Remote Write inside adapter code

## 4. Component Implementation READMEs

- `region-adapter/README.md`: current Region Adapter build/run notes and package layout
- `global-apiserver/README.md`: current Global API Server build/run notes and implemented endpoints
- `vector-aggregator-prometheus-rw-test.yaml`: standalone Vector Aggregator Secret for scrape-transform-remote-write validation in the current environment

## 5. Data Freshness and Status Details

The following statuses and signals are defined in [architecture.md](architecture.md#8-data-freshness-and-status-model). See that document for the full description.

### Logical Statuses

- `healthy`
- `disconnected`
- `monitoring_not_enabled`
- `adapter_failure`
- `data_delayed`

### Observable Signals

Exposed through adapter self-metrics per [region-adapter-spec.md](region-adapter-spec.md#72-self-metrics).

## 6. Open Questions

The following technical details remain unresolved at the design level. Do not silently invent answers for these — either mark as TBD in the relevant document or ask the user.

- namespace-level quota metric source, if namespace quota is later required
- exact workspace-to-namespace mapping source
- exact compute-node or GPU-node definition
- exact Vector Aggregator Secret contract details in the target environment

## 7. Current Region Query-Layer Findings

The currently validated Region query layer provides these metrics needed by the
Global Relay path:

- `kube_pod_container_resource_requests`
- `kube_pod_container_resource_limits`
- `kubelet_volume_stats_used_bytes`
- `kube_persistentvolumeclaim_resource_requests_storage_bytes`
- `kube_node_status_capacity{resource="pods"}`
- `node:node_filesystem_used_bytes:sum`
- `node:node_filesystem_bytes_total:sum`
- `kubesphere_resourcequota_hard`
- `kubesphere_resourcequota_used`

Current phase-1 implications:

- namespace/workspace persistent storage fields should use PVC requested/used semantics
- emptyDir, hostPath, container writable layer, and other ephemeral storage are
  not included in PVC metrics; they require separate ephemeral/container
  filesystem metrics if needed later
- cluster disk fields should use node filesystem used/total semantics
- namespace ingress/egress traffic is not included in phase 1 because the
  current Region query layer does not expose a stable namespace-level traffic
  source
- workspace quota fields should use KubeSphere ResourceQuota CRD metrics; these
  metrics carry `cluster`, `workspace`, and `resource`, but not `namespace`
