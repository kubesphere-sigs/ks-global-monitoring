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

### Remote Write Endpoint

Global Prometheus is exposed as a `NodePort` Service on fixed port `31789` by
default so Region Vector Aggregators can reach the Remote Write receiver.

Configure each Region Vector Aggregator to remote_write to:

```
http://<global-cluster-node-ip>:31789/api/v1/write
```

To use a different NodePort or switch to `ClusterIP`/`LoadBalancer`, override
`prometheus.service` when installing:

```bash
helm upgrade --install global-monitoring charts/global-monitoring \
  --set prometheus.service.type=NodePort \
  --set prometheus.service.nodePort=31789
```

For production, prefer `LoadBalancer` or a private network endpoint.
