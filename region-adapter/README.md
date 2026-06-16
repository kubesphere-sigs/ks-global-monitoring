# Region Adapter

Thin Go service that reads pre-aggregated `global_*` summary metrics from the
Region unified monitoring query layer (KubeSphere global monitoring for
multi-cluster Regions), exposes them in Prometheus format on `/metrics`, and
reports its own health.

## Status

Skeleton phase (tasks A1-A5). The Region query client, collector, and
transformer are intentionally empty — they are blocked on validation tasks
B1/B8/B10. See `../task-breakdown.md`.

## Build

    cd region-adapter && go build ./...

## Run (once wired)

    go run ./cmd/region-adapter --config config.example.yaml

## Layout

See `../region-adapter-spec.md` §6 for the module map. Package-level doc
comments document which validation tasks gate each pending package.
