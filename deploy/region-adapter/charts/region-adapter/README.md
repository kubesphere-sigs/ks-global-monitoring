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


## 配置参数表

子 chart 的顶层键为 `region-adapter`。当通过根 chart 安装时，这些配置应放在 `region-adapter` 键下。

### 全局配置 (`global`)

| 参数 | 类型 | 默认值 | 说明 |
| --- | --- | --- | --- |
| `global.imageRegistry` | string | `""` | 统一镜像仓库前缀 |
| `global.imagePullSecrets` | list | `[]` | 全局镜像拉取 Secret |
| `global.nodeSelector` | object | `{}` | 全局 Pod 节点选择器 |
| `global.clusterInfo` | object | `{}` | 集群信息占位 |

### Region Adapter 核心配置 (`config`)

| 参数 | 类型 | 默认值 | 说明 |
| --- | --- | --- | --- |
| `config.region` | string | `"region-a"` | **必填** Region 唯一标识，对应指标 `region` 标签 |
| `config.queryBackendType` | string | `"kubesphere-global-monitoring"` | 后端查询层类型 |
| `config.prometheusBaseURL` | string | `"http://gateway-whizard-operated.kubesphere-monitoring-system.svc:9090"` | **必填** Region 统一监控查询地址 |
| `config.queryTimeout` | string | `"30s"` | 单次查询超时 |
| `config.collectInterval` | string | `"30s"` | 采集间隔 |
| `config.freshnessThreshold` | string | `"90s"` | 数据新鲜度阈值 |
| `config.listenAddress` | string | `":8080"` | 监听地址 |
| `config.metricsPath` | string | `"/metrics"` | 指标暴露路径 |
| `config.metricGroups` | list | 见 `values.yaml` | 启用的指标组 |

**`config.metricGroups` 可选值：**

- `platform_overview`
- `zone_resources`
- `cluster_resources`
- `node_summary`
- `control_plane`
- `workspace_usage`
- `namespace_usage`
- `resource_listing`

### Vector 集成配置 (`vector`)

| 参数 | 类型 | 默认值 | 说明 |
| --- | --- | --- | --- |
| `vector.enabled` | bool | `true` | 是否创建 Vector Secret 开启抓取和 Remote Write |
| `vector.secretName` | string | `"region-adapter-metrics"` | 生成的 Secret 名称 |
| `vector.namespace` | string | `"kubesphere-logging-system"` | Vector Aggregator 所在命名空间 |
| `vector.scrapeIntervalSeconds` | int | `30` | 抓取间隔 |
| `vector.scrapeMode` | string | `"adapter"` | 抓取模式：`adapter` 或 `endpoints` |
| `vector.adapterServiceDNS` | string | 模板生成 | `scrapeMode=adapter` 时使用 |
| `vector.scrapeEndpoints` | list | `[]` | `scrapeMode=endpoints` 时必填 |
| `vector.globalPrometheusRemoteWriteEndpoint` | string | `"http://global-monitoring-prometheus.kubesphere-logging-system.svc:9090/api/v1/write"` | **必填** Global Prometheus Remote Write 地址 |
| `vector.honorLabels` | bool | `true` | 保留原始标签 |
| `vector.healthcheck.enabled` | bool | `false` | Remote Write 健康检查（默认关闭） |
| `vector.buffer.enabled` | bool | `true` | 是否启用本地缓冲 |
| `vector.buffer.maxSizeBytes` | int | `268435488` | 缓冲大小上限 |
| `vector.staticMetrics.enabled` | bool | `false` | 是否发送测试探针（仅测试） |
| `vector.staticMetrics.intervalSeconds` | int | `30` | 测试探针发送间隔 |
| `vector.staticMetrics.namespace` | string | `"global_support_test"` | 测试探针 namespace 标签 |

### 部署与资源

| 参数 | 类型 | 默认值 | 说明 |
| --- | --- | --- | --- |
| `replicaCount` | int | `1` | Pod 副本数 |
| `image.registry` | string | `"docker.io"` | 镜像仓库 |
| `image.repository` | string | `"birdhk/region-adapter"` | 镜像名 |
| `image.tag` | string | `"main"` | 镜像标签 |
| `image.pullPolicy` | string | `"Always"` | 拉取策略 |
| `imagePullSecrets` | list | `[]` | Pod 镜像拉取 Secret |
| `service.type` | string | `"ClusterIP"` | Service 类型 |
| `service.port` | int | `8080` | Service 端口 |
| `resources` | object | `{}` | CPU / 内存资源限制 |
| `serviceAccount.create` | bool | `true` | 是否创建 ServiceAccount |
| `serviceAccount.annotations` | object | `{}` | ServiceAccount 注解 |
| `serviceAccount.name` | string | `""` | 自定义 ServiceAccount 名称 |
| `nameOverride` | string | `""` | 资源名称短名覆盖 |
| `fullnameOverride` | string | `""` | 资源全名覆盖 |

### 最小安装命令

```bash
helm upgrade --install region-adapter ./deploy/region-adapter \
  --namespace kubesphere-logging-system \
  --set region-adapter.config.region=<your-region> \
  --set region-adapter.config.prometheusBaseURL=<region-monitoring-query-url> \
  --set region-adapter.vector.globalPrometheusRemoteWriteEndpoint=<global-prometheus-write-endpoint>
```

完整的启用/关闭场景说明和推荐配置请参考根目录 [`README.md`](../README.md)。
