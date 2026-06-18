# Region Adapter Extension

This directory is the KubeSphere extension package for the Region side.

It deploys:

- Region Adapter Deployment, Service, ConfigMap, and ServiceAccount
- Plugin-owned Vector Aggregator Secret configuration for scraping adapter `/metrics`
  and remote writing `global_*` metrics to Global Prometheus

## Structure

- `extension.yaml`: KubeSphere extension metadata
- `permissions.yaml`: installer permissions
- `values.yaml`: extension root values for the `global-support-region-adapter` subchart
- `static/`: extension static assets
- `charts/global-support-region-adapter/`: Helm chart source
- `charts/global-support-region-adapter-0.1.0.tgz`: packaged subchart

## Development

```bash
helm template region-adapter charts/global-support-region-adapter \
  --set config.region=<your-region> \
  --set config.prometheusBaseURL=<region-monitoring-query-url> \
  --set vector.globalPrometheusRemoteWriteEndpoint=<global-prometheus-write-endpoint>

helm package charts/global-support-region-adapter --destination charts
```
