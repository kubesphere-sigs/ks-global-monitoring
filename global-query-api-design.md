# Global Query API Design

## 1. Purpose

This document defines the phase-1 Global monitoring API design.

In the selected architecture:

- Global does not provide a custom metrics ingest API for Region adapters.
- Region adapters expose Prometheus metrics.
- Region Prometheus or Prometheus Agent scrapes adapter metrics and remote_writes them to Global Prometheus.
- Global API Server provides only query-oriented product APIs for the frontend.

## 2. Scope

This API layer is responsible for:

- frontend-facing monitoring APIs
- permission filtering
- PromQL execution through Global Prometheus
- lightweight response aggregation and shaping
- exposing freshness and status views

This API layer is not responsible for:

- receiving custom Region metric payloads
- writing arbitrary samples into Prometheus
- replacing Prometheus query semantics for internal operations

## 3. Upstream Dependencies

The Global API Server depends on:

- Global Prometheus as the summary metrics store
- Region adapters producing `global_*` summary metrics
- Region Prometheus or Prometheus Agent delivering those metrics through Remote Write

For phase 1:

- multi-cluster Regions must enable KubeSphere global monitoring
- Region adapters must read from the Region unified monitoring query layer

## 4. Design Principles

- frontend never queries Prometheus directly
- APIs are page-oriented, not PromQL passthrough
- keep response models stable even if PromQL changes later
- centralize permission filtering in the API server
- surface freshness and dependency status explicitly

## 5. API Groups

Recommended route prefix:

- `/kapis/global-monitoring/v1alpha1`

Recommended API groups:

- regions
- overview
- zones
- clusters
- nodes
- control-plane
- rankings
- workspaces
- namespaces
- status

## 6. Common Query Parameters

Common parameters:

- `region`
- `zone`
- `cluster`
- `workspace`
- `namespace`
- `time_range`
- `step`

Recommended time ranges for phase 1:

- `1h`
- `6h`
- `24h`

Recommended default step:

- `5m`

## 7. Authentication and Authorization

The Global API Server should:

- authenticate the current user using existing Global auth
- filter Regions by user visibility
- filter workspace and namespace results based on role bindings
- never return hidden Regions as empty data silently

Recommended behavior:

- if the user has no access, return a permission-aware response
- if the Region exists but monitoring is unavailable, return a status-aware response

## 8. API Endpoints

### 8.1 List Visible Regions

`GET /kapis/global-monitoring/v1alpha1/regions`

Purpose:

- return Regions visible to the current user
- include monitoring freshness and health summary

Response fields:

- `name`
- `displayName`
- `connected`
- `monitoringEnabled`
- `adapterUp`
- `lastDataTimestamp`
- `freshnessSeconds`
- `status`

### 8.2 Region Overview

`GET /kapis/global-monitoring/v1alpha1/regions/{region}/overview`

Purpose:

- power the Region overview cards and charts

Minimum response fields:

- `cpuUsageCores`
- `cpuCapacityCores`
- `memoryUsageBytes`
- `memoryCapacityBytes`
- `storageUsageBytes`
- `storageCapacityBytes`
- `nodeTotal`
- `nodeReadyTotal`
- `clusterTotal`
- `podTotal`
- `runningPodTotal`
- `updatedAt`

Optional chart sections:

- `cpuTrend`
- `memoryTrend`

### 8.3 Zone Resource Overview

`GET /kapis/global-monitoring/v1alpha1/regions/{region}/zones`

Purpose:

- return all Zone summaries in one Region

Per-item fields:

- `zone`
- `cpuUsageCores`
- `cpuCapacityCores`
- `memoryUsageBytes`
- `memoryCapacityBytes`
- `storageUsageBytes`
- `storageCapacityBytes`
- `nodeTotal`
- `nodeReadyTotal`
- `clusterTotal`
- `updatedAt`

### 8.4 Cluster List

`GET /kapis/global-monitoring/v1alpha1/regions/{region}/clusters`

Purpose:

- support cluster list and cluster usage pages

Per-item fields:

- `cluster`
- `zone`
- `status`
- `cpuUsageCores`
- `cpuCapacityCores`
- `memoryUsageBytes`
- `memoryCapacityBytes`
- `nodeTotal`
- `nodeReadyTotal`
- `podTotal`
- `runningPodTotal`
- `workloadTotal`
- `updatedAt`

### 8.5 Cluster Nodes

`GET /kapis/global-monitoring/v1alpha1/regions/{region}/clusters/{cluster}/nodes`

Purpose:

- support node summary and compute node pages

Per-item fields:

- `node`
- `zone`
- `nodeRole`
- `ready`
- `cpuUsageCores`
- `cpuAllocatableCores`
- `memoryUsageBytes`
- `memoryAllocatableBytes`
- `podTotal`
- `podCapacity`
- `updatedAt`

### 8.6 Control Plane Overview

`GET /kapis/global-monitoring/v1alpha1/regions/{region}/control-plane`

Purpose:

- support the etcd, API server, and scheduler tabs

Response sections:

- `etcd`
- `apiserver`
- `scheduler`

Minimum etcd fields:

- `up`
- `hasLeader`
- `commitLatencyP99`
- `requestFailuresTotal`

Minimum API server fields:

- `requestQPS`
- `requestLatencyP99`
- `requestErrorsTotal`

Minimum scheduler fields:

- `scheduleAttemptsTotal`
- `scheduleLatencyP99`
- `scheduleFailuresTotal`

### 8.7 Rankings

`GET /kapis/global-monitoring/v1alpha1/rankings`

Required query params:

- `metric`
- `scope`

Recommended metric values:

- `cpu`
- `memory`

Recommended scope values:

- `cluster`
- `workspace`
- `namespace`

Optional params:

- `region`
- `limit`

Response fields:

- `scope`
- `metric`
- `items`

Per-item fields:

- `name`
- `region`
- `zone`
- `value`
- `unit`

### 8.8 Workspace Usage

`GET /kapis/global-monitoring/v1alpha1/workspaces/{workspace}/usage`

Purpose:

- support workspace overview and usage views

Minimum response fields:

- `cpuUsedCores`
- `memoryUsedBytes`
- `storageUsedBytes`
- `podTotal`
- `runningPodTotal`
- `workloadTotal`
- `namespaceTotal`
- `updatedAt`

### 8.9 Namespace Usage

`GET /kapis/global-monitoring/v1alpha1/namespaces/{namespace}/usage`

Required query params:

- `workspace`
- `region`

Purpose:

- support namespace usage views

Minimum response fields:

- `cpuUsedCores`
- `memoryUsedBytes`
- `storageUsedBytes`
- `podTotal`
- `runningPodTotal`
- `workloadTotal`
- `updatedAt`

### 8.10 Monitoring Status

`GET /kapis/global-monitoring/v1alpha1/status`

Purpose:

- expose system-wide dependency health

Response fields:

- `globalPrometheusReady`
- `regions`
- `staleRegions`
- `failingRegions`
- `timestamp`

## 9. Response Status Model

Recommended logical statuses:

- `healthy`
- `disconnected`
- `monitoring_not_enabled`
- `adapter_failure`
- `data_delayed`
- `no_permission`

Each major endpoint should include:

- `status`
- `message`
- `updatedAt`

## 10. Query Strategy

Use PromQL against Global Prometheus for:

- overview cards
- trends
- rankings
- control plane summaries
- workspace and namespace usage

Recommended approach:

- use recording rules for commonly repeated expressions
- use instant queries for current cards
- use range queries for trends
- keep label filtering explicit

## 11. API-to-Metric Mapping Strategy

Examples:

- Region overview reads from `global_region_*`
- Zone pages read from `global_zone_*`
- Cluster pages read from `global_cluster_*`
- Node pages read from `global_node_*`
- Control plane pages read from `global_etcd_*`, `global_apiserver_*`, `global_scheduler_*`
- Workspace pages read from `global_workspace_*`
- Namespace pages read from `global_namespace_*`

## 12. Error Handling

Distinguish between:

- Region not visible to user
- Region monitoring not enabled
- Region adapter data not fresh
- Prometheus query error
- invalid query parameters

Recommended response model:

- HTTP status for transport and auth errors
- business status field for monitoring state

## 13. Phase-1 Recommendation

For phase 1, keep the API surface compact and page-oriented. Do not add a custom metrics ingest API to Global API Server. Let Global Prometheus remain the only metrics receiver, and keep Global API Server focused on authorization, PromQL-based querying, and response shaping. Hard quota fields are out of scope for the phase-1 monitoring API.
