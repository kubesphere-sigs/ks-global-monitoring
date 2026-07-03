# 未提交改动审查 — 待修复问题清单

**审查日期：** 2026-06-30  
**审查范围：** `global-apiserver` 新增 `/platform-overview` 接口及相关 OpenAPI/Postman/文档改动  
**审查结论：** 代码逻辑已修复，**仅剩 `ssh-info.yaml` 安全隐患需处理后方可提交**。

---

## 修复后复查（2026-06-30 第二轮）

### ✅ 已确认修复

- **2** 成员集群 `Running` 计数已改为 `count(global_cluster_node_ready_total > 0)`。
- **3** `cpuUsagePercentSeries` 在空序列或 range query 失败时现在返回空数组 `[]`。
- **4** `RegionStatus.Total` 现在只在 `fleet != ""` 时递增。
- **5** Top-N 现在过滤掉 `cpuCapacity <= 0 || memoryCapacity <= 0` 的 region/cluster。
- **6** `PlatformOverview` 已增加 5 秒请求超时。
- **7** 资源统计/实时用量查询已改为按固定顺序的切片，并用 `recordFirstErr` 保留首个错误。
- **10** README `Implemented Components` 表格已加入 Platform overview handler。
- **11** `/platform-overview` 的 400 响应描述/示例已单独定制。
- **12** `freshnessThreshold` 已抽成常量并在 `status.go` 复用。
- **13** `platformOverviewLimit` 已复用 `helpers.go` 中的 `parseLimit`。

### ❌ 仍需处理（提交前必须完成）

- **1** `ssh-info.yaml` 仍存在于工作区，**必须删除或移出仓库目录**，并加入 `.gitignore`。

---

## 新增建议项（不阻塞提交，但建议后续处理）

### 15. 5 秒超时对约 30 个顺序 PromQL 查询偏紧

- **文件：** `global-apiserver/internal/handlers/platform_overview.go:85`
- **问题：** 当前实现顺序执行约 30 个 instant query + 1 个 range query，5 秒超时在生产 Prometheus 延迟尖峰下容易触发 `context deadline exceeded`。
- **建议：** 对无依赖的查询组使用 `errgroup`/goroutine 并行化，或提高超时阈值。

### 16. `Running` 计数单元测试无法防止 PromQL 回归

- **文件：** `global-apiserver/internal/handlers/platform_overview_test.go:54`
- **问题：** mock 对 `count(global_cluster_node_ready_total > 0)` 只返回单个标量值；未来若误改回 `sum(...)`，测试仍会通过。
- **建议：** 补充返回多样本的 mock，或增加集成测试验证实际 PromQL 语义。

### 17. Top-N 排序仍使用 float64 相等比较

- **文件：** `global-apiserver/internal/handlers/platform_overview.go:382 / 399`
- **问题：** `sortedTopRegions`/`sortedTopClusters` 用 `==` 判断 CPUUsagePercent 相等。虽然当前 `percent` 在分母为 0 时返回 0 而不会产生 NaN，但若未来逻辑变化引入 NaN，会违反 `sort.Slice` 的严格弱序。
- **建议：** 使用 `math.IsNaN` 保护或在比较前做 NaN 兜底。

---

## 历史高危问题（已修复，保留记录）

### 1. `ssh-info.yaml` 包含明文 SSH 凭据 ⚠️ **未解决**

- **文件：** `ssh-info.yaml:1`
- **问题：** 未跟踪文件记录了 3 台内网主机的 root 用户名与明文密码。
- **风险：** 一旦执行 `git add .` 或误提交，仓库使用者即可获取主机 root 凭据，造成未授权访问与横向移动风险。
- **修复动作：**
  1. 立即删除或移出仓库目录。
  2. 将该文件加入 `.gitignore`。
  3. 如已意外 `git add`，执行 `git reset HEAD ssh-info.yaml` 并从暂存区移除。

---

### 2. 成员集群 `Running` 计数 PromQL 语义错误 ✅ **已修复**

- **文件：** `global-apiserver/internal/handlers/platform_overview.go:258`
- **修复前：** `"sum(global_cluster_node_ready_total > 0)"`
- **修复后：** `"count(global_cluster_node_ready_total > 0)"`

---

### 3. `cpuUsagePercentSeries` 在失败/空结果时返回 `null` ✅ **已修复**

- **文件：** `global-apiserver/internal/handlers/platform_overview.go:93, 184-189`
- **修复：** 初始化为空数组并在错误/空分支显式赋值空数组。

---

### 4. `RegionStatus.Total` 可能大于各状态桶之和 ✅ **已修复**

- **文件：** `global-apiserver/internal/handlers/platform_overview.go:230-236`
- **修复：** `Total` 初始化为 0，仅在 `fleet != ""` 时递增。

---

### 5. Top-N 排名包含缺失 capacity 的 region/cluster ✅ **已修复**

- **文件：** `global-apiserver/internal/handlers/platform_overview.go:304-306, 357-359`
- **修复：** 生成排名项前过滤 `cpuCapacity <= 0 || memoryCapacity <= 0`。

---

### 6. `PlatformOverview` 缺少请求级超时 ✅ **已修复**

- **文件：** `global-apiserver/internal/handlers/platform_overview.go:85-86`
- **修复：** 增加 `context.WithTimeout(r.Context(), 5*time.Second)`。

---

### 7. 查询错误信息因 map 遍历顺序而不稳定 ✅ **已修复**

- **文件：** `global-apiserver/internal/handlers/platform_overview.go:120-155, 157-198`
- **修复：** 查询改为切片按序执行，新增 `recordFirstErr` 保留首个错误。

---

### 8. Prometheus 客户端把 `NaN`/`Inf` 静默转为 0 ⚠️ **已知现有行为**

- **文件：** `global-apiserver/internal/prometheus/client.go:103`
- **现状：** `parseFloat` 对 `NaN`/`Inf` 返回 0，这是已有逻辑，新接口会继承。
- **风险：** 缺失 capacity 时 CPU 趋势点会变成 0%，掩盖真实异常。
- **建议：** 可在 `PlatformOverview` 中对关键指标做有效性检查并标记异常，或在 `parseFloat` 保留 `NaN`/`Inf` 让上层处理。

---

### 9. 查询失败仍返回 HTTP 200 ⚠️ **符合项目现有约定**

- **文件：** `global-apiserver/internal/handlers/platform_overview.go:106-109`
- **现状：** 与现有 handler 一致，查询失败时仅在 JSON `status` 中标记 `adapter_failure`，HTTP 状态码仍是 200。
- **风险：** 负载均衡器、缓存和通用 HTTP 客户端将响应视为成功，不会触发重试或告警。
- **建议：** 如需区分，可在 `lastErr != nil` 时返回 `http.StatusServiceUnavailable`；需与项目现有约定保持一致。

---

### 10. README 组件清单未更新 ✅ **已修复**

- **文件：** `global-apiserver/README.md:110-111`
- **修复：** 表格中已加入 Platform overview handler 行。

---

### 11. OpenAPI 400 响应对 `/platform-overview` 具有误导性 ✅ **已修复**

- **文件：** `global-apiserver/internal/apidoc/spec.go:602-608, 639-652`
- **修复：** `routeDoc` 新增 `BadRequestDesc`/`BadRequestExample`，`/platform-overview` 单独定制。

---

### 12. 300 秒新鲜度阈值重复硬编码 ✅ **已修复**

- **文件：** `global-apiserver/internal/handlers/helpers.go:17`, `status.go:110`
- **修复：** 抽为 `freshnessThreshold = 5 * time.Minute` 常量并复用。

---

### 13. `platformOverviewLimit` 重复实现 limit 解析 ✅ **已修复**

- **文件：** `global-apiserver/internal/handlers/platform_overview.go:116-118`, `helpers.go:69-78`
- **修复：** 复用 `parseLimit(raw, 5)`。

---

## 验证步骤

```bash
cd /Users/zhangpeng/GolandProjects/github.com/temp/global-support/global-apiserver
go test ./...
go vet ./...
go run ./cmd/apidocgen
# 确认 docs/openapi.json 与 docs/postman/global-apiserver.postman_collection.json 无 diff
git diff -- global-apiserver/docs/openapi.json global-apiserver/docs/postman/global-apiserver.postman_collection.json
```

并确认：

- `ssh-info.yaml` 不在 `git status` 的未跟踪文件列表中；
- 新增测试覆盖以下边界：
  - range query 返回空序列/失败时 `cpuUsagePercentSeries` 为 `[]`；
  - `fleet == ""` 的样本不计入 `RegionStatus.Total`；
  - 缺失 capacity 的 region/cluster 不出现在 Top-N 结果中；
  - `global_cluster_node_ready_total > 0` 改为 `count(...)` 后的语义。

---

## 已排除的误报

- `WorkspaceTotal` 使用 `count by (fleet, workspace)`：与 `/workspaces` 的 `(fleet, workspace)` 分组语义一致，不算 bug。
- Region health 依赖 `global_fleet_adapter_*` 指标：`AGENTS.md` 要求 Global Relay 暴露可观测的运行时指标，且部署 chart 中默认包含兼容 recording rules，因此该指标在 primary path 下可用。