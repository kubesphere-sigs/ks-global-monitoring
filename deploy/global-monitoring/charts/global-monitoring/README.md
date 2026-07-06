# Global Monitoring Plugin Packaging

This directory contains the deployable plugin packaging for the Global side.

## Contents

- Helm chart (`Chart.yaml`, `values.yaml`, `templates/`)
- Extension metadata (`extension.yaml`)
- Permissions (`permissions.yaml`)
- Static assets (`static/`)

## Install

```bash
helm upgrade --install global-monitoring \
  oci://hub.kubesphere.com.cn/global-monitoring/global-monitoring \
  --version <chart-version> \
  --namespace kubesphere-monitoring-system --create-namespace
```

安装后会创建：

- Global API Server Deployment / Service
- Global Prometheus Deployment / Service
- ConfigMap、PVC（可选）
- ServiceAccount 与 RBAC

Global Prometheus 默认以 `NodePort` 暴露固定端口 `31789`，供 fleet 侧 Vector Aggregator 写入 Remote Write。
生产环境建议改为 `LoadBalancer` 或私有网络入口。

如果 OCI registry 需要认证，请先执行：

```bash
helm registry login hub.kubesphere.com.cn
```

本地源码路径 `deploy/global-monitoring/charts/global-monitoring` 只用于开发、
渲染检查或未发布版本验证。

## 配置参数表

该 chart 的 values 直接使用下列表中的配置键。只有通过 extension package 根目录
安装时，才需要把这些配置放在 `global-monitoring` 键下。

### 全局配置 (`global`)

| 参数 | 类型 | 默认值 | 说明 |
| --- | --- | --- | --- |
| `global.imageRegistry` | string | `""` | 统一镜像仓库前缀 |
| `global.imagePullSecrets` | list | `[]` | 全局镜像拉取 Secret |
| `global.nodeSelector` | object | `{}` | 全局 Pod 节点选择器 |
| `global.clusterInfo` | object | `{}` | 集群信息占位 |

### Global API Server (`globalApiServer`)

| 参数 | 类型 | 默认值 | 说明 |
| --- | --- | --- | --- |
| `globalApiServer.enabled` | bool | `true` | 是否部署 Global API Server |
| `globalApiServer.replicaCount` | int | `1` | Pod 副本数 |
| `globalApiServer.apiService.enabled` | bool | `true` | 是否创建 Nexus APIService，将 `/kapis/global-monitoring.kubesphere.io/v1alpha1` 转发到 Global API Server |
| `globalApiServer.image.registry` | string | `"docker.io"` | 镜像仓库 |
| `globalApiServer.image.repository` | string | `"birdhk/global-apiserver"` | 镜像名 |
| `globalApiServer.image.tag` | string | `"main"` | 镜像标签 |
| `globalApiServer.image.pullPolicy` | string | `"Always"` | 拉取策略 |
| `globalApiServer.service.type` | string | `"ClusterIP"` | Service 类型 |
| `globalApiServer.service.port` | int | `8080` | Service 端口 |
| `globalApiServer.service.nodePort` | int/null | `null` | `service.type=NodePort` 时可选的固定 NodePort |
| `globalApiServer.resources` | object | `{}` | CPU / 内存资源限制 |
| `globalApiServer.config.listenAddress` | string | `":8080"` | 监听地址 |
| `globalApiServer.config.prometheusUrl` | string | `""` | Global Prometheus 查询地址，留空自动生成 |
| `globalApiServer.config.queryTimeout` | string | `"30s"` | PromQL 查询超时 |
| `globalApiServer.config.apiPrefix` | string | `"/kapis/global-monitoring.kubesphere.io/v1alpha1"` | API 路由前缀 |
| `globalApiServer.probes.liveness.enabled` | bool | `true` | 是否启用存活探针；默认路径为 `/healthz` |
| `globalApiServer.probes.readiness.enabled` | bool | `true` | 是否启用就绪探针；默认路径为 `/readyz` |

Global API Server 同时注册 `globalApiServer.config.apiPrefix` 下的完整路径和去掉该前缀后的根路径。
因此经由 KubeSphere API Server 转发并剥离 `/kapis/global-monitoring.kubesphere.io/v1alpha1` 后，请求 `/workspaces`、`/overview` 等路径仍会命中同一组接口。
Chart 默认探针使用根路径 `/healthz` 和 `/readyz`，因为这两个路径不依赖对外 API group 前缀。
当 `globalApiServer.apiService.enabled=true` 时，chart 会创建 `extension.nexus.kubesphere.io/v1alpha1` 的 `APIService`，注册 `global-monitoring.kubesphere.io/v1alpha1` 到 Global API Server Service。

### Global Prometheus (`prometheus`)

| 参数 | 类型 | 默认值 | 说明 |
| --- | --- | --- | --- |
| `prometheus.enabled` | bool | `true` | 是否部署 Global Prometheus |
| `prometheus.replicaCount` | int | `1` | Pod 副本数 |
| `prometheus.image.registry` | string | `"docker.io"` | 镜像仓库 |
| `prometheus.image.repository` | string | `"prom/prometheus"` | 镜像名 |
| `prometheus.image.tag` | string | `"v2.53.0"` | 镜像标签 |
| `prometheus.image.pullPolicy` | string | `"IfNotPresent"` | 拉取策略 |
| `prometheus.service.type` | string | `"NodePort"` | Service 类型 |
| `prometheus.service.port` | int | `9090` | Service 端口 |
| `prometheus.service.nodePort` | int | `31789` | 固定 NodePort |
| `prometheus.retention` | string | `"15d"` | 数据保留时长 |
| `prometheus.resources` | object | `{}` | CPU / 内存资源限制 |
| `prometheus.enableRemoteWriteReceiver` | bool | `true` | 是否开启 Remote Write 接收 |
| `prometheus.remoteWrite.relabelOnlyGlobal` | bool | `true` | 仅保留 `global_*` 指标 |
| `prometheus.tls.enabled` | bool | `false` | 是否启用 TLS |
| `prometheus.tls.certSecretName` | string | `""` | TLS 证书 Secret 名称 |
| `prometheus.persistence.enabled` | bool | `false` | 是否使用 PVC 持久化 |
| `prometheus.persistence.storageClass` | string | `""` | PVC StorageClass |
| `prometheus.persistence.accessMode` | string | `"ReadWriteOnce"` | PVC 访问模式 |
| `prometheus.persistence.size` | string | `"10Gi"` | PVC 大小 |

### 通用部署参数

| 参数 | 类型 | 默认值 | 说明 |
| --- | --- | --- | --- |
| `nameOverride` | string | `""` | 资源名称短名覆盖 |
| `fullnameOverride` | string | `""` | 资源全名覆盖 |
| `imagePullSecrets` | list | `[]` | 子 chart 镜像拉取 Secret |

### 最小安装命令

```bash
helm upgrade --install global-monitoring \
  oci://hub.kubesphere.com.cn/global-monitoring/global-monitoring \
  --version <chart-version> \
  --namespace kubesphere-monitoring-system --create-namespace \
  --set prometheus.service.type=NodePort \
  --set prometheus.service.nodePort=31789
```

### 生产推荐要点

- `prometheus.enableRemoteWriteReceiver` 和 `prometheus.remoteWrite.relabelOnlyGlobal` 必须保持启用，这是 phase-1 架构的硬性约束。
- 生产环境务必开启 `prometheus.persistence.enabled` 并配置合适的 StorageClass 和容量，否则 TSDB 数据会在 Pod 重建后丢失。
- 跨网络安全场景建议启用 `prometheus.tls.enabled` 并提供有效 TLS Secret。

完整的启用/关闭场景说明和推荐配置请参考根目录 [`README.md`](../README.md)。
