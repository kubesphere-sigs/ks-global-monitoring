# Region Adapter Extension

This directory is the KubeSphere extension package for the Region side.

It deploys:

- Region Adapter Deployment, Service, ConfigMap, and ServiceAccount
- Plugin-owned Vector Aggregator Secret configuration for scraping adapter `/metrics`
  and remote writing `global_*` metrics to Global Prometheus

## Structure

- `extension.yaml`: KubeSphere extension metadata
- `permissions.yaml`: installer permissions
- `values.yaml`: extension root values for the `region-adapter` subchart
- `static/`: extension static assets
- `charts/region-adapter/`: Helm chart source

## Development

```bash
helm template region-adapter charts/region-adapter \
  --set config.region=<your-region> \
  --set config.prometheusBaseURL=<region-monitoring-query-url> \
  --set vector.globalPrometheusRemoteWriteEndpoint=<global-prometheus-write-endpoint>

### Testing with NodePort

If Global Prometheus is exposed via NodePort (for example `31789`), set the
remote write endpoint to one of the Global cluster node IPs:

```bash
helm template region-adapter charts/region-adapter \
  --set config.region=region-a \
  --set vector.globalPrometheusRemoteWriteEndpoint=http://<global-node-ip>:31789/api/v1/write
```
```
