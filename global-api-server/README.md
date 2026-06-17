# Global API Server

Thin Go service that queries Global Prometheus summary metrics and shapes
product APIs for metrics, Region metadata, and health.

## Status

Phase-1 implementation is functionally complete. Config loading, routing,
Prometheus client, all page-oriented API handlers, and an authentication/
authorization middleware layer are implemented with real PromQL queries
against Global Prometheus.

Authentication is pluggable:

- `noop` (default): allows all requests; useful for local development and tests.
- `header`: reads user identity and visibility scopes from configurable HTTP
  headers (e.g. `X-Global-User`, `X-Global-Regions`, `X-Global-Workspaces`,
  `X-Global-Namespaces`). This is the recommended phase-1 integration mode
  when an upstream gateway performs real authentication.

All non-health endpoints enforce the resolved user's Region/workspace/namespace
visibility. `/readyz` uses `prometheus_build_info` to verify Global Prometheus
is reachable.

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
| `GET /readyz`                                     | implemented | Readiness probe (queries Global Prometheus)  |
| `GET /overview`                                   | implemented | Cross-Region aggregated overview             |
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
| Config loader                 | implemented | Env overrides and validation, including auth settings        |
| HTTP router and health probes | implemented | `/healthz` and `/readyz` registered                          |
| Authentication                | implemented | Pluggable `noop` and header-based auth with per-request user context |
| Authorization                 | implemented | Region/workspace/namespace visibility filtering              |
| Handler scaffolding           | implemented | Handlers wired to client interface                           |
| Handler unit tests            | implemented | Auth filtering, permission denial, and response shaping      |
| Prometheus client interface   | implemented | Interface + mock                                             |
| Prometheus client impl        | implemented | `InstantQuery`/`RangeQuery` with HTTP + JSON parsing         |
| Region handlers               | implemented | ListRegions, RegionOverview                                  |
| Zone handlers                 | implemented | ListZones                                                    |
| Cluster handlers              | implemented | ListClusters, ListClusterNodes                               |
| Node handlers                 | implemented | NodeSummary                                                  |
| Control plane handlers        | implemented | ControlPlaneOverview (etcd/apiserver/scheduler)              |
| Rankings handler              | implemented | CPU/memory top-N by cluster/workspace/namespace              |
| Workspace handler             | implemented | WorkspaceUsage                                               |
| Namespace handler             | implemented | NamespaceUsage (region and workspace required)               |
| Status handler                | implemented | MonitoringStatus with adapter health and freshness           |

## Layout

- `cmd/global-api-server/` - Service entrypoint and graceful shutdown.
- `internal/auth/` - Pluggable authentication and user context.
- `internal/config/` - Config loading with env overrides and validation.
- `internal/prometheus/` - Global Prometheus query client interface and mock.
- `internal/server/` - HTTP handlers and routing.
- `internal/handlers/` - Page-oriented API handlers.
- `internal/response/` - Shared response models.
