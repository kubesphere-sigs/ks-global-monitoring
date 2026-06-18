# Global Monitoring Extension

This directory is the KubeSphere extension package for the Global side.

It deploys:

- Global Prometheus with Remote Write receiver enabled
- Global API Server configured to query Global Prometheus

## Structure

- `extension.yaml`: KubeSphere extension metadata
- `permissions.yaml`: installer permissions
- `values.yaml`: extension root values for the `global-monitoring` subchart
- `static/`: extension static assets
- `charts/global-monitoring/`: Helm chart source

## Development

```bash
helm template global-monitoring charts/global-monitoring
```
