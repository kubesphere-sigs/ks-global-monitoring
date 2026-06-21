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


## 配置说明

Region Adapter 扩展通过 `values.yaml` 中的 `region-adapter` 键配置。下面是每个主要配置项的用途、启用/关闭场景和配置示例。

### 全局镜像与调度 (`global`)

| 配置项 | 作用 | 启用 / 关闭场景 | 配置示例 |
| --- | --- | --- | --- |
| `global.imageRegistry` | 为所有镜像指定统一镜像仓库前缀 | 当使用私有镜像仓库或镜像需要统一前缀时启用；留空时使用各组件自己的仓库 | `"docker.io"` |
| `global.imagePullSecrets` | Pod 拉取镜像时使用的 Secret 列表 | 私有仓库需要认证时启用；公共仓库可关闭 | `[{ name: regcred }]` |
| `global.nodeSelector` | 控制所有 Pod 调度的节点标签 | 需要将组件调度到指定节点池时启用；默认无需调度约束时关闭 | `{ kubernetes.io/os: linux }` |

### Region Adapter 运行时 (`region-adapter.config`)

| 配置项 | 作用 | 启用 / 关闭场景 | 配置示例 |
| --- | --- | --- | --- |
| `config.region` | 当前 Region 的唯一身份标识，会作为所有指标的 `region` 标签 | **必须启用**，且每个 Region 取值必须全局唯一、重启后保持稳定 | `"region-a"` |
| `config.queryBackendType` | 指定后端查询层类型 | 目前固定为 `kubesphere-global-monitoring`，无需修改 | `"kubesphere-global-monitoring"` |
| `config.prometheusBaseURL` | Region 统一监控查询层地址（Thanos Query / Whizard Gateway） | **必须启用**，需指向实际可访问的查询服务 | `"http://gateway-whizard-operated.kubesphere-monitoring-system.svc:9090"` |
| `config.queryTimeout` | 单次 PromQL 查询超时时间 | Region 数据量大或网络延迟高时适当增大；通常保持默认 | `"30s"` |
| `config.collectInterval` | 指标采集周期 | 数据实时性要求高时调小（如 15s）；希望降低查询负载时调大（如 60s） | `"30s"` |
| `config.freshnessThreshold` | 判断指标是否过期的阈值，默认 3 倍采集周期 | 网络/查询不稳定时可适当放宽；正常情况下保持默认 | `"90s"` |
| `config.listenAddress` | Region Adapter 进程监听的地址和端口 | 仅在容器内特殊端口需求时修改；一般保持 `:8080` | `":8080"` |
| `config.metricsPath` | 暴露 Prometheus 指标的路径 | 需要与 Vector 抓取路径一致；通常保持 `/metrics` | `"/metrics"` |
| `config.metricGroups` | 每个采集周期收集的指标组列表 | 根据 Region 需要展示的面板启用对应组；不需要的组可删除以减少查询负载 | 见默认值 |

**`config.metricGroups` 可选项：**

- `platform_overview`：平台总览 CPU / 内存 / 集群数量
- `zone_resources`：Zone 资源分布
- `cluster_resources`：Cluster 资源摘要
- `node_summary`：节点资源摘要
- `control_plane`：etcd / API server / scheduler 控制面板
- `workspace_usage`：Workspace 聚合用量
- `namespace_usage`：Namespace 聚合用量
- `resource_listing`：资源清单类指标（如不需要可关闭）

### Vector 集成 (`region-adapter.vector`)

| 配置项 | 作用 | 启用 / 关闭场景 | 配置示例 |
| --- | --- | --- | --- |
| `vector.enabled` | 是否创建 Vector Aggregator Secret，开启抓取和 Remote Write | **必须启用**（phase-1 默认路径）；仅在独立测试 Adapter 抓取时可关闭 | `true` |
| `vector.secretName` | 生成的 Vector Secret 名称 | 当同一命名空间部署多套配置需要避免冲突时修改；一般保持默认 | `"region-adapter-metrics"` |
| `vector.namespace` | Vector Secret 所在的命名空间 | 必须与现有 Vector Aggregator 部署命名空间一致 | `"kubesphere-logging-system"` |
| `vector.scrapeIntervalSeconds` | Vector 抓取 `/metrics` 的间隔 | 与 `collectInterval` 保持一致即可；希望降低流量时调大 | `30` |
| `vector.scrapeMode` | 抓取来源：`adapter` 抓取 Region Adapter；`endpoints` 抓取自定义端点 | 正常运行选 `adapter`；仅做 Remote Write 路径验证可选 `endpoints` | `"adapter"` |
| `vector.adapterServiceDNS` | Region Adapter 在集群内的 DNS 地址 | `scrapeMode` 为 `adapter` 时启用；通常使用模板自动生成 | `"region-adapter.kubesphere-logging-system.svc:8080"` |
| `vector.scrapeEndpoints` | `scrapeMode` 为 `endpoints` 时的目标列表 | 仅验证 Remote Write 路径时配置；生产保持空列表 | `[]` |
| `vector.globalPrometheusRemoteWriteEndpoint` | Global Prometheus Remote Write 接收地址 | **必须启用**，需指向 Global 集群可访问的地址 | `"http://<global-ip>:31789/api/v1/write"` |
| `vector.honorLabels` | 保留 Adapter 原始指标的标签 | 必须启用，否则 `region` 等关键标签会被 Vector 覆盖 | `true` |
| `vector.healthcheck.enabled` | 是否开启 Remote Write sink 健康检查 | 默认关闭，因为 Remote Write 接口对 GET 返回 405；除非 Vector 版本支持才开启 | `false` |
| `vector.buffer.enabled` | 是否开启本地磁盘缓冲 | 网络到 Global 不稳定时强烈建议启用；测试环境可关闭 | `true` |
| `vector.buffer.maxSizeBytes` | 本地缓冲最大字节数 | 启用缓冲时根据 Region 数据量调整 | `268435488` |
| `vector.staticMetrics.enabled` | 是否发送一个测试探针指标 | **仅用于 Remote Write 路径测试**；生产必须关闭 | `false` |
| `vector.staticMetrics.intervalSeconds` | 测试探针发送间隔 | 开启 `staticMetrics` 时配置 | `30` |
| `vector.staticMetrics.namespace` | 测试探针指标附加的 namespace 标签 | 开启 `staticMetrics` 时配置 | `"global_support_test"` |

### 部署与资源 (`region-adapter` 其它字段)

| 配置项 | 作用 | 启用 / 关闭场景 | 配置示例 |
| --- | --- | --- | --- |
| `region-adapter.replicaCount` | Region Adapter Pod 副本数 | phase-1 推荐 1；多副本会重复查询，暂不建议 | `1` |
| `region-adapter.image` | Region Adapter 镜像信息 | 使用私有镜像或指定固定版本时修改 | 见默认值 |
| `region-adapter.imagePullSecrets` | Region Adapter Pod 专属拉取 Secret | 与 `global.imagePullSecrets` 用法相同，覆盖或补充时启用 | `[]` |
| `region-adapter.service` | Service 类型和端口 | 默认 ClusterIP 即可；仅特殊访问需求时改为 NodePort | 见默认值 |
| `region-adapter.resources` | CPU / 内存请求和限制 | 生产环境必须设置，防止资源抢占 | `{ limits: { cpu: 500m, memory: 256Mi } }` |
| `region-adapter.serviceAccount` | 是否创建 ServiceAccount | 默认启用；若复用已有 SA 可设置 `create: false` | 见默认值 |

### 最小生产配置示例

```yaml
global:
  imagePullSecrets:
    - name: harbor-secret

region-adapter:
  image:
    tag: "v0.1.3"
  resources:
    limits:
      cpu: 1000m
      memory: 512Mi
    requests:
      cpu: 100m
      memory: 128Mi
  config:
    region: "region-a"
    prometheusBaseURL: "http://gateway-whizard-operated.kubesphere-monitoring-system.svc:9090"
    queryTimeout: 30s
    collectInterval: 30s
    metricGroups:
      - platform_overview
      - zone_resources
      - cluster_resources
      - node_summary
      - control_plane
      - workspace_usage
      - namespace_usage
  vector:
    globalPrometheusRemoteWriteEndpoint: "http://<global-node-ip>:31789/api/v1/write"
    buffer:
      enabled: true
      maxSizeBytes: 268435488
```

更多细节请参考 [`charts/region-adapter/values.yaml`](charts/region-adapter/values.yaml) 和 [`charts/region-adapter/README.md`](charts/region-adapter/README.md)。
