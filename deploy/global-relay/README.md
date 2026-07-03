# Global Relay Extension

This directory is the KubeSphere extension package for the Region side.

It deploys a standalone Global Relay per Region that:

- Evaluates recording rules against the Region unified monitoring query layer
- Remote-writes `global_*` summary metrics directly to Global Prometheus
- Provides an optional side-path that can replace `region-adapter + vector-aggregator` with `Global Relay + remote_write`
- Recreates fleet adapter status signals for Global API fleet health

The existing adapter path remains the fallback. This extension only changes the
optional `deploy/global-relay` package.

## Structure

- `extension.yaml`: KubeSphere extension metadata
- `permissions.yaml`: installer permissions
- `values.yaml`: extension root values for the `global-relay` subchart
- `static/`: extension static assets
- `charts/global-relay/`: Helm chart source

## Development

```bash
helm template global-relay charts/global-relay \
  --set config.fleet=<your-fleet> \
  --set config.queryEndpoint=<region-monitoring-query-url> \
  --set config.remoteWriteEndpoint=<global-prometheus-write-endpoint>
```

### Testing with NodePort

If Global Prometheus is exposed via NodePort (for example `31789`), set the
remote write endpoint to one of the Global cluster node IPs:

```bash
helm template global-relay charts/global-relay \
  --set config.fleet=fleet-a \
  --set config.remoteWriteEndpoint=http://<global-node-ip>:31789/api/v1/write
```

## 配置说明

### 全局镜像与调度 (`global`)

| 配置项 | 作用 | 启用 / 关闭场景 | 配置示例 |
| --- | --- | --- | --- |
| `global.imageRegistry` | 为所有镜像指定统一镜像仓库前缀 | 当使用私有镜像仓库或镜像需要统一前缀时启用；留空时使用各组件自己的仓库 | `"docker.io"` |
| `global.imagePullSecrets` | Pod 拉取镜像时使用的 Secret 列表 | 私有仓库需要认证时启用；公共仓库可关闭 | `[{ name: regcred }]` |
| `global.nodeSelector` | 控制所有 Pod 调度的节点标签 | 需要将组件调度到指定节点池时启用；默认无需调度约束时关闭 | `{ kubernetes.io/os: linux }` |

### Global Relay 运行时 (`global-relay.config`)

| 配置项 | 作用 | 启用 / 关闭场景 | 配置示例 |
| --- | --- | --- | --- |
| `config.fleet` | 当前上报范围的唯一身份标识，采用其他团队常用的 `fleet` 术语，并作为所有指标的 `fleet` 标签输出 | **必须启用**，且取值必须全局唯一、重启后保持稳定 | `"fleet-a"` |
| `config.queryEndpoint` | Region 统一监控查询层地址（Thanos Query / Whizard Gateway） | **必须启用**，需指向实际可访问的查询服务 | `"http://gateway-whizard-operated.kubesphere-monitoring-system.svc:9090"` |
| `config.remoteWriteEndpoint` | Global Prometheus Remote Write 接收地址 | **必须启用**，需指向 Global 集群可访问的地址 | `"http://<global-ip>:31789/api/v1/write"` |
| `config.evaluationInterval` | 规则评估周期 | 数据实时性要求高时调小（如 15s）；希望降低查询负载时调大（如 60s） | `"30s"` |
| `config.ruleGroups` | 启用的规则组列表 | 根据 Region 需要展示的面板启用对应组；不需要的组可删除以减少查询负载 | 见默认值 |
| `config.compatibilityMetricsRules` | 是否生成兼容性状态指标，供 Global API 判断 Region 健康状态 | **建议启用**；依赖 Region 侧能够抓到 Global Relay runtime metrics | `true` |

**`config.ruleGroups` 可选项：**

- `platform_overview`：平台总览 CPU / 内存 / 集群数量
- `cluster_resources`：Cluster 资源分布
- `cluster_resources`：Cluster 资源摘要
- `node_summary`：节点资源摘要
- `control_plane`：etcd / API server / scheduler 控制面板
- `workspace_usage`：Workspace 聚合用量
- `namespace_usage`：Namespace 聚合用量
- `resource_listing`：资源清单类指标（如不需要可关闭）
- `alert_summary`：可显式启用的当前 `ALERTS` 告警样本副本；默认关闭，因为告警中心不属于 Phase 1 范围

`workspace_usage` 当前除 CPU / 内存 / PVC / Pod / Namespace / 常驻工作负载
摘要外，还会产出 workspace 级 ResourceQuota hard/used 摘要、Pod OOMKilled
摘要和对象总数：

- Deployment
- StatefulSet
- DaemonSet
- Job
- CronJob
- Service
- Route（Phase 1 由 Ingress 指标提供）

当前口径说明：

- workspace / namespace 的持久化存储字段采用 PVC 语义：
  - used = `kubelet_volume_stats_used_bytes`
  - requested = `kube_persistentvolumeclaim_resource_requests_storage_bytes`
- `emptyDir`、`hostPath`、容器 writable layer 等临时或非 PVC 存储不纳入 PVC 统计；如需统计应新增独立的 `ephemeral_storage_*` 或 container filesystem 指标
- 对象存储和独立文件存储当前不产出 workspace 指标；不能用 PVC 指标冒充对象存储或产品层文件存储
- region / cluster 的磁盘字段采用 node filesystem 语义：
  - region disk = `global_fleet_disk_used_bytes` / `global_fleet_disk_capacity_bytes`
  - cluster disk = `global_cluster_disk_used_bytes` / `global_cluster_disk_capacity_bytes`
- region storage 字段继续保留，用于兼容已有 API 和前端查询；workspace / namespace 不再新增 `storage_*` 指标
- namespace 入/出站流量当前不在 Phase 1 内，因为 Region 查询层没有稳定的 namespace 级网络源指标

### Remote Write (`global-relay.config.remoteWrite`)

| 配置项 | 作用 | 启用 / 关闭场景 | 配置示例 |
| --- | --- | --- | --- |
| `remoteWrite.externalLabels` | 附加到 Global Relay 的额外外部标签 | 仅在需要补充 `tenant`、`environment` 等标签时启用；`fleet` 会自动从 `config.fleet` 注入 | `{ tenant: "team-a" }` |
| `remoteWrite.writeTimeout` | 单次 Remote Write 请求超时时间 | 网络延迟大时适当增大 | `"30s"` |
| `remoteWrite.maxSamplesPerSend` | 单次 Remote Write 最大样本数 | 数据量大时调大 | `2000` |
| `remoteWrite.maxShards` | Remote Write 最大并发分片数 | 数据量大时调大 | `10` |
| `remoteWrite.minShards` | Remote Write 最小并发分片数 | 通常保持 1 | `1` |

### Runtime Metrics 抓取 (`global-relay.metrics`)

| 配置项 | 作用 | 启用 / 关闭场景 | 配置示例 |
| --- | --- | --- | --- |
| `metrics.enabled` | 是否创建 `ServiceMonitor`，让 Region 统一监控抓取 Global Relay `/metrics` | **建议启用**；关闭后业务指标仍可写入 Global，但 adapter 兼容状态指标会退化 | `true` |
| `metrics.interval` | 抓取周期 | 希望更快感知 Ruler 状态时调小 | `"30s"` |
| `metrics.scrapeTimeout` | 抓取超时 | Region 监控访问较慢时调大 | `"10s"` |
| `metrics.additionalLabels` | 追加到 `ServiceMonitor` 的标签 | 需要被特定 Prometheus Operator 选择时启用 | `{ release: prometheus }` |

### 部署与资源 (`global-relay` 其它字段)

| 配置项 | 作用 | 启用 / 关闭场景 | 配置示例 |
| --- | --- | --- | --- |
| `global-relay.replicaCount` | Global Relay Pod 副本数 | 推荐 1；多副本会重复计算和写入，暂不建议 | `1` |
| `global-relay.image` | Global Relay 镜像信息 | 使用私有镜像或指定固定版本时修改 | 见默认值 |
| `global-relay.service` | Service 类型和端口 | 默认 ClusterIP 即可；仅特殊访问需求时改为 NodePort | 见默认值 |
| `global-relay.resources` | CPU / 内存请求和限制 | 生产环境必须设置，防止资源抢占 | `{ limits: { cpu: 500m, memory: 512Mi } }` |
| `global-relay.serviceAccount` | 是否创建 ServiceAccount | 默认启用；若复用已有 SA 可设置 `create: false` | 见默认值 |

### 最小生产配置示例

```yaml
global:
  imagePullSecrets:
    - name: harbor-secret

global-relay:
  image:
    tag: "v0.37.1"
  resources:
    limits:
      cpu: 1000m
      memory: 1Gi
    requests:
      cpu: 100m
      memory: 256Mi
  config:
    fleet: "fleet-a"
    queryEndpoint: "http://gateway-whizard-operated.kubesphere-monitoring-system.svc:9090"
    remoteWriteEndpoint: "http://<global-node-ip>:31789/api/v1/write"
    evaluationInterval: 30s
    ruleGroups:
      - platform_overview
      - cluster_resources
      - node_summary
      - control_plane
      - workspace_usage
      - namespace_usage
    compatibilityMetricsRules: true
    remoteWrite:
      externalLabels:
        tenant: "team-a"
      writeTimeout: 30s
      maxSamplesPerSend: 2000
  metrics:
    enabled: true
    interval: 30s
    scrapeTimeout: 10s
```

更多细节请参考 [`charts/global-relay/values.yaml`](charts/global-relay/values.yaml) 和 [`charts/global-relay/README.md`](charts/global-relay/README.md)。
