# Global API Server

Thin Go service that federates monitoring queries across Regions and exposes a
unified Global API for metrics, Region metadata, and health.

## Status

Phase-1 skeleton complete (Tasks D1/D2). The config loader and Prometheus query
client interface are implemented. All page-oriented HTTP handlers return
placeholder `501 Not Implemented` responses until the Global Prometheus query
contract and API semantics are finalized.

## Build

    cd global-api-server && go build ./...

## Run

    go run ./cmd/global-api-server -config config.example.yaml

A config path may be provided with `-config <path>` or via the
`GLOBAL_API_SERVER_CONFIG` environment variable.

## Endpoints

All routes are registered under `/kapis/global-monitoring/v1alpha1`.

| Path                                              | Status      | Description                                  |
|---------------------------------------------------|-------------|----------------------------------------------|
| `GET /healthz`                                    | implemented | Liveness probe                               |
| `GET /regions`                                    | placeholder | List visible Regions                         |
| `GET /regions/{region}/overview`                  | placeholder | Region overview                              |
| `GET /regions/{region}/zones`                     | placeholder | Zone summaries                               |
| `GET /regions/{region}/clusters`                  | placeholder | Cluster summaries                            |
| `GET /regions/{region}/clusters/{cluster}/nodes`  | placeholder | Cluster node summaries                       |
| `GET /regions/{region}/nodes/{node}`              | placeholder | Node summary                                 |
| `GET /regions/{region}/control-plane`             | placeholder | etcd/API server/scheduler summary            |
| `GET /rankings`                                   | placeholder | CPU/memory top-N                             |
| `GET /workspaces/{workspace}/usage`               | placeholder | Workspace usage summary                      |
| `GET /namespaces/{namespace}/usage`               | placeholder | Namespace usage summary                      |
| `GET /status`                                     | placeholder | Global dependency health                     |

## Layout

- `cmd/global-api-server/` - Service entrypoint and graceful shutdown.
- `internal/config/` - Config loading with env overrides and validation.
- `internal/prometheus/` - Global Prometheus query client interface and mock.
- `internal/server/` - HTTP handlers and routing.
- `internal/handlers/` - Page-oriented API handlers.
- `internal/response/` - Shared response models.
