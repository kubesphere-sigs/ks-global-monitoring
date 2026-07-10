## 安装

1. 在**扩展中心**页面点击 **WizTelemetry 平台服务**，点击**安装**。
2. 选择最新版本，然后按需修改**扩展组件配置**。
3. 配置完成后，点击**开始安装**按钮，静待安装完成。

## 升级

**⚠️ 注意事项**

在升级扩展组件时，请务必确认镜像标签配置是否符合预期。新版本通常会使用新的镜像标签，如果您在配置中显式指定了旧的镜像标签，可能会导致升级后仍拉取旧版本镜像，无法获得最新功能或修复。

为确保升级顺利进行，请遵循以下建议：

1. **检查并移除手动设置的镜像标签**，或将其更新为新版本所需的镜像标签。
2. **推荐使用默认配置**，以自动获取与当前版本匹配的镜像标签。


## 配置

### 启用 WizTelemetry 全局监控

修改 **WizTelemetry 平台服务** 的**扩展组件配置**， 将 `whizard-telemetry.config.observability.enabled` 设置为 `true`

```yaml
whizard-telemetry:
  config:
    observability:
      enabled: true
      endpoint: "http://query-frontend-whizard-operated.kubesphere-monitoring-system.svc:10902"
```

### 配置日志、通知、审计、通知历史、流量日志的 OpenSearch

如果集群需要使用多个 OpenSearch 存储，可以按如下配置。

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

## 卸载

在**扩展中心**页面点击 **WizTelemetry 平台服务**，点击**已安装**旁边的图标，选择**卸载**，开始卸载流程。
