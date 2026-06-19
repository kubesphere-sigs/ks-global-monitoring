# Region Adapter Plugin Packaging

This directory contains the deployable plugin packaging for the Region Adapter.

## Contents

- Helm chart (`Chart.yaml`, `values.yaml`, `templates/`)
- Extension metadata (`extension.yaml`)
- Permissions (`permissions.yaml`)
- Static assets (`static/`)

## Install

```bash
helm upgrade --install region-adapter ./deploy/region-adapter \
  --namespace kubesphere-logging-system \
  --set config.region=<your-region> \
  --set config.prometheusBaseURL=<region-monitoring-query-url> \
  --set vector.globalPrometheusRemoteWriteEndpoint=<global-prometheus-write-endpoint>
```

The chart creates:

- Region Adapter Deployment / Service / ConfigMap
- ServiceAccount + ClusterRole + ClusterRoleBinding
- Vector Aggregator Secret in `vector.namespace` that tells the existing Vector
  Aggregator to scrape the adapter and remote_write to Global Prometheus

By default, `vector.globalPrometheusRemoteWriteEndpoint` targets the Global
Monitoring chart installed as release `global-monitoring` in
`kubesphere-logging-system`:
`http://global-monitoring-prometheus.kubesphere-logging-system.svc:9090/api/v1/write`.
Override it if the Global Monitoring release name or namespace differs.

## Vector test mode

The chart can also render a Vector Aggregator Secret for pipeline validation without the
Region Adapter.

Set:

- `vector.scrapeMode: endpoints`
- `vector.scrapeEndpoints` to one or more Prometheus-style `/metrics` endpoints such as
  Prometheus or Thanos
- `vector.staticMetrics.enabled: true` to emit a synthetic probe metric alongside the
  scraped metrics

This is useful for validating that the aggregator can both scrape metrics and remote write
them to Global Prometheus before the full adapter metric contract is ready.

## Build and push the image

```bash
make docker-build
make docker-push
```
