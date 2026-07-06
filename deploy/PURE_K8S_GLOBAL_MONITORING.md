# 纯 Kubernetes Global Monitoring 部署指南

本文档说明如何把 Global Monitoring 部署到一个纯 Kubernetes 集群上，同时在
KubeSphere Region 集群中使用 Global Relay 作为默认指标上报路径。

注意：本文档只适用于不经过 Nexus 的直连、port-forward 或自建 Ingress/Gateway
访问方式。若 Global 集群实际是 KubeSphere/Nexus 环境，不能关闭
`globalApiServer.apiService.enabled`，否则 Nexus 无法代理转发
`/kapis/global-monitoring.kubesphere.io/v1alpha1/*` 请求。

适用场景：

- Global 集群不是 KubeSphere 集群。
- Global 集群没有 `extension.nexus.kubesphere.io/v1alpha1` `APIService` CRD。
- Global API Server 通过直连、port-forward、Ingress 或自建网关访问，不通过 Nexus
  代理。
- Region 集群仍然是 KubeSphere 环境。
- Region 侧使用当前仓库默认路径：`global-relay`。

## 1. 架构

```text
KubeSphere Region 集群
  └─ global-relay
       ├─ 查询 Region unified monitoring / Whizard Gateway
       ├─ 执行固定 recording rules
       └─ remote_write global_* 摘要指标
             │
             ▼
纯 Kubernetes Global 集群
  └─ global-monitoring Helm chart
       ├─ Global Prometheus
       │    └─ 通过 /api/v1/write 接收 Remote Write
       └─ Global API Server
            └─ 查询 Global Prometheus 并提供产品 API
```

核心边界：

- Global 集群只部署 Global Prometheus 和 Global API Server。
- Region 集群仍然需要 KubeSphere global monitoring 能力和 Global Relay。
- Global API Server 只做查询，不提供自定义指标写入接口。
- Global Prometheus 只存储 `global_*` 摘要指标，不存储完整 pod 或 container
  原始指标。

## 2. 前置条件

### 2.1 Global 纯 Kubernetes 集群

- Kubernetes 1.19 或更高版本。
- Helm 3。
- 生产环境需要可用的 StorageClass，用于 Prometheus 持久化。
- 每个 Region 集群都能访问 Global Prometheus Remote Write 接收端点。
- 如果需要从集群外访问 Global API Server 或 Prometheus，需要准备 Ingress、
  LoadBalancer、私有网关或 VPN。

### 2.2 Region KubeSphere 集群

- Region unified monitoring 查询层可用。
- `global-relay` 能访问 Region 监控查询端点，通常是 Whizard Gateway。
- `global-relay` 能访问 Global Prometheus Remote Write 接收端点。

## 3. Namespace 选择与影响评估

本指南默认把 Global Monitoring 部署到：

```text
kubesphere-monitoring-system
```

选择该 namespace 的原因是 Global Prometheus、Global API Server 和 Region 侧
Global Relay 都属于监控链路组件，放在 `kubesphere-monitoring-system` 更符合当前
KubeSphere 监控组件的部署习惯。

namespace 变更的影响如下：

| 影响项 | 是否受影响 | 说明 |
| --- | --- | --- |
| Global API 路径 | 不受影响 | `/kapis/global-monitoring.kubesphere.io/v1alpha1/...` 由 `globalApiServer.config.apiPrefix` 决定，和 Kubernetes namespace 无关。 |
| Global API 返回数据结构 | 不受影响 | API 响应由 Global Prometheus 中的 `global_*` 指标决定，namespace 只影响 Pod/Service 部署位置。 |
| Prometheus 指标标签 `namespace` | 不受影响 | 这是业务对象 namespace 标签，来自 Region 源指标，不等于组件部署 namespace。 |
| `fleet`、`cluster`、`workspace` 标签 | 不受影响 | 这些标签由 Global Relay 规则和源指标决定。 |
| Global API Server 查询 Prometheus | 通常不受影响 | chart 自动生成的 `prometheus_url` 使用同 namespace Service 短名：`http://global-monitoring-prometheus:9090`。API Server 和 Prometheus 同 namespace 部署时无需改配置。 |
| Region Relay Remote Write 地址 | 可能受影响 | 如果 Region 通过 NodePort/LoadBalancer 写入，不受 namespace 影响；如果使用集群内 DNS，必须写成 `global-monitoring-prometheus.kubesphere-monitoring-system.svc:9090`。 |
| kubectl / helm 命令 | 受影响 | 所有 `-n` / `--namespace` 都应使用 `kubesphere-monitoring-system`。 |
| PVC 与历史数据 | 受影响 | Prometheus PVC 属于 namespace 资源。已有数据在旧 namespace 时，直接换 namespace 不会自动迁移 TSDB 数据。 |
| KubeSphere/Nexus APIService URL | 纯 K8s 直连场景不启用 | 本指南关闭 `globalApiServer.apiService.enabled`，因此不支持 Nexus 代理转发。KubeSphere/Nexus Global 集群必须使用默认开启的 APIService。 |

结论：

- namespace 改为 `kubesphere-monitoring-system` 不会改变接口路径、接口参数、
  PromQL 指标名或业务数据语义。
- 需要同步修改的是部署命令、验证命令、Service DNS、Ingress/Gateway 后端目标、
  以及 Region Relay 的 Remote Write 地址。
- 如果已经在其他 namespace 部署过 Prometheus 并产生了数据，迁移 namespace 需要
  额外处理 PVC/TSDB 数据，不应直接删除旧 namespace 后重装。

## 4. 在纯 K8s Global 集群安装

从 Helm chart 目录安装，不要从 KubeSphere extension package 根目录安装：

```bash
helm upgrade --install global-monitoring \
  oci://hub.kubesphere.com.cn/global-monitoring/global-monitoring \
  --version <chart-version> \
  --namespace kubesphere-monitoring-system --create-namespace \
  --set globalApiServer.apiService.enabled=false \
  --set prometheus.service.type=NodePort \
  --set prometheus.service.nodePort=31789
```

如果 OCI registry 需要认证，请先执行：

```bash
helm registry login hub.kubesphere.com.cn
```

本地源码路径 `deploy/global-monitoring/charts/global-monitoring` 只用于开发、
渲染检查或未发布版本验证，不作为正式部署入口。

`globalApiServer.apiService.enabled=false` 只适用于没有 Nexus APIService CRD、且不需要
Nexus 代理转发的纯 Kubernetes 直连环境。chart 默认会创建 KubeSphere/Nexus 的
`APIService`：

```yaml
apiVersion: extension.nexus.kubesphere.io/v1alpha1
kind: APIService
```

纯 Kubernetes 集群通常没有这个 CRD，不关闭会导致 Helm 安装失败。反过来，如果目标
集群是 KubeSphere/Nexus Global 集群，则必须保持默认的
`globalApiServer.apiService.enabled=true`，并按
[`deploy/global-monitoring/README.md`](global-monitoring/README.md) 的主部署路径安装。

推荐的纯 Kubernetes 基线配置如下：

```yaml
globalApiServer:
  apiService:
    enabled: false
  service:
    type: ClusterIP
  config:
    apiPrefix: "/kapis/global-monitoring.kubesphere.io/v1alpha1"

prometheus:
  enabled: true
  service:
    type: NodePort
    nodePort: 31789
  enableRemoteWriteReceiver: true
  remoteWrite:
    relabelOnlyGlobal: true
```

当 release 名称为 `global-monitoring` 时，主要 Service 为：

- `global-monitoring-prometheus.kubesphere-monitoring-system.svc:9090`
- `global-monitoring-api-server.kubesphere-monitoring-system.svc:8080`

Global Prometheus Remote Write 地址为：

```text
http://<global-node-ip>:31789/api/v1/write
```

如果 Region 和 Global 在同一个 Kubernetes 网络内，也可以使用集群内 DNS：

```text
http://global-monitoring-prometheus.kubesphere-monitoring-system.svc:9090/api/v1/write
```

## 5. 生产配置示例

创建 `pure-k8s-global-monitoring-values.yaml`：

```yaml
globalApiServer:
  apiService:
    enabled: false
  replicaCount: 1
  image:
    tag: "0.2.2"
  service:
    type: ClusterIP
  resources:
    requests:
      cpu: 100m
      memory: 128Mi
    limits:
      cpu: 500m
      memory: 256Mi
  config:
    apiPrefix: "/kapis/global-monitoring.kubesphere.io/v1alpha1"
    queryTimeout: 30s

prometheus:
  enabled: true
  image:
    tag: "v2.53.0"
  service:
    type: NodePort
    nodePort: 31789
  retention: 30d
  enableRemoteWriteReceiver: true
  remoteWrite:
    relabelOnlyGlobal: true
  resources:
    requests:
      cpu: 500m
      memory: 1Gi
    limits:
      cpu: 2000m
      memory: 4Gi
  persistence:
    enabled: true
    storageClass: "<storage-class>"
    size: 50Gi
```

安装命令：

```bash
helm upgrade --install global-monitoring \
  oci://hub.kubesphere.com.cn/global-monitoring/global-monitoring \
  --version <chart-version> \
  --namespace kubesphere-monitoring-system --create-namespace \
  -f pure-k8s-global-monitoring-values.yaml
```

注意事项：

- 必须保持 `prometheus.enableRemoteWriteReceiver=true`，否则 Region Relay 无法写入指标。
- 必须保持 `prometheus.remoteWrite.relabelOnlyGlobal=true` 作为架构边界说明。当前
  receiver chart 只声明边界，Region 侧写入方仍然需要保证只发送摘要指标。
- 生产环境必须启用 `prometheus.persistence.enabled=true`。否则 Prometheus 使用
  `emptyDir`，Pod 重建后 TSDB 数据会丢失。
- Global API Server 当前不实现认证和鉴权。不要直接暴露给不可信客户端，必须放在
  网关、Ingress Auth、VPN 或其他访问控制层之后。

## 6. 服务暴露方式

### 6.1 Prometheus Remote Write

Region Relay 必须能够访问：

```text
http://<global-node-ip-or-lb>:31789/api/v1/write
```

生产环境优先使用以下方式替代公网 NodePort：

- 私有网络 `LoadBalancer`。
- 转发到 `global-monitoring-prometheus.kubesphere-monitoring-system.svc:9090`
  的内部 Ingress 或网关。
- Region 和 Global 集群之间的 VPN 或专线。

如果将 Prometheus 改成 `LoadBalancer`：

```yaml
prometheus:
  service:
    type: LoadBalancer
    nodePort: null
```

然后把 Region Relay 的 `remoteWriteEndpoint` 改成对应的外部 IP 或 DNS。

### 6.2 Global API Server

当前 chart 不创建 Ingress。可选暴露方式如下：

```bash
# 本地验证
kubectl -n kubesphere-monitoring-system port-forward svc/global-monitoring-api-server 8080:8080
```

```yaml
# 直接使用 NodePort
globalApiServer:
  service:
    type: NodePort
    nodePort: 31080
```

```yaml
# 云厂商或私有网络 LoadBalancer
globalApiServer:
  service:
    type: LoadBalancer
```

如果需要域名访问，请在平台层自行创建 Ingress，并转发到
`global-monitoring-api-server.kubesphere-monitoring-system.svc:8080`。

## 7. Region 侧 Global Relay 配置

在每个 KubeSphere Region 集群安装 Global Relay，并把 Remote Write 指向纯
Kubernetes Global 集群中的 Prometheus。

最小 Helm 示例：

```bash
helm upgrade --install global-relay \
  deploy/global-relay/charts/global-relay \
  --namespace kubesphere-monitoring-system --create-namespace \
  --set config.fleet="region-alpha" \
  --set config.queryEndpoint="http://gateway-whizard-operated.kubesphere-monitoring-system.svc:9090" \
  --set config.remoteWriteEndpoint="http://<global-node-ip-or-lb>:31789/api/v1/write"
```

必填配置：

| 配置项 | 说明 |
| --- | --- |
| `config.fleet` | 稳定且全局唯一的 Region 身份，会写入 `fleet` 标签。 |
| `config.queryEndpoint` | Region unified monitoring 查询端点。 |
| `config.remoteWriteEndpoint` | 从 Region 集群可访问的 Global Prometheus Remote Write 地址。 |

`config.fleet` 部署后应保持稳定。修改它会在 Global 查询结果中产生一个新的逻辑
Region。

如果 Region Relay 通过集群内 DNS 写入同集群或打通网络的 Global Prometheus，
`config.remoteWriteEndpoint` 应使用新的 namespace：

```text
http://global-monitoring-prometheus.kubesphere-monitoring-system.svc:9090/api/v1/write
```

Region Relay 自身部署 namespace 改为 `kubesphere-monitoring-system` 的影响：

- ServiceMonitor 会创建在同一个 namespace，并通过 `namespaceSelector` 抓取同
  namespace 的 Global Relay Service。
- Thanos Ruler 运行指标和 Remote Write 队列指标名称不变。
- 输出到 Global Prometheus 的 `global_*` 指标名、`fleet` 标签和业务对象
  `namespace` 标签不变。
- 需要同步修改所有 `kubectl -n ...` 排障命令。

## 8. 安装前渲染检查

使用 `helm template` 校验纯 Kubernetes 配置：

```bash
helm template global-monitoring \
  oci://hub.kubesphere.com.cn/global-monitoring/global-monitoring \
  --version <chart-version> \
  --namespace kubesphere-monitoring-system \
  --set globalApiServer.apiService.enabled=false \
  --set prometheus.service.type=NodePort \
  --set prometheus.service.nodePort=31789 \
  > /tmp/global-monitoring-rendered.yaml
```

确认纯 Kubernetes 直连场景没有渲染 KubeSphere/Nexus APIService：

```bash
grep -n "kind: APIService" /tmp/global-monitoring-rendered.yaml || true
grep -n "extension.nexus.kubesphere.io" /tmp/global-monitoring-rendered.yaml || true
```

这两个命令都应该没有输出。

确认 Remote Write receiver 已启用：

```bash
grep -n -- "--enable-feature=remote-write-receiver" /tmp/global-monitoring-rendered.yaml
```

## 9. 安装后验证

检查 Global Pod 和 Service：

```bash
kubectl -n kubesphere-monitoring-system get pods,svc
```

运行 chart test：

```bash
helm test global-monitoring -n kubesphere-monitoring-system
```

验证 Global Prometheus：

```bash
kubectl -n kubesphere-monitoring-system port-forward svc/global-monitoring-prometheus 9090:9090
```

```bash
curl -sG http://localhost:9090/api/v1/query \
  --data-urlencode 'query=prometheus_build_info'

curl -sG http://localhost:9090/api/v1/query \
  --data-urlencode 'query=count({__name__=~"global_.*"})'
```

Region Relay 写入前，`global_*` 数量可能是 `0`。Region Relay 正常上报后，该值应
大于 `0`。

验证 Global API Server：

```bash
kubectl -n kubesphere-monitoring-system port-forward svc/global-monitoring-api-server 8080:8080
```

```bash
curl http://localhost:8080/healthz
curl http://localhost:8080/readyz
curl http://localhost:8080/kapis/global-monitoring.kubesphere.io/v1alpha1/status
curl http://localhost:8080/kapis/global-monitoring.kubesphere.io/v1alpha1/overview
```

预期结果：

- `/healthz` 在 API 进程运行时返回 `200`。
- `/readyz` 在 Global Prometheus 可达时返回 `200`。
- `/status` 返回 Global Prometheus 就绪状态和已发现的 fleet。
- `/overview` 在 Region Relay 写入所需 `global_*` 指标后返回聚合数据。

## 10. 端到端验证

在 Region 集群检查 Global Relay Remote Write 指标：

```bash
kubectl -n kubesphere-monitoring-system exec deploy/global-relay -c global-relay -- \
  wget -qO- http://localhost:10902/metrics | grep prometheus_remote_storage
```

健康信号：

- `prometheus_remote_storage_succeeded_samples_total` 持续增长。
- `prometheus_remote_storage_failed_samples_total` 接近 0。
- `prometheus_remote_storage_queue_highest_sent_timestamp_seconds` 是最近时间。

在 Global 集群确认指标包含预期 fleet：

```bash
curl -sG http://localhost:9090/api/v1/query \
  --data-urlencode 'query=count by (fleet) ({__name__=~"global_.*"})'
```

再确认 Global API Server 能看到相同 fleet：

```bash
curl http://localhost:8080/kapis/global-monitoring.kubesphere.io/v1alpha1/status
```

## 11. 故障排查

### 11.1 纯 K8s 直连场景 Helm 安装失败并提示 APIService CRD 不存在

原因：纯 Kubernetes 集群没有 Nexus `APIService` CRD，但
`globalApiServer.apiService.enabled` 仍然是 `true`。

修复：仅在不通过 Nexus 代理转发的纯 K8s 直连场景关闭 APIService。

```bash
helm upgrade --install global-monitoring \
  oci://hub.kubesphere.com.cn/global-monitoring/global-monitoring \
  --version <chart-version> \
  --namespace kubesphere-monitoring-system --create-namespace \
  --set globalApiServer.apiService.enabled=false
```

### 11.2 KubeSphere/Nexus `/kapis/...` 无法代理转发

原因：KubeSphere/Nexus 主路径依赖 Nexus `APIService`。如果安装时关闭了
`globalApiServer.apiService.enabled`，Nexus 无法注册
`global-monitoring.kubesphere.io/v1alpha1`，也就无法把
`/kapis/global-monitoring.kubesphere.io/v1alpha1/*` 转发到 Global API Server。

检查：

```bash
helm get values global-monitoring -n kubesphere-monitoring-system

kubectl get apiservice.extension.nexus.kubesphere.io \
  v1alpha1.global-monitoring.kubesphere.io \
  -o yaml
```

预期结果：

- `globalApiServer.apiService.enabled` 为 `true` 或未显式覆盖。
- `APIService` 资源存在。
- `spec.url` 指向 Global API Server Service，例如
  `http://global-monitoring-api-server.kubesphere-monitoring-system.svc:8080`。

修复：在 KubeSphere/Nexus Global 集群按
[`deploy/global-monitoring/README.md`](global-monitoring/README.md) 的主部署路径重新安装或升级，
不要使用本纯 K8s 指南中的 `globalApiServer.apiService.enabled=false`。

### 11.3 `/readyz` 返回 503

表示 Global API Server 无法查询 Global Prometheus。

检查集群内 Prometheus Service：

```bash
kubectl -n kubesphere-monitoring-system get svc global-monitoring-prometheus
kubectl -n kubesphere-monitoring-system logs deploy/global-monitoring-api-server -c api-server --tail=200
```

检查生成的 API Server 配置：

```bash
kubectl -n kubesphere-monitoring-system get configmap global-monitoring-api-server \
  -o jsonpath='{.data.config\.yaml}'
```

如果 Prometheus 不由该 chart 部署，需要显式设置
`globalApiServer.config.prometheusUrl`。

### 11.3 Global Prometheus 没有 `global_*` 指标

检查 Region Relay：

```bash
kubectl -n kubesphere-monitoring-system logs deploy/global-relay -c global-relay --tail=200
```

从 Region 集群检查到 Global Remote Write 端点的网络连通性：

```bash
kubectl -n kubesphere-monitoring-system run -it --rm debug \
  --image=curlimages/curl --restart=Never -- \
  curl -v http://<global-node-ip-or-lb>:31789/api/v1/write
```

对于这个连通性测试，`GET` 请求返回 `405 Method Not Allowed` 是可接受的；真实
Remote Write 使用 `POST`。

同时确认：

- `config.remoteWriteEndpoint` 指向正确的 Global 地址。
- 防火墙和安全组允许 Region 到 Global 的网络访问。
- `config.fleet` 已设置且稳定。
- `config.queryEndpoint` 能返回 Region 监控数据。

### 11.4 namespace 改动后 API 正常但没有历史数据

原因通常是 Prometheus TSDB 数据仍在旧 namespace 的 PVC 中。Kubernetes namespace
是 PVC 作用域的一部分，重装到新 namespace 不会自动挂载旧 PVC。

处理方式：

- 新环境可以接受重新采集时，保留新 namespace，等待 Region Relay 重新写入。
- 需要保留历史数据时，先规划 Prometheus TSDB 迁移，不要直接删除旧 namespace。
- Region Relay 的 `remoteWriteEndpoint` 必须指向新 namespace 下的 Prometheus
  入口或新的 NodePort/LoadBalancer 地址。

### 11.5 API Server 需要外部访问

当前 chart 不创建 Ingress。可以选择：

- 本地验证时使用 `kubectl port-forward`。
- 将 `globalApiServer.service.type` 改为 `NodePort` 或 `LoadBalancer`。
- 在 chart 外部自行创建 Ingress 或网关。

不要在没有认证鉴权层的情况下，把 Global API Server 直接暴露到不可信网络。

## 12. 参考

- `deploy/global-monitoring/charts/global-monitoring/README.md`
- `deploy/global-relay/charts/global-relay/README.md`
- [docs/design/architecture.md](../docs/design/architecture.md)
- [docs/api/global-query-api-design.md](../docs/api/global-query-api-design.md)
