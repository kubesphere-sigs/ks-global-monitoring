# Region Adapter

Thin Go service that reads pre-aggregated `global_*` summary metrics from the
Region unified monitoring query layer (KubeSphere global monitoring for
multi-cluster Regions), exposes them in Prometheus format on `/metrics`, and
reports its own health.

## Status

Concrete implementation is in place for the core pipeline: Region query client, collector/scheduler, transformer, `/metrics` exporter, and health endpoints all exist and are wired.

Implemented metric groups for phase 1:

- `platform_overview`
- `zone_resources`
- `cluster_resources`
- `node_summary`
- `control_plane`
- `workspace_usage`
- `namespace_usage`
- `adapter_status` (via self metrics on `/metrics`)

Phase-1 ranking follows `region-adapter-spec.md` §16.9 **Option A**: the adapter exposes the cluster, workspace, and namespace base metrics required for ranking; Global computes top-N via PromQL. No pre-computed `global_rank_candidate_*` metrics are emitted.

Out of scope for phase 1:

- `compute_node_summary` / `global_compute_*` metrics (deferred until compute-node definition is confirmed)
- hard quota metrics

Remaining validation before production rollout:

- End-to-end Vector Aggregator scrape and Remote Write delivery to Global Prometheus.
- Live validation of fixed PromQL queries against the Region unified monitoring query layer.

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

See `../region-adapter-spec.md` §6 for the module map.
