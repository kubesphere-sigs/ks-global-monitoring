# Global API Server

Thin Go service that queries Global Prometheus summary metrics and shapes
product APIs for metrics, Fleet metadata, and health.

## Status

Phase-1 implementation is functionally complete. Config loading, routing,
Prometheus client, and all page-oriented API handlers are implemented with
real PromQL queries against Global Prometheus. `/readyz` uses
`prometheus_build_info` to verify Global Prometheus is reachable.

## Exposure Assumption

Phase 1 currently does not implement API-layer authentication or authorization
inside `global-apiserver`.

Use this service only when one of the following is true:

- an upstream gateway already enforces authentication and authorization before requests reach `global-apiserver`
- the service is exposed only on a trusted internal network for the phase-1 deployment

Do not expose `global-apiserver` directly to untrusted clients without adding an access-control layer in front of it.

## Build

    cd global-apiserver && go build ./...

## API Docs

This module now ships generated API documentation for Postman-driven testing:

- `docs/openapi.json` - OpenAPI 3 document
- `docs/postman/global-apiserver.postman_collection.json` - import directly into Postman
- `docs/test-cases.md` - recommended happy-path and negative-path test cases
- `docs/frontend-agent-resource-metrics-guide.md` - frontend agent guide for choosing resource metrics APIs, composing parameters, and building page data

Regenerate the generated artifacts after every route, parameter, or response change:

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

All routes are registered under `/kapis/global-monitoring.kubesphere.io/v1alpha1`.
The same handlers are also registered without that prefix, for deployments where
an upstream KubeSphere API Server forwards requests after stripping
`/kapis/global-monitoring.kubesphere.io/v1alpha1`. For example, both
`/kapis/global-monitoring.kubesphere.io/v1alpha1/workspaces` and `/workspaces`
reach the workspace list handler.

| Path                                              | Status      | Description                                  |
|---------------------------------------------------|-------------|----------------------------------------------|
| `GET /healthz`                                    | implemented | Liveness probe                               |
| `GET /readyz`                                     | implemented | Readiness probe (queries Global Prometheus)  |
| `GET /overview` | implemented | Query-only aggregated overview |
| `GET /platform-overview` | implemented | All-platform overview page payload |
| `GET /fleets` | implemented | List discovered Fleets |
| `GET /clusters` | implemented | Cluster summaries grouped by `fleet+cluster` |
| `GET /nodes` | implemented | Node summaries filtered by query selectors |
| `GET /control-plane` | implemented | etcd/API server/scheduler summary |
| `GET /rankings` | implemented | CPU/memory top-N |
| `GET /workspaces` | implemented | Workspace summaries grouped by `fleet+workspace` |
| `GET /namespaces` | implemented | Namespace summaries grouped by `fleet+workspace+namespace` |
| `GET /pods` | implemented | Pod list |
| `GET /deployments` | implemented | Deployment list |
| `GET /statefulsets` | implemented | StatefulSet list |
| `GET /daemonsets` | implemented | DaemonSet list |
| `GET /workloads` | implemented | Combined workload list |
| `GET /status` | implemented | Global dependency health |

All business endpoints are query-only. Scope-aware endpoints express scope with comma-separated selectors such as:

- `fleets=f1,f2`
- `workspaces=ws1,ws2`
- `namespaces=ns1,ns2`
- `clusters=c1,c2`
- `nodes=n1,n2`

`GET /platform-overview` is intentionally all-platform and does not use scope selectors.

## Implemented Components

| Component                     | Status      | Notes                                                        |
|-------------------------------|-------------|--------------------------------------------------------------|
| Config loader                 | implemented | Env overrides and validation                                 |
| HTTP router and health probes | implemented | `/healthz` and `/readyz` registered                          |
| Handler scaffolding           | implemented | Handlers wired to client interface                           |
| Handler unit tests            | implemented | Response shaping and query behavior coverage                 |
| Prometheus client interface   | implemented | Interface + mock                                             |
| Prometheus client impl        | implemented | `InstantQuery`/`RangeQuery` with HTTP + JSON parsing         |
| Fleet handlers                | implemented | ListFleets                                                   |
| Cluster handlers              | implemented | ListClusters                                                 |
| Node handlers                 | implemented | ListNodes                                                    |
| Control plane handlers        | implemented | ControlPlaneOverview (etcd/apiserver/scheduler)              |
| Platform overview handler     | implemented | All-platform overview payload                                |
| Rankings handler              | implemented | CPU/memory top-N by cluster/workspace/namespace              |
| Workspace handler             | implemented | ListWorkspaces                                               |
| Namespace handler             | implemented | ListNamespaces                                               |
| Status handler                | implemented | MonitoringStatus with adapter health and freshness           |

## Layout

- `cmd/global-apiserver/` - Service entrypoint and graceful shutdown.
- `internal/config/` - Config loading with env overrides and validation.
- `internal/prometheus/` - Global Prometheus query client interface and mock.
- `internal/server/` - HTTP handlers and routing.
- `internal/handlers/` - Page-oriented API handlers.
- `internal/response/` - Shared response models.
