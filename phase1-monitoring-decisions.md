# Phase-1 Monitoring 功能决策清单

> 本清单用于对齐《第一期功能设计范围.pdf》中的监控/可观测需求与当前 `global-support` 项目的 Phase-1 实现边界。
>
> **状态：决策已确定，按 V1.0 方案实施。**
>
> 非本清单范围：TopBar、容器管理跳转、用户与权限 Global 化、平台设置、许可证管理、集群运维（扩容/巡检）。这些功能虽然在一期 PDF 中出现，但属于 Global 平台/治理项目，不在当前监控项目内。

## 1. 一期 PDF 中的监控功能清单

| 编号 | 功能 | PDF 来源 | 当前状态 | 决策项 | 推荐优先级 |
|---|---|---|---|---|---|
| M01 | Region 列表 + 连接状态绿灯 | TopBar 下拉 | `/regions` API 已设计，但 connected 语义未明确 | **D1** | P1 |
| M02 | Region 概览 + CPU Top10 / 内存 Top10 | 集群概览 tab1 | `/regions/{region}/overview` + `/rankings` 已设计 | 无 | P1 |
| M03 | 物理资源监控（按 Cluster 切换） | 集群概览 tab2 | `/clusters` 已实现 | 无 | P1 |
| M04 | etcd 监控 | 集群概览 tab3 | `/regions/{region}/control-plane` 已设计 | 无 | P1 |
| M05 | API Server 监控 | 集群概览 tab4 | `/regions/{region}/control-plane` 已设计 | 无 | P1 |
| M06 | 调度器监控 | 集群概览 tab5 | `/regions/{region}/control-plane` 已设计 | 无 | P1 |
| M07 | 资源用量排行 | 集群概览 tab6 | `/rankings` 已设计 | **D2** | P1 |
| M08 | 集群列表 | 集群管理 | `/regions/{region}/clusters` 已设计，但 `status` 来源待确认 | **D3** | P1 |
| M09 | 集群节点（按 Cluster 切换） | 集群管理 | `/clusters` + `/nodes` 已实现 | 无 | P1 |
| M10 | 算力节点（按 Cluster 切换） | 集群管理 | 定义和检测规则 TBD | **D4** | P2 / 排除 |
| M11 | 业务空间概览：资源用量/用量排行 | 业务空间管理 | `/workspaces/{workspace}/usage` 已设计 | 无 | P1 |
| M12 | 业务空间按 Cluster 拆分展示 | 业务空间管理 | 当前缺少对应 API | **D5** | P1 |
| M13 | 业务空间配额展示 | 业务空间管理 | 当前 hard quota 明确排除 | **D6** | P1/P2 |
| M14 | 命名空间列表 + 用量 | 业务空间管理 | `/regions/{region}/namespaces` + `/namespaces/{namespace}/usage` 已设计 | 无 | P1 |
| M15 | Pod/Deployment/StatefulSet/DaemonSet 列表 | 业务空间管理 | 已设计列表 API | 无 | P1 |

## 2. 需要决策的问题

### D1：Region 连接状态（绿灯）如何定义？

背景：当前架构是 Region Adapter → Vector → Global Prometheus 的推送路径，Region 不会主动与 Global 建立长连接。PDF 要求 TopBar 显示"Region 与 Global 的连接状态"。

| 选项 | 说明 | 推荐 |
|---|---|---|
| A | 基于 Adapter 最后成功推送时间判断（例如 5 分钟内有数据视为 connected） | ✅ 推荐 |
| B | Global 主动探测 Region Adapter `/healthz` | 需要 Global 能访问 Region，与当前推送模型不一致 |
| C | 基于 Vector Aggregator 自身健康状态判断 | 会放大判断范围，不够精确 |

**已决定：A**

具体实现：

- Adapter 暴露 `global_adapter_last_push_timestamp{region="r1"}` 或 `global_region_last_seen{region="r1"}`
- Global API `/regions` 根据该指标计算 `connected` 和 `status`
- 心跳间隔建议在 `region-adapter-spec.md` 中固定为 30s 或 60s

### D2：资源用量排行 tab 与 Region 概览 Top10 是否重复？

背景：PDF 中 tab1（Region 概览）已有 CPU/Memory Top10，tab6 又有"资源用量排行"。

| 选项 | 说明 | 推荐 |
|---|---|---|
| A | 两者合并，都是 `/rankings?scope=cluster&metric=cpu/memory&limit=10` | 最简单 |
| B | tab1 只展示 Top10 卡片，tab6 展示完整排行表格（支持分页/更多条数） | ✅ 推荐 |
| C | tab6 支持更多维度（workspace/namespace/node） | 可能超出 PDF 原意，可作为增强 |

**已决定：B**，同时保留 `/rankings` 的通用性。

### D3：集群列表中的 `status` 字段从哪来？

背景：当前 Global API 只查询 Global Prometheus，但集群生命周期状态通常来自 KubeSphere Cluster CR，不是 metric。

| 选项 | 说明 | 推荐 |
|---|---|---|
| A | 当前项目只返回 monitoring 状态（如 `monitoringHealthy`），不返回真实集群状态 | ✅ 推荐，符合项目边界 |
| B | Global API Server 调用 Global 平台层的 Region 元数据服务获取真实状态 | 需要跨项目依赖 |
| C | 两者都返回：`monitoringStatus` + `clusterStatus` | 如果 Global 平台已提供元数据服务，可作增强 |

**已决定：A 为 P1，C 为 V1.1 增强**

### D4：算力节点是否纳入 Phase-1？

背景：原始 PDF 提到集群算力节点需要切换维度，但当前项目已统一收敛为按 cluster 维度查询，同时没有 GPU/AI 节点定义和检测规则。

| 选项 | 说明 | 推荐 |
|---|---|---|
| A | Phase-1 排除，保持 TBD | ✅ 推荐 |
| B | 简单支持：按节点 label（如 `node-role.kubernetes.io/gpu`）统计 GPU 节点数量 | 可作为 V1.1 |
| C | 完整支持：GPU 利用率、显存、AI 节点分类 | 需要 DCGM 等组件，超出 Phase-1 |

**已决定：A**

### D5：Workspace 是否按 Cluster 拆分展示？

背景：PDF 中"配额管理"要求"用卡片形式展示企业空间中每个集群的配额"。当前 workspace usage 只返回聚合值。

| 选项 | 说明 | 推荐 |
|---|---|---|
| A | 新增 API：`GET /workspaces/{workspace}/clusters`，按 cluster 返回用量 | ✅ 推荐 |
| B | 在现有 `/workspaces/{workspace}/usage` 中增加 `clusters` 数组 | 也可以，但会破坏当前模型简洁性 |
| C | 不拆分，只展示聚合值 | 无法满足 PDF 中"每个集群"的展示需求 |

**建议决策：A**

### D6：业务空间配额是否纳入 Phase-1？

背景：PDF 一期明确有配额展示，但当前 `global-monitoring-overview.md` 把 hard quota 列为 excluded。

| 选项 | 说明 | 推荐 |
|---|---|---|
| A | 纳入 Phase-1，展示 used + quota limit | 需要确认 quota 数据来源 |
| B | 不纳入 Phase-1，只展示 used | 保持当前边界 |
| C | 纳入但只读展示 quota limit，不参与任何 quota 计算/修改 | ✅ 折中推荐 |

**已更新决定：A**（纳入 Phase-1 的 workspace 级只读展示）。已在 Region 28 验证
`kubesphere_resourcequota_hard` 和 `kubesphere_resourcequota_used` 来源于
KubeSphere workspace ResourceQuota CRD 指标，携带 `cluster`、`workspace` 和
`resource` 标签；Global 仅聚合展示 hard/used，不提供 quota 修改能力。

Quota 数据可能来源：

- `kubesphere_resourcequota_hard`
- `kubesphere_resourcequota_used`

## 3. 推荐版本划分

### V1.0（MVP，必须支持，P1）

覆盖一期 PDF 中最核心的监控可观测需求：

- M01 Region 列表 + 连接状态（基于心跳）
- M02 Region 概览 + CPU/Memory Top10
- M03 物理资源监控（按 Cluster 切换）
- M04 ~ M06 etcd / API Server / 调度器监控
- M07 资源用量排行（与 M02 区分：tab6 展示完整表格）
- M08 集群列表（返回 monitoringStatus）
- M09 集群节点（按 Cluster 切换）
- M11 业务空间概览（资源用量/排行）
- M12 业务空间按 Cluster 拆分用量 ✅ 已新增 `GET /workspaces/{workspace}/clusters`
- M14 命名空间列表 + 用量
- M15 Pod/Deployment/StatefulSet/DaemonSet 列表

### V1.1（增强，建议支持）

- M13 业务空间配额展示（只读，如产品确认）
- M08 集群真实状态字段（依赖 Global 平台元数据服务）
- Node 维度 CPU/Memory 排行
- Workspace 内 Namespace 用量排行

### V1.2+（待定义，延后）

- M10 算力节点监控
- 更细粒度/更多维度的资源排行
- 历史趋势数据优化（长期存储）

## 4. 实施记录

- 已新增 Global API：`GET /kapis/global-monitoring/v1alpha1/workspaces/{workspace}/clusters`
- 已注册路由并补充单元测试
- 已更新 `global-query-api-design.md` API 文档和完成标准

## 5. 测试记录

### 5.1 集成测试

为 Global API Server 新增了集成测试：

- 路径：`global-apiserver/test/integration/server_test.go`
- 覆盖：`/workspaces/{workspace}/clusters` 的跨 Region 聚合和按 Region 过滤
- 方式：真实启动 Global API Server + mock Prometheus HTTP server，不走 mock client
- 状态：**通过**

运行命令：

```bash
cd global-apiserver && go test ./test/integration/...
```

### 5.2 全链路测试

扩展了容器化 e2e 测试脚本，支持完整链路：

- `region-adapter/test/e2e/docker-compose.yaml`：新增 `global-apiserver` 服务
- `region-adapter/test/e2e/global-apiserver-config.yaml`：Global API Server e2e 配置
- `region-adapter/test/e2e/verify.sh`：新增 Global API Server 工作空间集群用量验证

当前环境缺少 Docker daemon，无法直接运行容器化 e2e。作为替代，新增了进程级全链路测试：

- 路径：`region-adapter/test/e2e/proc_e2e_test.go`
- 链路：mock Region Prometheus → Region Adapter → `/metrics` → mock Global Prometheus → Global API Server → `/workspaces/system-workspace/clusters`
- 状态：**通过**（约 2.5 分钟，编译三个二进制并启动进程）

运行命令：

```bash
cd region-adapter/test/e2e && go test -run TestProcE2E_WorkspaceClusterUsage -timeout 300s
```

常规测试（跳过慢速 e2e）：

```bash
cd global-apiserver && go test -short ./...
cd region-adapter && go test -short ./...
```

状态：**全部通过**

### 5.3 容器化 e2e 运行方式

在有 Docker 的环境中执行：

```bash
cd region-adapter/test/e2e && ./verify.sh
```

该脚本会验证：

1. Region Adapter `/metrics` 暴露 `global_*` 指标
2. Global Prometheus 通过 Remote Write 接收到指标
3. Global API Server 返回 workspace cluster usage

## 6. 下一步行动

1. **Region Adapter**：确认 `global_workspace_*` metrics 已包含 `region`、`cluster` label（当前已包含）
2. **Global API Server**：继续实现/完善其余 P1 API 的 PromQL 映射和权限过滤
3. **集成验证**：在测试环境验证 `/workspaces/{workspace}/clusters` 返回正确的 per-cluster 数据
4. **V1.1 决策**：待 Global 平台元数据服务ready后，补充集群真实状态字段

## 7. 当前项目边界声明

以下一期 PDF 功能**不在当前 `global-support` 监控项目范围内**，需要其他项目支持：

- TopBar 三板块切换与路由
- 容器管理（跳转到具体 KSE）
- 用户与权限 Global 化（用户、用户组、角色、权限同步）
- 业务空间/命名空间生命周期管理（创建、同步、只读化）
- 平台设置（logo/icon 同步、自定义设置）
- 许可证管理（License Server/Client）
- 集群运维（扩容、巡检等操作）
- 告警中心、日志、链路追踪（当前明确排除在 Phase-1 监控外）
