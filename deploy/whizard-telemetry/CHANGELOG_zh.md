## v2.3.0

### 优化

- 默认镜像仓库更新为 hub.kubesphere.com.cn
- 适配 Unified Foundation Layer.


## v2.2.2

### 优化

- 在默认 values 和 README 示例中新增 `eventsAlerting` 的 OpenSearch 配置。
- 更新 `wiz-telemetry-console` 镜像引用。

## v2.2.1

### 新特性

- 添加事件规则组 API。

- 为告警 API 添加身份验证功能。

### 优化

- 更新版本至 2.2.1 并设置固定镜像标签。


## v2.1.0

### 新特性

- 支持普通租户使用网络可观测功能。

### 优化

- 更新监控查询 PromQL 表达式。
- 新增审计、事件、日志和通知历史 V2 版本 API。
- 新增告警 API。


## v2.0.0

### 新特性

- 新增基于 eBPF 的网络可观测功能，支持网络拓扑、服务拓扑(HTTP)、流量日志(HTTP)的可视化。(与 WizTelemetry 网络可观测 扩展协同提供)。
- 链路追踪支持 Apdex。

### 优化

- 更新监控查询 PromQL 表达式。

### 缺陷修复

- 修复没有 Span 索引时查询链路数据异常的问题。
- 修复导出日志时无法排序的问题。
- 修复企业空间概览中持久卷用量的问题。
- 修复监控 API 跨集群查询时无法限定指定集群查询的问题。
- 修复监控 API 越权访问的问题。
- 修复监控 API 不支持容器指标排序的问题。


## v1.3.0

### 新特性

- 增加 tracing API

### 优化

- 支持设置 KubeSphere Client 的 QoS 和 Burst

### 缺陷修复

- 修复监控 API 越权访问漏洞



## v1.2.2

### 新特性

- 使用 OpenSearch 作为日志后端存储时支持自定义索引格式。

### 优化

- 使用 OpenSearch 作为日志后端存储时支持纳秒级排序查询。


## v1.0.0

`WhizardTelemetry 平台服务` 是从原 `KubeSphere APIServer` 中将可观测相关功能剥离出来形成的新增服务，是 `WhizardTelemetry 可观测平台` 中各个可观测服务共用的 `APIServer`，为所有可观测功能提供公共的后端平台服务，目前提供了监控、日志、审计、事件、通知等服务的 API。

### API 更新

- 监控 API 已升级为 `monitoring.kubesphere.io/v1beta1` 版本，更多 API 细节可参考 [WhizardTelemetry 监控开发者文档](https://github.com/kubesphere-extensions/kse-extensions/blob/v4.1.0/whizard-telemetry/montoring-extension-dev-guide.md#whizardtelemetry-monitoring-api-%E5%8F%82%E8%80%83) 及 [Swagger](https://github.com/kubesphere-extensions/kse-extensions/blob/v4.1.0/whizard-telemetry/swagger.json)
- 日志、审计、事件、通知历史 API 已升级为 `logging.kubesphere.io/v1beta2` 版本，更多 API 细节可参考 [WhizardTelemetry 日志开发者文档](https://github.com/kubesphere-extensions/kse-extensions/blob/v4.1.0/whizard-telemetry/logging-dev-guide.md#whizardtelemetry-api-%E5%8F%82%E8%80%83) 及 [Swagger](https://github.com/kubesphere-extensions/kse-extensions/blob/v4.1.0/whizard-telemetry/swagger.json)

### 新特性

- 接入 KubeSphere 鉴权认证，支持用户权限校验
- 监控 API 支持通过模板文件加载 PromQL 查询表达式
- 监控 API 支持自定义组件查询

### 优化

- 优化监控 API 查询性能
- 优化日志 API 查询性能
- 优化审计 API 查询性能
- 优化事件 API 查询性能
- 优化通知历史 API 查询性能

### 弃用

- 监控 API `monitoring.kubesphere.io/v1alpha3` 已于 KSE 3.5 弃用，并且在 KSE v4.1.0 正式移除
- 日志、审计、事件 API `tenant.kubesphere.io/v1alpha2` 已在 KSE v4.1.0 正式移除
