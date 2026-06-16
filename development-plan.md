# Development Plan

## 1. Purpose

This document defines the phase-1 development plan for KubeSphere Global monitoring support.

It is based on the fixed design decisions already documented in this directory and is intended to guide future implementation agents and engineers.

## 2. Phase-1 Objective

Deliver a working Global monitoring solution for KubeSphere with the following capabilities:

- Region-level summary monitoring
- Zone and cluster resource monitoring
- node and compute node views
- control plane monitoring for etcd, API server, and scheduler
- CPU and memory rankings
- workspace and namespace aggregated usage

Phase-1 implementation scope is limited to:

- used resource data
- aggregated monitoring statistics
- cross-Region summary visibility

Phase-1 implementation excludes:

- hard quota support
- logs
- traces
- alert center
- raw pod-level centralized observability

## 3. Phase-1 Deliverables

### 3.1 Region Side Deliverables

- Region Adapter Go program
- Region Adapter deployment plugin
- Vector Aggregator Secret configuration for scrape and Remote Write
- Region delivery-path validation

### 3.2 Global Side Deliverables

- Global API Server implementation
- Global Prometheus deployment
- Global Helm chart
- Global query API endpoints for phase-1 pages

### 3.3 Validation Deliverables

- end-to-end validation from Region unified monitoring query layer to Global API query results
- metric consistency checks
- operational health and freshness validation

## 4. Architecture Assumptions

The development plan assumes the following are already fixed:

- multi-cluster Regions must enable KubeSphere global monitoring
- Region Adapter depends on the Region unified monitoring query layer
- Host-side Region monitoring is treated primarily as a unified query frontend
- Region Adapter is implemented as a thin Go service
- Region Adapter exposes summary metrics through `/metrics`
- existing Region Vector Aggregator scrapes the adapter through Secret-based extension
- existing Region Vector Aggregator remote_writes summary metrics to Global Prometheus
- Global Prometheus is the only metrics receiver
- Global API Server is query-only

## 5. Workstreams

## 5.1 Workstream A: Region Adapter Implementation

Goal:

- implement the Region Adapter Go service

Main tasks:

- define adapter configuration structure
- implement Region query client against the unified monitoring query layer
- implement metric group collection
- implement sample normalization and label validation
- implement `/metrics`, `/healthz`, `/readyz`
- implement adapter self metrics
- implement collection loop and snapshot update logic

Expected outputs:

- compilable Go service
- configurable runtime behavior
- stable summary metric exposition

## 5.2 Workstream B: Region Summary Metric Definition

Goal:

- finalize the set of `global_*` metrics needed by phase 1

Main tasks:

- confirm minimum required metric contract from `region-adapter-spec.md`
- refine metric names if needed
- finalize label requirements
- decide the fixed PromQL query contract for each metric group
- remove or reject non-phase-1 fields
- align metric definitions with Global page requirements

Expected outputs:

- frozen phase-1 metric contract
- reduced ambiguity for adapter and API implementation

## 5.3 Workstream C: Region Query Contract

Goal:

- finalize Region-side fixed PromQL query definitions for summary metric computation

Main tasks:

- validate query expressions against real Region data
- ensure required labels are present
- confirm workspace and namespace aggregation behavior
- confirm control plane metric names in real clusters
- ensure query outputs are suitable for adapter normalization and exposition

Expected outputs:

- validated PromQL expressions for phase-1 summary metrics
- frozen Region-side query contract for adapter implementation

## 5.4 Workstream D: Region Plugin Packaging

Goal:

- package the Region Adapter as a deployable plugin

Main tasks:

- define deployment manifests
- define service exposure for `/metrics`
- integrate adapter deployment with Region plugin structure
- define required configuration inputs
- provide and document Vector Aggregator Secret extension configuration

Expected outputs:

- deployable Region Adapter plugin package

## 5.5 Workstream E: Global API Server

Goal:

- implement the Global query API layer

Main tasks:

- define API handlers from `global-query-api-design.md`
- implement Prometheus query client
- implement permission-aware response shaping
- implement freshness and status handling
- implement endpoint-level response models

Expected outputs:

- working Global API Server
- query APIs for phase-1 monitoring pages

## 5.6 Workstream F: Global Prometheus and Helm Chart

Goal:

- deploy Global Prometheus and Global API Server together through Helm

Main tasks:

- define Global Prometheus deployment
- enable Remote Write receiver mode
- define retention and basic runtime settings
- define Global API Server deployment
- define service and configuration wiring
- define chart values and deployment parameters

Expected outputs:

- Global Helm chart
- working deployable Global monitoring control plane

## 5.7 Workstream G: Integration and Validation

Goal:

- validate the full data path and data correctness

Main tasks:

- verify Region Adapter can query Region unified monitoring
- verify adapter `/metrics` output
- verify Region scrape path
- verify Remote Write delivery to Global Prometheus
- verify Global API queries
- compare Global results with Region-side source metrics

Expected outputs:

- validated end-to-end monitoring flow
- known issue list or sign-off report

## 6. Suggested Milestones

### Milestone 1: Design Freeze

Completion criteria:

- phase-1 metric contract reviewed
- API surface reviewed
- known out-of-scope items explicitly recorded

### Milestone 2: Region Data Production

Completion criteria:

- Region query expressions validated
- Region Adapter exposes stable `/metrics`
- required self metrics and health endpoints exist

### Milestone 3: Global Data Ingestion

Completion criteria:

- Global Prometheus receives Region summary metrics
- Remote Write path validated
- summary metrics visible in Global Prometheus

### Milestone 4: Global Query API

Completion criteria:

- Global API Server returns phase-1 query responses
- key overview and ranking endpoints are functional

### Milestone 5: End-to-End Validation

Completion criteria:

- Region-to-Global flow validated
- Global query results match Region source expectations
- operational checks pass

## 7. Suggested Implementation Order

Recommended order:

1. freeze phase-1 metric contract
2. validate Region global monitoring queryability
3. freeze fixed PromQL query definitions
4. implement thin Region Adapter
5. package Region Adapter plugin
6. deploy Global Prometheus receiver
7. implement Global API Server
8. build Global Helm chart
9. run end-to-end validation

## 8. Dependencies

## 8.1 Region Dependencies

- KubeSphere global monitoring enabled in multi-cluster Regions
- access to Region unified monitoring query layer
- access to existing Vector Aggregator Secret-extension mechanism

## 8.2 Global Dependencies

- deployable Global runtime environment
- Prometheus receiver configuration
- Global API Server deployment target
- Helm packaging and deployment path

## 8.3 Design Dependencies

- final decision on exact metric names if changed from the current draft
- validation of existing Vector Aggregator Secret loading behavior for metrics pipeline use
- validation of workspace-to-namespace mapping source
- validation of compute-node definition if needed

## 9. Risks

### Risk 1: Label Inconsistency

Impact:

- Global aggregation and filtering become incorrect

Mitigation:

- validate labels early in query outputs and adapter transformer

### Risk 2: Region Global Monitoring Query Gaps

Impact:

- required summary metrics cannot be produced cleanly

Mitigation:

- validate real Region query capabilities before implementing large parts of the adapter
- do not assume Host is the final raw storage owner; treat it first as a query frontend and validate what can actually be queried and ruled there

### Risk 3: Remote Write Delivery Issues

Impact:

- Global data freshness becomes unreliable

Mitigation:

- expose sender and freshness health
- validate delivery in an isolated environment early

### Risk 4: Metric Semantics Drift

Impact:

- Global API results do not match Region-side expectations

Mitigation:

- compare Global outputs against Region source metrics during integration

## 10. Testing Plan

### 10.1 Unit Tests

- adapter config parsing
- query mapping
- label normalization
- snapshot update logic
- Global API response shaping

### 10.2 Integration Tests

- adapter querying Region unified monitoring
- adapter `/metrics` exposition
- Vector Aggregator scrape and Remote Write
- Global Prometheus query availability
- Global API endpoint correctness

### 10.3 Validation Checks

- Region source data vs Global stored summary data
- freshness and health metrics correctness
- ranking correctness
- workspace and namespace usage correctness

## 11. Acceptance Criteria

The phase-1 implementation can be considered complete when:

- Region Adapter is deployable and stable
- Region summary metrics are exposed and delivered to Global
- Global Prometheus receives and stores summary metrics
- Global API Server provides the required phase-1 query endpoints
- Global results match Region monitoring expectations
- no hard quota behavior is assumed by the monitoring implementation

## 12. Out-of-Scope Reminder

Do not expand phase 1 to include:

- hard quota support
- alerting
- logging
- tracing
- full pod-level centralized monitoring

These can be handled in later phases if explicitly requested.
