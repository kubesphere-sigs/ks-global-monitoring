# Region Adapter

Thin Go service that reads pre-aggregated `global_*` summary metrics from the
Region unified monitoring query layer (KubeSphere global monitoring for
multi-cluster Regions), exposes them in Prometheus format on `/metrics`, and
reports its own health.

## Status

Concrete implementation is in place for the core pipeline: Region query client, collector/scheduler, transformer, `/metrics` exporter, and health endpoints all exist and are wired.

Implemented metric groups for phase 1:

- `platform_overview`
- `cluster_resources`
- `node_summary`
- `control_plane`
- `workspace_usage`
- `namespace_usage`

Phase-1 ranking follows `region-adapter-spec.md` §16.9 **Option A**: the adapter exposes the cluster, workspace, and namespace base metrics required for ranking; Global computes top-N via PromQL. No pre-computed `global_rank_candidate_*` metrics are emitted.

Runtime notes:

- The `metric_groups` config field is now honored; only configured groups are collected.
- A collection cycle continues even if individual metric groups fail, exposing a partial snapshot and marking the cycle degraded via self metrics.
- `adapter_status` is not a query group; adapter self metrics are always registered independently.

Out of scope for phase 1:

- `compute_node_summary` / `global_compute_*` metrics (deferred until compute-node definition is confirmed)
- namespace-level hard quota metrics; workspace ResourceQuota hard/used summaries are exported by `workspace_usage`
- object storage and independent file-storage usage metrics until Region source metrics expose a stable workspace-attributable signal; PVC metrics are not used as a substitute for those storage products

## Validation

- Unit tests: `make test`
- Helm lint/template: `make helm-lint` / `make helm-template`
- End-to-end scrape + remote write: `make e2e` (requires Docker and docker-compose)

The e2e stack is in `test/e2e/` and validates the full path:
Region Adapter → `/metrics` → Vector Aggregator → Remote Write → Global Prometheus.

The Region Adapter plugin chart enforces the `global_*` metric boundary on the
Vector sink via `write_relabel_configs`.

## Build

    cd region-adapter && go build ./...

## Run

    go run ./cmd/region-adapter --config config.example.yaml

## Layout

- `cmd/region-adapter/` - Service entrypoint and graceful shutdown.
- `internal/client/` - Region unified monitoring query client.
- `internal/collector/` - Metric groups and collection cycle.
- `internal/config/` - Config loading with env overrides and validation.
- `internal/exporter/` - Prometheus `/metrics` exporter.
- `internal/health/` - Health endpoints.
- `internal/model/` - Neutral sample model.
- `internal/scheduler/` - Periodic metric refresh scheduler.
- `internal/selfmetrics/` - Adapter self-metrics.
- `internal/transformer/` - Region query result to Global summary metric transformation.
- `../deploy/region-adapter/` - Helm chart and KubeSphere extension packaging.
- `test/e2e/` - Docker Compose end-to-end validation stack.

See `../region-adapter-spec.md` §6 for the module map.
