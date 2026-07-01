# Global API Server Test Cases

This file complements the generated OpenAPI and Postman collection with focused manual test scenarios.

Regenerate docs after every route, parameter, or response change:

```bash
cd global-apiserver
make generate-api-docs
```

## Happy Path

1. `GET /kapis/global-monitoring.kubesphere.io/v1alpha1/overview`
   Expected:
   - HTTP `200`
   - JSON body with `status=healthy`
   - non-empty overview fields such as `cpuUsageCores`

2. `GET /kapis/global-monitoring.kubesphere.io/v1alpha1/fleets/fleet-28/clusters/host/nodes`
   Expected:
   - HTTP `200`
   - `items` contains at least one node

3. `GET /kapis/global-monitoring.kubesphere.io/v1alpha1/workspaces?workspaces=system-workspace&fleets=fleet-28`
   Expected:
   - HTTP `200`
   - `items` grouped by cluster

## Parameter Validation

1. Missing required workspace query
   Request:
   - `GET /kapis/global-monitoring.kubesphere.io/v1alpha1/namespaces/kube-system/usage?fleet=fleet-28`
   Expected:
   - HTTP `400`
   - `message=workspace query parameter is required`

2. Missing required fleet query
   Request:
   - `GET /kapis/global-monitoring.kubesphere.io/v1alpha1/namespaces/kube-system/usage?workspace=system-workspace`
   Expected:
   - HTTP `400`
   - `message=fleet query parameter is required`

3. Unsupported ranking scope
   Request:
   - `GET /kapis/global-monitoring.kubesphere.io/v1alpha1/rankings?scope=node&metric=cpu`
   Expected:
   - HTTP `400`
   - `message` mentions supported scopes

4. Unsupported ranking metric
   Request:
   - `GET /kapis/global-monitoring.kubesphere.io/v1alpha1/rankings?scope=cluster&metric=disk`
   Expected:
   - HTTP `400`
   - `message` mentions supported metrics

## Freshness / Dependency

1. `GET /kapis/global-monitoring.kubesphere.io/v1alpha1/readyz`
   Expected:
   - HTTP `200` when Global Prometheus is reachable
   - HTTP `503` when Prometheus is unreachable

2. `GET /kapis/global-monitoring.kubesphere.io/v1alpha1/status`
   Expected:
   - `globalPrometheusReady=true`
   - `fleets` list includes all discovered Fleets
   - `staleFleets` and `failingFleets` are explainable from adapter metrics
