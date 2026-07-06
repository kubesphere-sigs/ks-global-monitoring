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

## Install From Published Chart

正式部署使用发布到 OCI registry 的 Helm chart：

```bash
helm upgrade --install global-monitoring \
  oci://hub.kubesphere.com.cn/global-monitoring/global-monitoring \
  --version <chart-version> \
  --namespace kubesphere-monitoring-system --create-namespace \
  --set prometheus.service.type=NodePort \
  --set prometheus.service.nodePort=31789
```

如果 OCI registry 需要认证，请先执行：

```bash
helm registry login hub.kubesphere.com.cn
```

`charts/global-monitoring` 只用于本地开发、渲染检查或未发布版本验证。

KubeSphere/Nexus 环境必须保持 `globalApiServer.apiService.enabled=true`（chart 默认值）。
否则不会创建 Nexus `APIService`，Nexus 也就无法代理转发
`/kapis/global-monitoring.kubesphere.io/v1alpha1/*` 到 Global API Server。

### Remote Write Endpoint

Global Prometheus is exposed as a `NodePort` Service on fixed port `31789` by
default so fleet-side Vector Aggregators can reach the Remote Write receiver.

Configure each fleet-side Vector Aggregator to remote_write to:

```
http://<global-cluster-node-ip>:31789/api/v1/write
```

To use a different NodePort or switch to `ClusterIP`/`LoadBalancer`, override
`prometheus.service` when installing:

```bash
helm upgrade --install global-monitoring \
  oci://hub.kubesphere.com.cn/global-monitoring/global-monitoring \
  --version <chart-version> \
  --namespace kubesphere-monitoring-system --create-namespace \
  --set prometheus.service.type=NodePort \
  --set prometheus.service.nodePort=31789
```

For production, prefer `LoadBalancer` or a private network endpoint.


## 配置说明

Global Monitoring 扩展通过 `values.yaml` 中的 `global-monitoring` 键配置。下面是每个主要配置项的用途、启用/关闭场景和配置示例。

### 全局镜像与调度 (`global`)

| 配置项 | 作用 | 启用 / 关闭场景 | 配置示例 |
| --- | --- | --- | --- |
| `global.imageRegistry` | 为所有镜像指定统一镜像仓库前缀 | 使用私有镜像仓库时启用；留空时使用各组件自己的仓库 | `"docker.io"` |
| `global.imagePullSecrets` | Pod 拉取镜像时使用的 Secret 列表 | 私有仓库需要认证时启用；公共仓库可关闭 | `[{ name: regcred }]` |
| `global.nodeSelector` | 控制所有 Pod 调度的节点标签 | 需要将组件调度到指定节点池时启用；默认无需调度约束时关闭 | `{ kubernetes.io/os: linux }` |

### Global API Server (`global-monitoring.globalApiServer`)

| 配置项 | 作用 | 启用 / 关闭场景 | 配置示例 |
| --- | --- | --- | --- |
| `globalApiServer.enabled` | 是否部署 Global API Server | 需要提供 Global 查询接口时启用；仅需要 Prometheus 接收端时可关闭 | `true` |
| `globalApiServer.replicaCount` | API Server Pod 副本数 | 生产环境可配置 2 以上保证高可用；单节点测试可保持 1 | `1` |
| `globalApiServer.apiService.enabled` | 是否创建 Nexus APIService | KubeSphere/Nexus 代理访问 `/kapis/global-monitoring.kubesphere.io/v1alpha1` 的必要条件；只有无 Nexus CRD 的纯 K8s 直连场景才关闭 | `true` |
| `globalApiServer.image` | API Server 镜像信息 | 使用私有镜像或固定版本时修改 | 见默认值 |
| `globalApiServer.service` | Service 类型、端口和可选固定 NodePort | 默认 ClusterIP；若需外部访问可改为 NodePort / LoadBalancer | 见默认值 |
| `globalApiServer.resources` | CPU / 内存请求和限制 | 生产环境必须设置 | `{ limits: { cpu: 500m, memory: 256Mi } }` |
| `globalApiServer.config.listenAddress` | API Server 监听地址 | 容器内特殊端口需求时修改 | `":8080"` |
| `globalApiServer.config.prometheusUrl` | API Server 查询的 Global Prometheus 地址 | 默认自动生成本 chart 部署的 Prometheus 地址；Prometheus 独立部署时必须指定 | `"http://global-monitoring-prometheus:9090"` |
| `globalApiServer.config.queryTimeout` | PromQL 查询超时时间 | 数据量大或网络延迟高时适当增大 | `"30s"` |
| `globalApiServer.config.apiPrefix` | API 路由前缀 | 与 KubeSphere Gateway 路由约定保持一致；通常无需修改 | `"/kapis/global-monitoring.kubesphere.io/v1alpha1"` |
| `globalApiServer.probes.liveness` | 存活探针配置 | 默认使用 `/healthz`，避免与对外 `apiPrefix` 配置漂移 | 见默认值 |
| `globalApiServer.probes.readiness` | 就绪探针配置 | 默认使用 `/readyz`，避免与对外 `apiPrefix` 配置漂移 | 见默认值 |

Global API Server 同时注册 `globalApiServer.config.apiPrefix` 下的完整路径和去掉该前缀后的根路径。
因此经由 KubeSphere API Server 转发并剥离 `/kapis/global-monitoring.kubesphere.io/v1alpha1` 后，请求 `/workspaces`、`/overview` 等路径仍会命中同一组接口。
Chart 默认探针使用根路径 `/healthz` 和 `/readyz`，因为这两个路径不依赖对外 API group 前缀。
当 `globalApiServer.apiService.enabled=true` 时，chart 会创建 `extension.nexus.kubesphere.io/v1alpha1` 的 `APIService`，注册 `global-monitoring.kubesphere.io/v1alpha1` 到 Global API Server Service。这是 Nexus 代理转发 `/kapis/global-monitoring.kubesphere.io/v1alpha1/*` 请求的必要资源。

安装后可验证 APIService 是否注册到正确后端：

```bash
kubectl get apiservice.extension.nexus.kubesphere.io \
  v1alpha1.global-monitoring.kubesphere.io \
  -o jsonpath='{.spec.url}{"\n"}'
```

输出应指向当前 release namespace 下的 Global API Server Service，例如
`http://global-monitoring-api-server.kubesphere-monitoring-system.svc:8080`。

当 `globalApiServer.service.type=NodePort` 时，也可以显式指定 `globalApiServer.service.nodePort`。
若留空，则由 Kubernetes 自动分配 NodePort 端口。

### Global Prometheus (`global-monitoring.prometheus`)

| 配置项 | 作用 | 启用 / 关闭场景 | 配置示例 |
| --- | --- | --- | --- |
| `prometheus.enabled` | 是否部署 Global Prometheus | 使用该 chart 作为 Global 指标存储时启用；复用外部 Prometheus 时可关闭 | `true` |
| `prometheus.replicaCount` | Prometheus Pod 副本数 | 注意 Prometheus 无原生高可用，多副本会重复存储数据；测试 1 个即可 | `1` |
| `prometheus.image` | Prometheus 镜像信息 | 需要固定版本或私有镜像时修改 | 见默认值 |
| `prometheus.service.type` | Prometheus Service 类型 | fleet 侧 Vector 需要访问 Remote Write 接收端时，用 `NodePort` 或 `LoadBalancer`；仅内部访问用 `ClusterIP` | `"NodePort"` |
| `prometheus.service.port` | Service 端口 | 一般保持 9090 | `9090` |
| `prometheus.service.nodePort` | 固定 NodePort 端口 | `service.type=NodePort` 时启用；必须在 30000-32767 范围内且不与集群冲突 | `31789` |
| `prometheus.retention` | 数据保留时长 | 根据 Global 侧存储容量和合规要求调整 | `"15d"` |
| `prometheus.resources` | CPU / 内存请求和限制 | 生产环境必须设置 | `{ limits: { cpu: 1000m, memory: 2Gi } }` |
| `prometheus.enableRemoteWriteReceiver` | 开启 Remote Write 接收端 | **必须启用**，否则 fleet 侧 Vector 无法写入指标 | `true` |
| `prometheus.remoteWrite.relabelOnlyGlobal` | 仅保留 `global_*` 指标 | **必须启用**，防止 raw pod/container 指标进入 Global Prometheus | `true` |
| `prometheus.tls.enabled` | Prometheus 是否启用 TLS | 生产跨网络传输建议启用；内网测试可关闭 | `false` |
| `prometheus.tls.certSecretName` | 包含 `tls.crt`、`tls.key`、`ca.crt` 的 Secret 名称 | `tls.enabled=true` 时必填 | `"prometheus-tls"` |
| `prometheus.persistence.enabled` | 是否使用 PVC 持久化 TSDB | **生产必须启用**，否则数据随 Pod 重建丢失；测试可关闭 | `false` |
| `prometheus.persistence.storageClass` | PVC StorageClass | 启用持久化时指定 | `"standard"` |
| `prometheus.persistence.accessMode` | PVC 访问模式 | 单副本使用 ReadWriteOnce | `"ReadWriteOnce"` |
| `prometheus.persistence.size` | PVC 大小 | 根据数据保留时长和 fleet 数量估算 | `"10Gi"` |

### 最小生产配置示例

```yaml
global:
  imagePullSecrets:
    - name: harbor-secret

global-monitoring:
  globalApiServer:
    image:
      tag: "v0.2.0"
    resources:
      limits:
        cpu: 500m
        memory: 256Mi
      requests:
        cpu: 100m
        memory: 128Mi
    config: {}

  prometheus:
    image:
      tag: "v2.53.0"
    service:
      type: NodePort
      nodePort: 31789
    retention: "30d"
    resources:
      limits:
        cpu: 2000m
        memory: 4Gi
      requests:
        cpu: 500m
        memory: 1Gi
    enableRemoteWriteReceiver: true
    remoteWrite:
      relabelOnlyGlobal: true
    persistence:
      enabled: true
      storageClass: "standard"
      size: 50Gi
```

更多细节请参考 [`charts/global-monitoring/values.yaml`](charts/global-monitoring/values.yaml) 和 [`charts/global-monitoring/README.md`](charts/global-monitoring/README.md)。
