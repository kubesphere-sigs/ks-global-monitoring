# Global API Server

Thin Go service that queries Global Prometheus summary metrics and shapes
product APIs for metrics, Region metadata, and health.

## Status

Phase-1 implementation complete. Config loading, routing, Prometheus client,
and all page-oriented API handlers are implemented with real PromQL queries
against Global Prometheus.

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
| `GET /regions`                                    | implemented | List visible Regions                         |
| `GET /regions/{region}/overview`                  | implemented | Region overview                              |
| `GET /regions/{region}/zones`                     | implemented | Zone summaries                               |
| `GET /regions/{region}/clusters`                  | implemented | Cluster summaries                            |
| `GET /regions/{region}/clusters/{cluster}/nodes`  | implemented | Cluster node summaries                       |
| `GET /regions/{region}/nodes/{node}`              | implemented | Node summary                                 |
| `GET /regions/{region}/control-plane`             | implemented | etcd/API server/scheduler summary            |
| `GET /rankings`                                   | implemented | CPU/memory top-N                             |
| `GET /workspaces/{workspace}/usage`               | implemented | Workspace usage summary                      |
| `GET /namespaces/{namespace}/usage`               | implemented | Namespace usage summary                      |
| `GET /status`                                     | implemented | Global dependency health                     |

## Implemented Components

| Component                     | Status      | Notes                                                        |
|-------------------------------|-------------|--------------------------------------------------------------|
| Config loader                 | implemented | Env overrides and validation                                 |
| HTTP router and health probe  | implemented | All routes registered                                        |
| Handler scaffolding           | implemented | Handlers wired to client interface                           |
| Prometheus client interface   | implemented | Interface + mock                                             |
| Prometheus client impl        | implemented | `InstantQuery`/`RangeQuery` with HTTP + JSON parsing         |
| Region handlers               | implemented | ListRegions, RegionOverview                                  |
| Zone handlers                 | implemented | ListZones                                                    |
| Cluster handlers              | implemented | ListClusters, ListClusterNodes                               |
| Node handlers                 | implemented | NodeSummary                                                  |
| Control plane handlers        | implemented | ControlPlaneOverview (etcd/apiserver/scheduler)              |
| Rankings handler              | implemented | CPU/memory top-N by cluster/workspace/namespace              |
| Workspace handler             | implemented | WorkspaceUsage                                               |
| Namespace handler             | implemented | NamespaceUsage                                               |
| Status handler                | implemented | MonitoringStatus with adapter health and freshness           |

## Layout

- `cmd/global-api-server/` - Service entrypoint and graceful shutdown.
- `internal/config/` - Config loading with env overrides and validation.
- `internal/prometheus/` - Global Prometheus query client interface and mock.
- `internal/server/` - HTTP handlers and routing.
- `internal/handlers/` - Page-oriented API handlers.
- `internal/response/` - Shared response models.
