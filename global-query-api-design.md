# Global Query API Design

## 1. Purpose

This document defines the phase-1 Global monitoring API design.

In the selected architecture:

- Global does not provide a custom metrics ingest API for Region adapters.
- Region adapters expose Prometheus metrics.
- Existing Region Vector Aggregator scrapes adapter metrics and remote_writes them to Global Prometheus.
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
- existing Region Vector Aggregator delivering those metrics through Remote Write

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
- `namespaceTotal`
- `podTotal`
- `runningPodTotal`
- `deploymentTotal`
- `statefulSetTotal`
- `daemonSetTotal`
- `jobTotal`
- `cronJobTotal`
- `pvcTotal`
- `serviceTotal`
- `routeTotal` — phase-1 may back this with Kubernetes Ingress object counts until a different application-route source is defined
- `podPhases` — map of current pod phase counts, e.g. `{"Running": 85, "Pending": 5, "Failed": 3}`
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
- `podPhases` — per-cluster current pod phase counts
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
- `podPhases` — workspace-level current pod phase counts
- `workloadTotal`
- `namespaceTotal`
- `updatedAt`

### 8.8.1 Workspace Cluster Usage

`GET /kapis/global-monitoring/v1alpha1/workspaces/{workspace}/clusters`

Purpose:

- support the PDF requirement to show workspace resource usage broken down by cluster
- powers cards/tables that display "per-cluster quota/usage" for a workspace

Optional query params:

- `region` — filter by region

Per-item fields:

- `region`
- `zone`
- `cluster`
- `cpuUsedCores`
- `memoryUsedBytes`
- `storageUsedBytes`
- `podTotal`
- `runningPodTotal`
- `podPhases` — per-cluster current pod phase counts within the workspace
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
- `podPhases` — namespace-level current pod phase counts
- `workloadTotal`
- `updatedAt`

### 8.10 List Namespaces

`GET /kapis/global-monitoring/v1alpha1/regions/{region}/namespaces`

Optional query params:

- `workspace` — filter by workspace

Purpose:

- list all namespaces in a Region with workspace mapping

Per-item fields:

- `namespace`
- `workspace`
- `cluster`
- `zone`
- `region`
- `updatedAt`

### 8.11 List Pods

`GET /kapis/global-monitoring/v1alpha1/regions/{region}/namespaces/{namespace}/pods`

Purpose:

- list all pods in a namespace with phase and restart count

Per-item fields:

- `pod`
- `namespace`
- `node`
- `phase`
- `restartCount`
- `cluster`
- `zone`
- `region`
- `updatedAt`

### 8.12 List Deployments

`GET /kapis/global-monitoring/v1alpha1/regions/{region}/namespaces/{namespace}/deployments`

Purpose:

- list all deployments in a namespace with replica status

Per-item fields:

- `deployment`
- `namespace`
- `replicasDesired`
- `replicasAvailable`
- `replicasReady`
- `cluster`
- `zone`
- `region`
- `updatedAt`

### 8.13 List StatefulSets

`GET /kapis/global-monitoring/v1alpha1/regions/{region}/namespaces/{namespace}/statefulsets`

Purpose:

- list all statefulsets in a namespace with replica status

Per-item fields:

- `statefulset`
- `namespace`
- `replicasDesired`
- `replicasReady`
- `cluster`
- `zone`
- `region`
- `updatedAt`

### 8.14 List DaemonSets

`GET /kapis/global-monitoring/v1alpha1/regions/{region}/namespaces/{namespace}/daemonsets`

Purpose:

- list all daemonsets in a namespace with replica status

Per-item fields:

- `daemonset`
- `namespace`
- `replicasDesired`
- `replicasReady`
- `cluster`
- `zone`
- `region`
- `updatedAt`

### 8.15 List Workloads (Combined)

`GET /kapis/global-monitoring/v1alpha1/regions/{region}/namespaces/{namespace}/workloads`

Purpose:

- return a combined list of deployments, statefulsets, and daemonsets in a namespace

Per-item fields:

- `name`
- `kind`  (one of `Deployment`, `StatefulSet`, `DaemonSet`)
- `namespace`
- `cluster`
- `zone`
- `region`
- `updatedAt`

### 8.16 Monitoring Status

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

## 14. Completion Criteria — Global API Server

This section defines what counts as "done" for the Global API Server module. Every criterion must be verifiable.

### 14.1 API Implementation

All of the following endpoints must be registered and return correct responses:

- [ ] `GET /kapis/global-monitoring/v1alpha1/regions` — returns Regions visible to the current user with freshness and health summary
- [ ] `GET /kapis/global-monitoring/v1alpha1/regions/{region}/overview` — returns Region overview cards and charts
- [ ] `GET /kapis/global-monitoring/v1alpha1/regions/{region}/zones` — returns Zone summaries for a Region
- [ ] `GET /kapis/global-monitoring/v1alpha1/regions/{region}/clusters` — returns cluster list with usage
- [ ] `GET /kapis/global-monitoring/v1alpha1/regions/{region}/clusters/{cluster}/nodes` — returns node summary
- [ ] `GET /kapis/global-monitoring/v1alpha1/regions/{region}/control-plane` — returns etcd, API server, and scheduler views
- [ ] `GET /kapis/global-monitoring/v1alpha1/rankings` — returns CPU and memory rankings with scope and metric params
- [ ] `GET /kapis/global-monitoring/v1alpha1/workspaces/{workspace}/usage` — returns workspace usage summary
- [ ] `GET /kapis/global-monitoring/v1alpha1/workspaces/{workspace}/clusters` — returns workspace usage broken down by cluster
- [ ] `GET /kapis/global-monitoring/v1alpha1/namespaces/{namespace}/usage` — returns namespace usage summary (with workspace and region params)
- [ ] `GET /kapis/global-monitoring/v1alpha1/regions/{region}/namespaces` — returns namespace list with workspace mapping
- [ ] `GET /kapis/global-monitoring/v1alpha1/regions/{region}/namespaces/{namespace}/pods` — returns pod list with phase and restart count
- [ ] `GET /kapis/global-monitoring/v1alpha1/regions/{region}/namespaces/{namespace}/deployments` — returns deployment list with replica status
- [ ] `GET /kapis/global-monitoring/v1alpha1/regions/{region}/namespaces/{namespace}/statefulsets` — returns statefulset list with replica status
- [ ] `GET /kapis/global-monitoring/v1alpha1/regions/{region}/namespaces/{namespace}/daemonsets` — returns daemonset list with replica status
- [ ] `GET /kapis/global-monitoring/v1alpha1/regions/{region}/namespaces/{namespace}/workloads` — returns combined workload list
- [ ] `GET /kapis/global-monitoring/v1alpha1/status` — returns system-wide dependency health

### 14.2 Query Execution

- [ ] Each endpoint executes the correct PromQL query against Global Prometheus
- [ ] Time-range parameters (`time_range`, `step`) are forwarded correctly to PromQL range queries
- [ ] Instant queries are used for current-state cards; range queries for trends
- [ ] Response models match the field definitions in section 8

### 14.3 Authentication and Authorization

- [ ] Unauthenticated requests are rejected
- [ ] Region visibility filtering works: users only see Regions they have access to
- [ ] Workspace/namespace results are filtered by user role bindings
- [ ] Permission-aware responses are returned instead of silently empty data
- [ ] Hidden Regions are not exposed as empty data

### 14.4 Testing

- [ ] Unit tests for PromQL mapping (correct metric name to PromQL expression translation)
- [ ] Unit tests for response shaping (raw Prometheus results correctly converted to API response models)
- [ ] Unit tests for permission filtering (Region visibility, workspace/namespace scoping)
- [ ] Integration test: query data path through Global Prometheus returns expected results
- [ ] Integration test: each endpoint returns correct HTTP status for valid and invalid inputs

## 15. Completion Criteria — Global Prometheus and Helm Chart

### 15.1 Deployment

- [ ] Prometheus deployed via Helm chart included in the project
- [ ] Remote Write receiver mode is enabled
- [ ] Query endpoint is accessible from Global API Server
- [ ] Retention period is configured (7–15 days recommended for phase 1)
- [ ] Region-side Vector Remote Write configuration filters delivery to `global_*` summary metrics

### 15.2 Configuration

- [ ] Helm chart values allow configuring Global Prometheus address, retention, and storage
- [ ] Helm chart includes a Service for Global Prometheus query access
- [ ] Helm chart includes configuration for Remote Write receiver
- [ ] Global API Server deployment references the correct Prometheus query address
- [ ] Region Adapter plugin chart includes the sender-side filter that prevents non-`global_*` metrics from being remote_written to Global Prometheus

## 16. Completion Criteria — Integration Validation

These criteria validate the end-to-end data path across all components.

### 16.1 Delivery Path

- [ ] Vector Aggregator can scrape the Region Adapter `/metrics` endpoint using plugin-provided Secret configuration
- [ ] Vector Aggregator can remote_write the scraped metrics to Global Prometheus
- [ ] Global Prometheus receives and stores the remote_written `global_*` metrics
- [ ] Global API Server can query Global Prometheus and return correct results for all endpoints

### 16.2 Data Consistency

- [ ] For an equivalent time window, Region source query results and Global query results match within acceptable tolerance
- [ ] Cross-Region data appears correctly in Global queries (multiple Regions contributing distinct metric series)
- [ ] When a Region adapter goes down, that Region's data stops updating and the status endpoint reflects the failure

### 16.3 Freshness and Health

- [ ] Adapter self-metrics are visible in Global Prometheus after delivery
- [ ] Global API status endpoint reflects the correct dependency health
- [ ] Stale Regions appear with `data_delayed` or `disconnected` status
