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
