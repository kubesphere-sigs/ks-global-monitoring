## Installation

1. On the **Extensions Center** page, click **WizTelemetry Platform Service**, then click the **Install** button.
2. Choose the latest version and modify the **Extension Config** as needed.
3. After configuration, click the **Start Installation** button and wait for the installation to complete.

## Upgrade

**⚠️ Attention**

Before extension upgrades, rigorously verify that image tag configurations meets expectations. New releases typically employ updated image tags; explicit retention of legacy tags in configurations may result in persistent deployment of obsolete versions, thereby preventing acquisition of critical enhancements or fixes.

To ensure seamless upgrades, please follow these recommendations:

1. **Check and remove manually specified image tags**, or synchronize them with version-specific tags required by the update.
2. **Default configurations are strongly recommended** to autonomously procure current release-aligned image tags and settings.

## Configuration

### Enable WizTelemetry Global Monitoring

Modify the **extension Config** of the **WizTelemetry Platform Service** by setting `whizard-telemetry.config.observability.enabled` to `true`.

```yaml
whizard-telemetry:
  config:
    observability:
      enabled: true
      endpoint: "http://query-frontend-whizard-operated.kubesphere-monitoring-system.svc:10902"
```


### Configure OpenSearch settings for logging, notifications, auditing, and notification history，traffic logs

If the cluster needs to use multiple OpenSearch, you can configure them as follows.

```yaml
whizard-telemetry:
  config:
    monitoring:
      enabled: true
      kind: 0
      endpoint: http://prometheus-k8s.kubesphere-monitoring-system.svc:9090
    observability:
      enabled: false
      endpoint: "http://query-frontend-whizard-operated.kubesphere-monitoring-system.svc:10902"
    notification:
      endpoint: http://notification-manager-svc.kubesphere-monitoring-system.svc:19093
      history:
        enable: true
        server:
          elasticsearch:
            endpoints:
              - https://<the opensearch cluster url>:<port>
            version: opensearchv2
            indexPrefix: "{{ .cluster }}-notification-history"
            timestring: "%Y.%m.%d"
            basicAuth: true
            username: admin
            password: admin
    auditing:
      enable: true
      servers:
        - elasticsearch:
            cluster:
            - cluster1
            - cluster2
            endpoints:
              - https://<the opensearch cluster url>:<port>
            version: opensearchv2
            indexPrefix: "{{ .cluster }}-auditing"
            timestring: "%Y.%m.%d"
            basicAuth: true
            username: admin
            password: admin
        - elasticsearch:
            cluster:
            - cluster3
            - cluster4
            endpoints:
              - https://<the opensearch cluster url>:<port>
            version: opensearchv2
            indexPrefix: "{{ .cluster }}-auditing"
            timestring: "%Y.%m.%d"
            basicAuth: true
            username: admin
            password: admin
    events:
      enable: true
      servers:
        - elasticsearch:
            cluster:
            - cluster1
            - cluster2
            endpoints:
              - https://opensearch-cluster-data.kubesphere-logging-system:9200
            version: opensearchv2
            indexPrefix: "{{ .cluster }}-events"
            timestring: "%Y.%m.%d"
            basicAuth: true
            username: admin
            password: admin
        - elasticsearch:
            cluster:
            - cluster3
            - cluster4
            endpoints:
              - https://opensearch-cluster-data.kubesphere-logging-system:9200
            version: opensearchv2
            indexPrefix: "{{ .cluster }}-events"
            timestring: "%Y.%m.%d"
            basicAuth: true
            username: admin
            password: admin
    eventsAlerting:
      enable: true
      servers:
        - elasticsearch:
            basicAuth: true
            endpoints:
              - https://<the opensearch cluster url>:<port>
            indexPrefix: "{{ .cluster }}-events-alerting"
            timestring: "%Y.%m.%d"
            password: admin
            username: admin
            version: opensearchv2
    logging:
      enable: true
      servers:
        - elasticsearch:
            cluster:
            - cluster1
            - cluster2
            endpoints:
              - https://<the opensearch cluster url>:<port>
            version: opensearchv2
            indexPrefix: "{{ .cluster }}-logs"
            timestring: "%Y.%m.%d"
            basicAuth: true
            username: admin
            password: admin
        - elasticsearch:
            cluster:
            - cluster3
            - cluster4
            endpoints:
              - https://<the opensearch cluster url>:<port>
            version: opensearchv2
            indexPrefix: "{{ .cluster }}-logs"
            timestring: "%Y.%m.%d"
            basicAuth: true
            username: admin
            password: admin
    ebpf:
      httpTraffic:
        enable: true
        servers:
          - elasticsearch:
              cluster:
              - cluster1
              - cluster2
              endpoints:
                - https://<the opensearch cluster url>:<port>
              version: opensearchv2
              indexPrefix: "{{ .cluster }}-traffic"
              timestring: "%Y.%m.%d"
              basicAuth: true
              username: admin
              password: admin
          - elasticsearch:
              cluster:
              - cluster3
              - cluster4
              endpoints:
                - https://<the opensearch cluster url>:<port>
              version: opensearchv2
              indexPrefix: "{{ .cluster }}-traffic"
              timestring: "%Y.%m.%d"
              basicAuth: true
              username: admin
              password: admin
```

## Uninstallation

On the **Extensions Center** page, click **WizTelemetry Platform Service**, then click the icon next to **Installed** and choose **Uninstall** to start the uninstallation process.
