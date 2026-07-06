# KubeSphere Global Monitoring

## 项目简介

本项目是 KubeSphere Global 监控 Phase-1 的设计与实现，目标是构建一个跨 Region 的摘要指标平面，为 Global 控制台提供监控面板和汇总视图。

Phase-1 仅关注摘要级监控数据，不收集或存储原始 Pod / 容器级可观测数据。

## 架构概述

```text
KubeSphere Region
  -> Global Relay (Thanos Ruler)
  -> remote_write
  -> Global Prometheus
  -> Global API Server
```

每个 Region 部署一份 Global Relay。它通过固定 PromQL 录制规则查询 Region 统一监控层，生成 `global_*` 摘要指标，并通过 Remote Write 推送到 Global Prometheus。Global API Server 只提供查询 API，面向前端暴露 `/kapis/global-monitoring.kubesphere.io/v1alpha1` 接口。

## 组件说明

| 组件 | 路径 | 职责 |
|---|---|---|
| **Global Relay** | `deploy/global-relay/` | 每 Region 的 Ruler 录制规则服务，负责生成 `global_*` 摘要指标并通过 remote_write 投递到 Global Prometheus。 |
| **Global Monitoring** | `deploy/global-monitoring/` | Global 侧 KubeSphere 扩展包，部署 Global Prometheus 与 Global API Server。 |
| **Global API Server** | `global-apiserver/` | 查询层 Go 服务，执行 PromQL 并封装前端兼容的页面级 API。 |

## 部署入口

- [deploy/global-relay/README.md](deploy/global-relay/README.md) — Region 侧 Global Relay 扩展包。
- [deploy/global-monitoring/README.md](deploy/global-monitoring/README.md) — Global 侧扩展包。
- [deploy/PURE_K8S_GLOBAL_MONITORING.md](deploy/PURE_K8S_GLOBAL_MONITORING.md) — 纯 Kubernetes 环境部署指南。

## 核心决策

- Phase-1 仅面向监控面板和汇总视图。
- 多集群 Region 必须启用 KubeSphere global monitoring。
- **Global Relay 是唯一的 Region-to-Global 摘要指标投递路径。**
- Global Relay 是基于 Ruler 的录制规则服务，对 Region 统一监控查询层执行固定 PromQL。
- Global Prometheus 是唯一指标接收端。
- Global API Server 只提供查询 API，不处理自定义写入。
- Global 仅存储 `global_*` 摘要指标，不存储完整 Pod / 容器原始指标。
- Namespace 级别 hard quota 暂不在 Phase-1 范围内。

## 文档索引

| 主题 | 文档 |
|---|---|
| 项目背景与范围 | [docs/design/global-monitoring-overview.md](docs/design/global-monitoring-overview.md) |
| 架构与数据流 | [docs/design/architecture.md](docs/design/architecture.md) |
| Global Relay 实现 | [docs/design/global-relay-implementation.md](docs/design/global-relay-implementation.md) |
| API 设计 | [docs/api/global-query-api-design.md](docs/api/global-query-api-design.md) |
| Phase-1 决策记录 | [docs/design/phase1-monitoring-decisions.md](docs/design/phase1-monitoring-decisions.md) |
| 参考与平台假设 | [docs/design/reference.md](docs/design/reference.md) |
| Agent 指令 | [AGENTS.md](AGENTS.md) |

## 开发

构建与测试 Global API Server：

```bash
cd global-apiserver
go build ./...
go test ./...
```

生成 API 文档：

```bash
cd global-apiserver
make generate-api-docs
```

## 仓库布局

```text
.
├── AGENTS.md                  # Agent 指令与固定决策
├── CHANGELOG.md               # 变更日志
├── README.md                  # 本文件
├── CLAUDE.md                  # 指向 AGENTS.md
├── deploy/
│   ├── global-monitoring/     # Global 侧扩展包
│   ├── global-relay/          # Region 侧 Global Relay 扩展包
│   └── PURE_K8S_GLOBAL_MONITORING.md
├── docs/
│   ├── design/                # 架构 / 设计 / 决策文档
│   └── api/                   # API 设计文档
├── global-apiserver/          # Global API Server Go 服务
├── architecture-diagram.html  # 架构图
├── architecture-flow.html     # 数据流图
└── global-monitoring-dataflow.excalidraw
```
