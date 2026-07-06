# Changelog

All notable changes to this project will be documented in this file.

## [Unreleased]

### Changed

- Restructured documentation: design and API docs moved to `docs/design/` and `docs/api/`.
- Rewrote `README.md` to focus on the Global Relay architecture and current component set.
- Renamed Global Relay compatibility metrics from `global_fleet_adapter_*` to `global_fleet_relay_*` to match the actual component.
- Documented the route/Ingress source-metric compatibility rule: Global Relay adapts to existing Region query-layer metrics without requiring Region monitoring component changes.

### Removed

- Removed Region Adapter source code, Helm chart, CI jobs, and documentation references.
- Removed the Vector Aggregator fallback path from architecture and deployment docs.
- Removed `region-adapter-spec.md` and `global-relay-migration-plan.md`.

### Fixed

- Updated `AGENTS.md` to reflect Global Relay as the sole Region-to-Global summary-metrics path.
- Changed Global Relay route/Ingress rules to use `kube_ingress_created` instead of the commonly denylisted `kube_ingress_info`.

## [0.1.2] - 2026-06-20

### Added

- Added `GET /kapis/global-monitoring/v1alpha1/workspaces/{workspace}/clusters` API to support per-cluster workspace usage breakdown.
- Added integration tests for the Global API Server with real HTTP server and mock Prometheus backend.
- Added process-level end-to-end test validating the semantic data flow from Region Adapter to Global API Server.
- Extended the containerized e2e stack (`region-adapter/test/e2e`) with Global API Server service and verification.

### Documentation

- Added `phase1-monitoring-decisions.md` to align Phase-1 PDF requirements with project scope and record version decisions.
- Updated `global-query-api-design.md` with the new workspace cluster usage API contract.

## [0.1.1] - 2026-06-20

### Fixed

- Synchronized KubeSphere extension `values.yaml` with sub-chart `values.yaml` for both `region-adapter` and `global-monitoring`.
- Added missing `resource_listing` metric group to Region Adapter top-level values.
- Added missing Global API Server authentication configuration (`authMode`, `authHeader*`) to top-level values.
- Added `global.nodeSelector` and `prometheus.image.registry` defaults to keep top-level and sub-chart values consistent.
- Made Deployments consume `global.imagePullSecrets` so the existing global setting takes effect.
- Added per-Region and per-environment comments to configuration fields that require customization.

## [0.1.0] - 2026-06-20

### Added

- Initial phase-1 implementation of KubeSphere Global monitoring.
- Region Adapter (`region-adapter`) that queries Region unified monitoring and exposes `global_*` summary metrics.
- Global API Server (`global-apiserver`) that provides query APIs over Global Prometheus.
- KubeSphere extension packages for Region Adapter (`region-adapter`) and Global Monitoring (`global-monitoring`).
- Helm charts for deploying Global Prometheus and the Global API Server.
- End-to-end validation stack for the Region Adapter delivery path.
