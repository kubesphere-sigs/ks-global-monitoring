# Vector Aggregator Secret Design

## 1. Purpose

This document defines the phase-1 Secret-based integration design for reusing the existing Vector Aggregator as the summary-metrics delivery path from Region to Global.

The goal is:

- do not modify existing Vector plugins
- do not deploy a new sender component
- do not require Region Prometheus or Prometheus Agent changes
- let the Region Adapter expose `/metrics`
- let the existing Vector Aggregator scrape those metrics and remote_write them to Global Prometheus

## 2. Design Assumption

The current platform already supports Secret-driven Vector Aggregator extension.

The plugin-owned Secret is expected to:

- be placed in the namespace used by the existing Vector Aggregator
- carry labels that make it discoverable by the existing Vector Aggregator extension mechanism
- contain a `vector.yaml` entry with Vector source and sink configuration

## 3. Secret Ownership

This Secret belongs to the Region Adapter plugin.

It is:

- created by the Region Adapter plugin
- updated by the Region Adapter plugin
- removed when the Region Adapter plugin is uninstalled

It must not require modifications to the existing Vector plugin code.

## 4. Secret Metadata

Recommended metadata:

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: region-adapter-metrics
  namespace: kubesphere-logging-system
  labels:
    logging.whizard.io/enable: "true"
    logging.whizard.io/vector-role: Aggregator
type: Opaque
```

### Notes

- `namespace` should match the namespace used by the existing Vector Aggregator installation.
- `logging.whizard.io/vector-role: Aggregator` ensures the config is applied to the aggregator role, not the DaemonSet agent role.
- `name` should be stable and plugin-owned.

## 5. Why Aggregator Role Is Required

The Secret must target the Aggregator role rather than the DaemonSet agent role.

Reason:

- Adapter is a centralized summary-metrics producer
- DaemonSet-level Vector agents would likely scrape the same target from multiple nodes
- that could cause duplicate scraping and duplicate remote_write delivery

Using the Aggregator role avoids this duplication risk and keeps delivery centralized.

## 6. Secret Data Layout

The Secret should contain one key:

- `vector.yaml`

The value is a Vector configuration file.

Example structure:

```yaml
data:
  vector.yaml: <base64-encoded Vector config>
```

## 7. Vector Configuration Model

The Vector configuration should define:

- one `prometheus_scrape` source
- one `prometheus_remote_write` sink

Optional:

- healthcheck settings
- buffer settings
- batch settings
- labels or transforms only if strictly necessary

Phase-1 principle:

- keep the Vector config minimal
- do not route logs or traces through this config
- do not mix this metrics path with unrelated data paths

## 8. Source Configuration

The source should scrape the Region Adapter `/metrics` endpoint.

Recommended source:

```yaml
sources:
  region_adapter_metrics:
    type: prometheus_scrape
    endpoints:
      - http://region-adapter.<adapter-namespace>.svc:8080/metrics
    scrape_interval_secs: 30
    honor_labels: true
```

### Notes

- The endpoint should point to the Region Adapter Service, not a Pod IP.
- The Service should resolve only to the adapter workload owned by this plugin.
- `scrape_interval_secs` should align with the adapter collection interval.
- `honor_labels: true` helps preserve the adapter-produced metric labels.

## 9. Sink Configuration

The sink should send metrics to Global Prometheus Remote Write receiver.

Recommended sink:

```yaml
sinks:
  global_prometheus_rw:
    type: prometheus_remote_write
    inputs:
      - region_adapter_metrics
    endpoint: http://global-prometheus.<global-namespace>.svc:9090/api/v1/write
    compression: snappy
    healthcheck:
      enabled: true
    batch:
      max_events: 1000
      timeout_secs: 1
    buffer:
      type: disk
      max_size: 268435488
```

### Notes

- `endpoint` must point to the Global Prometheus Remote Write receiver.
- `compression: snappy` is the expected default for Prometheus remote write compatibility.
- disk buffer is recommended for phase 1 to reduce short outage data loss.

## 10. Full Example

The logical Vector config should look like:

```yaml
data_dir: /vector-data-dir

api:
  enabled: true
  address: 0.0.0.0:8686

sources:
  region_adapter_metrics:
    type: prometheus_scrape
    endpoints:
      - http://region-adapter.region-adapter-system.svc:8080/metrics
    scrape_interval_secs: 30
    honor_labels: true

sinks:
  global_prometheus_rw:
    type: prometheus_remote_write
    inputs:
      - region_adapter_metrics
    endpoint: http://global-prometheus.global-monitoring.svc:9090/api/v1/write
    compression: snappy
    healthcheck:
      enabled: true
    batch:
      max_events: 1000
      timeout_secs: 1
    buffer:
      type: disk
      max_size: 268435488
```

## 11. Service Requirements For Region Adapter

The Region Adapter plugin must also create a stable Service for scraping.

Recommended characteristics:

- ClusterIP Service
- stable DNS name
- port mapping to adapter metrics port
- selector that matches only Region Adapter Pods

Example:

```yaml
apiVersion: v1
kind: Service
metadata:
  name: region-adapter
  namespace: region-adapter-system
spec:
  selector:
    app: region-adapter
  ports:
    - name: http-metrics
      port: 8080
      targetPort: 8080
```

## 12. Phase-1 Operational Rules

### Rule 1: Single Adapter Replica

Recommended phase-1 setting:

- `replicaCount = 1`

Reason:

- multiple adapter replicas may expose duplicate summary metrics
- aggregator scrape could then send duplicate samples

### Rule 2: Summary Metrics Only

The Secret-driven Vector config must only send:

- `global_*` summary metrics
- adapter self metrics if needed

It must not be expanded into a general-purpose metrics pipeline.

### Rule 3: Aggregator Only

The Secret must target:

- `logging.whizard.io/vector-role: Aggregator`

It should not target agent-role Vector instances.

## 13. Failure Handling Expectations

If the Vector Secret is invalid:

- the plugin should fail validation before release if possible
- or the operator should observe Vector configuration errors quickly

If the Adapter endpoint is unreachable:

- Vector healthcheck or scrape failures should surface in existing Vector observability
- Global data freshness should degrade, not silently show healthy

If Global Prometheus is unreachable:

- Vector should retry according to sink behavior
- buffer should protect against short transient failures

## 14. Security Considerations

- keep the Secret scoped only to the required namespace
- do not include unnecessary credentials if Global Prometheus is internal-only
- if authentication is required later, add it only to the sink section
- do not place unrelated pipeline config into this Secret

## 15. Validation Checklist

Before considering the Secret design complete, validate:

- existing Vector Aggregator really loads labeled Secret config
- the Secret applies only to Aggregator role
- Adapter Service DNS is reachable from Aggregator
- `prometheus_scrape` successfully reads adapter metrics
- `prometheus_remote_write` successfully sends to Global Prometheus
- Global Prometheus receives only expected summary metrics
- no duplicate metric delivery occurs

## 16. Final Recommendation

For phase 1, the Region Adapter plugin should deliver a Vector Aggregator extension Secret as the sender configuration layer. This is the preferred delivery mechanism because it reuses the existing Vector Aggregator capability, avoids modifying existing plugins, avoids introducing a new sender component, and keeps the data path aligned with the final Global monitoring architecture.
