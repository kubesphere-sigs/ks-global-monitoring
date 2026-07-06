# KubeSphere Global Monitoring

## Purpose

This repository contains the phase-1 design and implementation for KubeSphere
Global monitoring support.

This README is the entry point for the current architecture, deployment
documents, and implementation notes.

## Current Data Path

The default phase-1 path is:

```text
KubeSphere Region
  -> Global Relay
  -> remote_write
  -> Global Prometheus
  -> Global API Server
```

Global Relay is the primary Region-to-Global summary-metrics delivery path. It
evaluates fixed recording rules against the Region unified monitoring query
layer and remote_writes `global_*` summary metrics to Global Prometheus.

The older `Region Adapter + Vector Aggregator` path is retained only as an
alternative/fallback path. Do not treat it as the default implementation path
unless the requirements explicitly select the Region Adapter alternative.

## Components

Primary path:

- `deploy/global-relay/` - KubeSphere extension package for the Region-side
  Global Relay.
- `deploy/global-monitoring/` - KubeSphere extension package for Global
  Prometheus and the Global API Server.
- `global-apiserver/` - Global API Server Go service.
- `deploy/PURE_K8S_GLOBAL_MONITORING.md` - deployment guide for a pure
  Kubernetes Global cluster with KubeSphere Region clusters.

Alternative/fallback path:

- `region-adapter/` - Region Adapter Go service.
- `deploy/region-adapter/` - KubeSphere extension package for the Region
  Adapter and its Vector Aggregator integration.

## Recommended Reading Order

If you are new to this work, read the documents in this order:

1. `README.md` - this entry point
2. [global-monitoring-overview.md](global-monitoring-overview.md) - context,
   goals, non-goals, scope boundaries, and risks
3. [architecture.md](architecture.md) - component model, data flow, labels,
   freshness model, and fixed architecture decisions
4. [global-query-api-design.md](global-query-api-design.md) - Global API Server
   query API behavior and response model
5. [deploy/PURE_K8S_GLOBAL_MONITORING.md](deploy/PURE_K8S_GLOBAL_MONITORING.md)
   - pure Kubernetes Global deployment guide
6. [reference.md](reference.md) - reference repositories, platform assumptions,
   and supplementary notes

Read [region-adapter-spec.md](region-adapter-spec.md) only when working on the
Region Adapter alternative/fallback path.

## Core Decisions

These decisions are already fixed for phase 1:

- Global phase 1 only targets monitoring panels and summary views.
- Multi-cluster Regions must enable KubeSphere global monitoring.
- Global Relay is the default Region-to-Global summary-metrics delivery path.
- Global Relay is a Ruler-based recording-rule service that evaluates fixed
  PromQL against the Region unified monitoring query layer.
- Global Relay remote_writes `global_*` summary metrics directly to Global
  Prometheus.
- Region Adapter remains a supported alternative/fallback path.
- The Vector Aggregator scrape path is used only when the Region Adapter
  alternative is active.
- Global Prometheus is the only metrics receiver.
- Global API Server provides query APIs only, not custom ingest APIs.
- Global stores only summary metrics, not full raw pod or container metrics.

## Required Deployment Parameters

Do not deploy production environments by blindly accepting the chart defaults.
The following values affect data identity, write reachability, query correctness,
or installation compatibility.

### Global Monitoring

When deploying `deploy/global-monitoring/`, verify these values:

| Parameter | Required setting | Why it matters |
| --- | --- | --- |
| `prometheus.enableRemoteWriteReceiver` | Keep `true` | Global Relay writes summary metrics through Prometheus Remote Write. If this is disabled, Region data cannot reach Global Prometheus. |
| `prometheus.remoteWrite.relabelOnlyGlobal` | Keep `true` | Global Prometheus must store only `global_*` summary metrics. Disabling this can allow raw pod/container metrics into the Global plane. |
| `prometheus.service.type` | Set to the access method Regions can reach | Region-side Global Relay must be able to reach the Remote Write receiver. Use `NodePort`, `LoadBalancer`, or an internal network endpoint that is reachable from every Region. |
| `prometheus.service.nodePort` | Set when using `NodePort` | The port must be in the cluster NodePort range and must match the port used in every Relay `config.remoteWriteEndpoint`. |
| `globalApiServer.apiService.enabled` | Keep `true` for KubeSphere/Nexus Global clusters | Nexus requires the `APIService` resource to register `global-monitoring.kubesphere.io/v1alpha1` and proxy `/kapis/global-monitoring.kubesphere.io/v1alpha1/*` requests to the Global API Server. |
| `globalApiServer.config.prometheusUrl` | Set only when querying an external/custom Prometheus | The default points the API Server at the Prometheus deployed by this chart in the same namespace. Override it if Global Prometheus is external or exposed through a custom Service/DNS name. |
| `prometheus.persistence.enabled` | Set `true` for production | Without persistence, Prometheus uses ephemeral storage and loses TSDB data after Pod recreation. |
| `prometheus.persistence.storageClass` | Set when persistence is enabled and no default StorageClass is suitable | A wrong or missing StorageClass can prevent Prometheus from starting or persisting data. |

Minimal KubeSphere/Nexus Global example:

```bash
helm upgrade --install global-monitoring \
  oci://hub.kubesphere.com.cn/global-monitoring/global-monitoring \
  --version <chart-version> \
  --namespace kubesphere-monitoring-system --create-namespace \
  --set globalApiServer.apiService.enabled=true \
  --set prometheus.enableRemoteWriteReceiver=true \
  --set prometheus.remoteWrite.relabelOnlyGlobal=true \
  --set prometheus.service.type=NodePort \
  --set prometheus.service.nodePort=31789
```

Only disable `globalApiServer.apiService.enabled` for direct-access pure
Kubernetes validation environments that do not go through Nexus and do not have
the `extension.nexus.kubesphere.io/v1alpha1` `APIService` CRD installed.

If the OCI registry requires authentication, run `helm registry login
hub.kubesphere.com.cn` before installing. Use the local chart path
`deploy/global-monitoring/charts/global-monitoring` only for development,
render checks, or unreleased chart validation.

### Global Relay

When deploying `deploy/global-relay/` in each Region, set these values
explicitly:

| Parameter | Required setting | Why it matters |
| --- | --- | --- |
| `config.fleet` | Stable, globally unique Region/Fleet identity | This value is emitted as the `fleet` label on all Global Relay metrics. Empty, duplicated, or changed values make Global query results belong to the wrong logical Region. |
| `config.queryEndpoint` | Current Region unified monitoring / Whizard Gateway query endpoint | Global Relay evaluates recording rules against this endpoint. A wrong endpoint produces empty data, stale data, or data from the wrong Region. |
| `config.remoteWriteEndpoint` | Region-reachable Global Prometheus `/api/v1/write` URL | This must match the Global Monitoring Service exposure, namespace, DNS, NodePort, or LoadBalancer used by the Global cluster. A mismatch means metrics are not written to Global Prometheus. |
| `metrics.enabled` | Keep `true` unless health/freshness is intentionally disabled | Region monitoring must scrape Global Relay runtime metrics so compatibility rules can expose Region health and freshness signals. |
| `config.compatibilityMetricsRules` | Keep `true` unless Global API no longer depends on adapter-compatible health signals | These rules recreate fleet health/freshness metrics used by Global API status behavior. |
| `config.ruleGroups` | Keep the default phase-1 groups unless a page is intentionally unsupported | Removing a group removes the corresponding `global_*` metrics and can make related Global UI/API data incomplete. |

Minimal Region Relay example:

```bash
helm upgrade --install global-relay \
  deploy/global-relay/charts/global-relay \
  --namespace kubesphere-monitoring-system --create-namespace \
  --set config.fleet="region-alpha" \
  --set config.queryEndpoint="http://gateway-whizard-operated.kubesphere-monitoring-system.svc:9090" \
  --set config.remoteWriteEndpoint="http://<global-node-ip-or-lb>:31789/api/v1/write"
```

The `config.remoteWriteEndpoint` host, namespace, and port must match the
actual Global Prometheus endpoint. For example, if Global Monitoring is exposed
through `NodePort 31789`, every Region Relay must write to that NodePort. If it
uses in-cluster DNS, the namespace in the DNS name must match the namespace
where Global Monitoring is installed.

## Deployment Entry Points

- [deploy/global-relay/README.md](deploy/global-relay/README.md) - Region-side
  Global Relay extension package.
- [deploy/global-monitoring/README.md](deploy/global-monitoring/README.md) -
  Global-side KubeSphere extension package.
- [deploy/PURE_K8S_GLOBAL_MONITORING.md](deploy/PURE_K8S_GLOBAL_MONITORING.md)
  - pure Kubernetes Global deployment guide.
- [deploy/region-adapter/README.md](deploy/region-adapter/README.md) -
  Region Adapter alternative/fallback extension package.

## Document Map

### Context

- [global-monitoring-overview.md](global-monitoring-overview.md)
  - why this work exists
  - phase-1 scope boundaries
  - architecture options considered
  - goals, non-goals, risks

### Architecture

- [architecture.md](architecture.md)
  - component model and responsibilities
  - data flow end-to-end
  - aggregation and metric scope boundaries
  - push/delivery model, topology labels, freshness model
  - fixed architecture decisions

### Global Query API

- [global-query-api-design.md](global-query-api-design.md)
  - Global API Server query API surface
  - frontend-facing endpoints, response models, query behavior
  - completion criteria for Global API Server, Global Prometheus, and
    integration

### Region Alternative Path

- [region-adapter-spec.md](region-adapter-spec.md)
  - Region Adapter alternative path module split and responsibilities
  - adapter runtime behavior and execution flow
  - adapter `/metrics` contract and Vector Aggregator integration
  - completion criteria for Region Adapter fallback compatibility

### Reference

- [reference.md](reference.md)
  - reference repositories
  - existing platform assumptions
  - Prometheus design notes
  - component README pointers
  - open questions

### Scope Decisions

- [phase1-monitoring-decisions.md](phase1-monitoring-decisions.md)
  - aligns Phase-1 PDF requirements with the current monitoring project
    boundary
  - lists open decisions, recommended version splits, and next actions

### Agent Instructions

- [AGENTS.md](AGENTS.md) - agent-specific reading order and instruction
  overrides.

## Practical Rule

For any new information:

- if it changes context, goals, scope, or risks, update
  `global-monitoring-overview.md`
- if it changes system responsibilities, component model, or data flow, update
  `architecture.md`
- if it changes Global Relay or deployment behavior, update the relevant
  `deploy/global-relay/`, `deploy/global-monitoring/`, or
  `deploy/PURE_K8S_GLOBAL_MONITORING.md` documentation
- if it changes frontend/backend query behavior, update
  `global-query-api-design.md`
- if it changes the Region Adapter alternative/fallback path, update
  `region-adapter-spec.md`
- if it updates reference material, repository pointers, or supplementary
  notes, update `reference.md`
