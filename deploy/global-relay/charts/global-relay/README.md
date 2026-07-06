# Global Relay Helm Chart

This chart deploys a standalone Global Relay per Region for KubeSphere Global monitoring.

It is the default and only Region-to-Global summary-metrics path in phase 1,
using a `Global Relay + remote_write` flow to deliver `global_*` summary metrics
to Global Prometheus.

## Architecture

```
Region unified monitoring query layer
  → Global Relay (evaluates recording rules)
  → remote_write
  → Global Prometheus
  → Global API Server
```

## Compatibility

This chart produces the phase-1 `global_*` business metrics and fleet health
signals required by Global API Server:

- All current `global_*` business metrics with matching names
- Required labels (`fleet`, `cluster`, `workspace`, `namespace`, etc.)
- Label normalization: node derived from instance,
  component injected for control-plane metrics
- Fleet relay status signals (`global_fleet_relay_up`,
  `global_fleet_relay_last_collect_timestamp_seconds`,
  `global_fleet_relay_last_successful_collect_timestamp_seconds`,
  `global_fleet_relay_query_failure_total`,
  `global_fleet_relay_collection_duration_seconds`,
  `global_fleet_relay_exported_series_total`)

Relay-compatible status depends on Region unified monitoring scraping Thanos
Ruler runtime metrics through the chart's `ServiceMonitor`.

## Prerequisites

- Kubernetes 1.19+
- Region unified monitoring query layer (Thanos Query / Whizard Gateway)
- Global Prometheus with Remote Write receiver enabled
- `ServiceMonitor` CRD available in the Region cluster
- KubeSphere 4.2+ (for extension deployment)

## Installing the Chart

```bash
helm install global-relay ./charts/global-relay \
  --set config.fleet=fleet-a \
  --set config.queryEndpoint=http://query-service.kubesphere-monitoring-system.svc:9090 \
  --set config.remoteWriteEndpoint=http://global-prometheus.kubesphere-logging-system.svc:9090/api/v1/write
```

## Parameters

| Parameter | Description | Default |
| --- | --- | --- |
| `replicaCount` | Number of replicas | `1` |
| `image.registry` | Image registry | `quay.io` |
| `image.repository` | Image repository | `thanos/thanos` |
| `image.tag` | Image tag | `v0.37.1` |
| `config.fleet` | Fleet identity emitted as the `fleet` metric label | `""` |
| `config.queryEndpoint` | Query backend URL | *required* |
| `config.remoteWriteEndpoint` | Remote write receiver URL | *required* |
| `config.evaluationInterval` | Rule evaluation interval | `30s` |
| `config.ruleGroups` | Enabled rule groups | all groups |
| `config.compatibilityMetricsRules` | Enable compatibility metrics | `true` |
| `config.remoteWrite.externalLabels` | Extra external labels beyond the auto-injected `fleet` label | `{}` |
| `metrics.enabled` | Create a `ServiceMonitor` for Ruler runtime metrics | `true` |
| `metrics.interval` | Runtime metrics scrape interval | `30s` |
| `metrics.scrapeTimeout` | Runtime metrics scrape timeout | `10s` |
| `metrics.additionalLabels` | Extra labels added to the `ServiceMonitor` | `{}` |
| `resources` | CPU / memory requests and limits for quota-enabled clusters | `requests: 100m/128Mi, limits: 500m/512Mi` |

Default rule groups include `alert_summary`, which records current Prometheus
`ALERTS` samples as `global_alerts` with source alert labels preserved. It only
supports current alert counts and optional current sample lists; it does not
deliver Alertmanager state, alert rules, silences, notifications, or alert
history.
