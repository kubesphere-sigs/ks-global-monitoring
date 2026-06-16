# Global API Server

Thin Go service that federates monitoring queries across Regions and exposes a
unified Global API for metrics, Region metadata, and health.

## Status

Skeleton phase (Task D1). The config loader, Prometheus query client, and all
HTTP handlers except `/healthz` are intentionally stubbed — full implementations
are covered by later tasks D2-D4.

## Build

    cd global-api-server && go build ./...

## Run

    go run ./cmd/global-api-server

A config path may be provided with `--config <path>` or via the
`GLOBAL_API_SERVER_CONFIG` environment variable. The skeleton currently returns
defaults and does not read the file; config loading is implemented in Task D2.

## Endpoints

| Path              | Status      | Description                                  |
|-------------------|-------------|----------------------------------------------|
| `/api/v1/query`   | placeholder | PromQL-compatible instant query proxy (D3)   |
| `/api/v1/regions` | placeholder | List registered Regions and their status (D4)|
| `/healthz`        | implemented | Liveness probe                               |
| `/readyz`         | placeholder | Readiness probe (D4)                         |
| `/metrics`        | placeholder | Prometheus self-metrics (D4)                 |

## Layout

- `cmd/global-api-server/` - Service entrypoint and graceful shutdown.
- `internal/config/` - Config loading (Task D2).
- `internal/prometheus/` - Region Prometheus query client (Task D3).
- `internal/server/` - HTTP handlers and routing (Task D4).
