# Global API Server Test Cases

This file complements the generated OpenAPI and Postman collection with focused manual test scenarios.

Regenerate docs after every route, parameter, or response change:

```bash
cd global-apiserver
make generate-api-docs
```

## Happy Path

1. `GET /kapis/global-monitoring.kubesphere.io/v1alpha1/region_metrics?metrics_filter=region_cpu_usage_percent|region_memory_usage_percent|region_cluster_total|region_namespace_total`
   Expected:
   - HTTP `200`
   - JSON body with `status=healthy`
   - named metric results grouped by `fleet`

2. `GET /kapis/global-monitoring.kubesphere.io/v1alpha1/namespace_metrics?workspaces=system-workspace&metrics_filter=namespace_cpu_used_cores|namespace_cpu_requests_usage_percent&sort_metric=namespace_cpu_requests_usage_percent&page=1&limit=10`
   Expected:
   - HTTP `200`
   - namespace results preserve `fleet`, `cluster`, `workspace`, and `namespace`
   - pagination metadata is present when `sort_metric` is used

3. `GET /kapis/global-monitoring.kubesphere.io/v1alpha1/workload_metrics?workload_kind=pod&workspaces=system-workspace`
   Expected:
   - HTTP `200`
   - default pod metric selection includes `pod_info`, `pod_phase`, `pod_qos_class`, and `pod_restart_count`

4. Fallback: `GET /kapis/global-monitoring.kubesphere.io/v1alpha1/namespaces?workspaces=system-workspace&sort_metric=namespace_cpu_used_cores&page=1&limit=10`
   Expected:
   - HTTP `200`
   - `items` contain namespace summary fields and are sorted/paged

## Parameter Validation

1. Missing required workspace query for workspace overview
   Request:
   - `GET /kapis/global-monitoring.kubesphere.io/v1alpha1/workspace-overview`
   Expected:
   - HTTP `400`
   - `message=workspace query parameter is required`

2. Invalid resource metrics time window
   Request:
   - `GET /kapis/global-monitoring.kubesphere.io/v1alpha1/namespace_metrics?start=2000`
   Expected:
   - HTTP `400`
   - `message` mentions both start and end are required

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

5. Usage percent ranking
   Request:
   - `GET /kapis/global-monitoring.kubesphere.io/v1alpha1/rankings?scope=cluster&metric=cpu_usage_percent&limit=5`
   Expected:
   - HTTP `200`
   - result `unit` is `%`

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
