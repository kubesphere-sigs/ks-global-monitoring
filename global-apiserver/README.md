# Global API Server

Thin Go service that queries Global Prometheus summary metrics and shapes
product APIs for metrics, Region metadata, and health.

## Status

Phase-1 implementation is functionally complete. Config loading, routing,
Prometheus client, all page-oriented API handlers, and an authentication/
authorization middleware layer are implemented with real PromQL queries
against Global Prometheus.

Authentication is pluggable:

- `header` (default): reads user identity and visibility scopes from configurable HTTP
  headers. This is the required mode for production.
- `noop`: allows all requests; useful for local development and tests only.
  headers (e.g. `X-Global-User`, `X-Global-Regions`, `X-Global-Workspaces`,
  `X-Global-Namespaces`). Upstream gateways (e.g. KubeSphere) must forward
  these headers; otherwise requests are rejected with 401.

All non-health endpoints enforce the resolved user's Region/workspace/namespace
visibility. `/readyz` uses `prometheus_build_info` to verify Global Prometheus
is reachable.

## Build

    cd global-apiserver && go build ./...

## API Docs

This module now ships generated API documentation for Postman-driven testing:

- `docs/openapi.json` - OpenAPI 3 document
- `docs/postman/global-apiserver.postman_collection.json` - import directly into Postman
- `docs/test-cases.md` - recommended happy-path and negative-path test cases

Regenerate the generated artifacts after every route, parameter, auth-header, or response change:

```bash
cd global-apiserver
make generate-api-docs
```

Validate that the generated artifacts are still up to date:

```bash
cd global-apiserver
make verify-api-docs
```

The `internal/apidoc` package also exposes a `go generate` entrypoint if you prefer:

```bash
cd global-apiserver
go generate ./internal/apidoc
```

## Run

    go run ./cmd/global-apiserver -config config.example.yaml

A config path may be provided with `-config <path>` or via the
`GLOBAL_APISERVER_CONFIG` environment variable.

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
| `GET /workspaces/{workspace}/clusters`            | implemented | Workspace per-cluster usage summary          |
| `GET /namespaces/{namespace}/usage`               | implemented | Namespace usage summary                      |
| `GET /regions/{region}/namespaces`                | implemented | Namespace list                               |
| `GET /regions/{region}/namespaces/{namespace}/pods` | implemented | Pod list                                   |
| `GET /regions/{region}/namespaces/{namespace}/deployments` | implemented | Deployment list                    |
| `GET /regions/{region}/namespaces/{namespace}/statefulsets` | implemented | StatefulSet list                 |
| `GET /regions/{region}/namespaces/{namespace}/daemonsets` | implemented | DaemonSet list                   |
| `GET /regions/{region}/namespaces/{namespace}/workloads` | implemented | Combined workload list          |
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

- `cmd/global-apiserver/` - Service entrypoint and graceful shutdown.
- `internal/auth/` - Pluggable authentication and user context.
- `internal/config/` - Config loading with env overrides and validation.
- `internal/prometheus/` - Global Prometheus query client interface and mock.
- `internal/server/` - HTTP handlers and routing.
- `internal/handlers/` - Page-oriented API handlers.
- `internal/response/` - Shared response models.
