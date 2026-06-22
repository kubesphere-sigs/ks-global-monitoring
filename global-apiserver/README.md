# Global API Server

Thin Go service that queries Global Prometheus summary metrics and shapes
product APIs for metrics, Fleet metadata, and health.

## Status

Phase-1 implementation is functionally complete. Config loading, routing,
Prometheus client, all page-oriented API handlers, and an authentication/
authorization middleware layer are implemented with real PromQL queries
against Global Prometheus.

Authentication is pluggable:

- `header` (default): reads user identity and visibility scopes from configurable HTTP
  headers. This is the required mode for production.
- `noop`: allows all requests; useful for local development and tests only.
  headers (e.g. `X-Global-User`, `X-Global-Fleets`, `X-Global-Workspaces`,
  `X-Global-Namespaces`). Upstream gateways (e.g. KubeSphere) must forward
  these headers; otherwise requests are rejected with 401.

All non-health endpoints enforce the resolved user's Fleet/workspace/namespace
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
| `GET /overview`                                   | implemented | Cross-Fleet aggregated overview             |
| `GET /fleets`                                    | implemented | List visible Fleets                         |
| `GET /fleets/{fleet}/overview`                  | implemented | Fleet overview                              |
| `GET /fleets/{fleet}/zones`                     | implemented | Zone summaries                               |
| `GET /fleets/{fleet}/clusters`                  | implemented | Cluster summaries                            |
| `GET /fleets/{fleet}/clusters/{cluster}/nodes`  | implemented | Cluster node summaries                       |
| `GET /fleets/{fleet}/nodes/{node}`              | implemented | Node summary                                 |
| `GET /fleets/{fleet}/control-plane`             | implemented | etcd/API server/scheduler summary            |
| `GET /rankings`                                   | implemented | CPU/memory top-N                             |
| `GET /workspaces/{workspace}/usage`               | implemented | Workspace usage summary                      |
| `GET /workspaces/{workspace}/clusters`            | implemented | Workspace per-cluster usage summary          |
| `GET /namespaces/{namespace}/usage`               | implemented | Namespace usage summary                      |
| `GET /fleets/{fleet}/namespaces`                | implemented | Namespace list                               |
| `GET /fleets/{fleet}/namespaces/{namespace}/pods` | implemented | Pod list                                   |
| `GET /fleets/{fleet}/namespaces/{namespace}/deployments` | implemented | Deployment list                    |
| `GET /fleets/{fleet}/namespaces/{namespace}/statefulsets` | implemented | StatefulSet list                 |
| `GET /fleets/{fleet}/namespaces/{namespace}/daemonsets` | implemented | DaemonSet list                   |
| `GET /fleets/{fleet}/namespaces/{namespace}/workloads` | implemented | Combined workload list          |
| `GET /status`                                     | implemented | Global dependency health                     |

## Implemented Components

| Component                     | Status      | Notes                                                        |
|-------------------------------|-------------|--------------------------------------------------------------|
| Config loader                 | implemented | Env overrides and validation, including auth settings        |
| HTTP router and health probes | implemented | `/healthz` and `/readyz` registered                          |
| Authentication                | implemented | Pluggable `noop` and header-based auth with per-request user context |
| Authorization                 | implemented | Fleet/workspace/namespace visibility filtering              |
| Handler scaffolding           | implemented | Handlers wired to client interface                           |
| Handler unit tests            | implemented | Auth filtering, permission denial, and response shaping      |
| Prometheus client interface   | implemented | Interface + mock                                             |
| Prometheus client impl        | implemented | `InstantQuery`/`RangeQuery` with HTTP + JSON parsing         |
| Fleet handlers               | implemented | ListFleets, FleetOverview                                    |
| Zone handlers                 | implemented | ListZones                                                    |
| Cluster handlers              | implemented | ListClusters, ListClusterNodes                               |
| Node handlers                 | implemented | NodeSummary                                                  |
| Control plane handlers        | implemented | ControlPlaneOverview (etcd/apiserver/scheduler)              |
| Rankings handler              | implemented | CPU/memory top-N by cluster/workspace/namespace              |
| Workspace handler             | implemented | WorkspaceUsage                                               |
| Namespace handler             | implemented | NamespaceUsage (fleet and workspace required)               |
| Status handler                | implemented | MonitoringStatus with adapter health and freshness           |

## Layout

- `cmd/global-apiserver/` - Service entrypoint and graceful shutdown.
- `internal/auth/` - Pluggable authentication and user context.
- `internal/config/` - Config loading with env overrides and validation.
- `internal/prometheus/` - Global Prometheus query client interface and mock.
- `internal/server/` - HTTP handlers and routing.
- `internal/handlers/` - Page-oriented API handlers.
- `internal/response/` - Shared response models.
