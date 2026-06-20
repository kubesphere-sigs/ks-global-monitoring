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

### Testing Remote Write with NodePort

For test environments where Region Vector Aggregators run outside the Global
cluster, expose Global Prometheus as a NodePort:

```bash
helm upgrade --install global-monitoring charts/global-monitoring \
  --set prometheus.service.type=NodePort \
  --set prometheus.service.nodePort=30090
```

Then configure each Region Vector Aggregator to remote_write to:

```
http://<global-cluster-node-ip>:30090/api/v1/write
```

For production, prefer `LoadBalancer` or a private network endpoint.
