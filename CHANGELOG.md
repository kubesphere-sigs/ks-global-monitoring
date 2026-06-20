# Changelog

All notable changes to this project will be documented in this file.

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
