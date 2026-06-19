# Changelog

All notable changes to this project will be documented in this file.

## [0.1.0] - 2026-06-20

### Added

- Initial phase-1 implementation of KubeSphere Global monitoring.
- Region Adapter (`region-adapter`) that queries Region unified monitoring and exposes `global_*` summary metrics.
- Global API Server (`global-apiserver`) that provides query APIs over Global Prometheus.
- KubeSphere extension packages for Region Adapter (`region-adapter`) and Global Monitoring (`global-monitoring`).
- Helm charts for deploying Global Prometheus and the Global API Server.
- End-to-end validation stack for the Region Adapter delivery path.
