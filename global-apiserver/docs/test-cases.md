# Global API Server Test Cases

This file complements the generated OpenAPI and Postman collection with focused manual test scenarios.

Regenerate docs after every route, parameter, or response change:

```bash
cd global-apiserver
make generate-api-docs
```

## Happy Path

1. `GET /kapis/global-monitoring/v1alpha1/overview`
   Headers:
   - `X-Global-User: postman`
   - `X-Global-Regions: region-28,region-31`
   Expected:
   - HTTP `200`
   - JSON body with `status=healthy`
   - non-empty overview fields such as `cpuUsageCores`

2. `GET /kapis/global-monitoring/v1alpha1/regions/region-28/clusters/host/nodes`
   Expected:
   - HTTP `200`
   - `items` contains at least one node

3. `GET /kapis/global-monitoring/v1alpha1/workspaces/system-workspace/clusters?region=region-28`
   Expected:
   - HTTP `200`
   - `items` grouped by cluster

## Auth And Permission

1. Missing `X-Global-User`
   Request:
   - any non-health endpoint
   Expected:
   - HTTP `401`

2. Missing visible Regions
   Headers:
   - `X-Global-User: postman`
   - `X-Global-Regions:` empty
   Request:
   - `GET /kapis/global-monitoring/v1alpha1/overview`
   Expected:
   - HTTP `403`
   - `message=no visible regions`

3. Invisible Region
   Headers:
   - `X-Global-Regions: region-31`
   Request:
   - `GET /kapis/global-monitoring/v1alpha1/regions/region-28/overview`
   Expected:
   - HTTP `403`

## Parameter Validation

1. Missing required workspace query
   Request:
   - `GET /kapis/global-monitoring/v1alpha1/namespaces/kube-system/usage?region=region-28`
   Expected:
   - HTTP `400`
   - `message=workspace query parameter is required`

2. Missing required region query
   Request:
   - `GET /kapis/global-monitoring/v1alpha1/namespaces/kube-system/usage?workspace=system-workspace`
   Expected:
   - HTTP `400`
   - `message=region query parameter is required`

3. Unsupported ranking scope
   Request:
   - `GET /kapis/global-monitoring/v1alpha1/rankings?scope=node&metric=cpu`
   Expected:
   - HTTP `400`
   - `message` mentions supported scopes

4. Unsupported ranking metric
   Request:
   - `GET /kapis/global-monitoring/v1alpha1/rankings?scope=cluster&metric=disk`
   Expected:
   - HTTP `400`
   - `message` mentions supported metrics

## Freshness / Dependency

1. `GET /kapis/global-monitoring/v1alpha1/readyz`
   Expected:
   - HTTP `200` when Global Prometheus is reachable
   - HTTP `503` when Prometheus is unreachable

2. `GET /kapis/global-monitoring/v1alpha1/status`
   Expected:
   - `globalPrometheusReady=true`
   - `regions` list includes all visible Regions
   - `staleRegions` and `failingRegions` are explainable from adapter metrics
