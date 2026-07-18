# 流量检测后端迁移总路线图 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 在 ScopeSentry 中分阶段承接 cloud-platform 的流量检测后端能力，同时保持现有 gybase 表、MongoDB 扫描事实和 Redis 执行协议不变。

**Architecture:** ScopeSentry 通过独立 gybase 连接层使用现有表；Repository 隔离表结构，Service 承担产品语义、解析和聚合，Gin Handler 提供 ScopeSentry 契约。只读查询和写控制面严格分开，所有写操作仅使用已经存在的 gybase 表和外部引擎接口，不创建数据库对象。

**Tech Stack:** Go 1.24、Gin、`database/sql`、`go-sql-driver/mysql`、ScopeSentry JWT/权限、gybase、外部流量引擎 HTTP RPC、Swag

## Global Constraints

- 工作目录固定为 `D:\CodeWork\ScopeSentry`；源代码依据位于 `D:\CodeWork\cloud\cloud-platform`。
- 不创建、删除、修改任何数据库表、索引、视图、存储过程或 migration。
- 第一批只读接口使用只读数据库账号；写控制阶段使用独立最小权限账号，禁止复用只读账号。
- 保留 MongoDB 现有扫描/资产事实和 Redis `NodeTask:*`、`TaskInfo:*` 协议，不重构现有扫描链路。
- 后端业务代码放在 `internal/`，按 routes、handlers、services、repositories、models、platform integrations 分层。
- API 使用 `internal/api/response` 现有运行时约定；不得再新增第三套响应结构。
- 所有流量接口必须同时经过认证、服务端权限检查；写接口还必须经过共享 `LicenseGuard`。当前仓库尚无完整 `LicenseGuard` 时，写控制计划不得进入发布验收。
- 查询、管理、响应权限分离为 `traffic:read`、`traffic:manage`、`traffic:respond`、`traffic:import`。
- 不在响应或日志输出数据库密码、完整 DSN、规则包敏感路径、HTTP Body、payload 或底层 SQL 错误。
- Go 代码必须 `gofmt`；每阶段运行目标包测试、`go test ./...`、`go vet ./...`、`git diff --check`。
- 每次提交只暂存计划列出的文件，禁止 `git add .`；不得覆盖工作区现有用户改动。
- 禁止批量删除；本路线图不需要删除文件。

---

## 1. 当前代码事实

- 当前生产查询主链是 gybase 的 `api_vulnerabilities`、`network_flow`、`network_flow_tx`、`ThreatLog` 等表，不是主库 `traffic_logs`。
- 源项目 `TrafficConsumer.consume()` 的 `@KafkaListener` 已注释；Kafka 配置存在但不是当前自动运行的页面数据链。
- `alerts/index.vue` 和 `web/index.vue` 主要查询 `/traffic/api-vulnerabilities/*`；`/traffic/alerts/*` 对应旧 `ThreatLog`。
- `/traffic/alerts/action` 只返回 `PENDING/NOT_IMPLEMENTED`，不能当作处置成功链路迁移。
- dashboard 当前在前端并发请求多个接口，后端又并发执行统计；迁移时应统一统计窗口和 `dataAsOf`。
- 引擎、规则、知识包、白名单和封禁同时涉及 gybase、RPC、文件和审计，不能与只读查询作为一个发布批次。
- ScopeSentry 当前没有完整流量领域、响应编排、统一 Alert 生命周期或可用的共享 `LicenseGuard`。

## 2. 统一目录边界

```text
internal/
├── api/handlers/traffic/
├── api/routes/traffic/
├── models/traffic_*.go
├── platform/db/gybase/
├── platform/trafficengine/
├── repositories/traffic/
└── services/traffic/
```

- `platform/db/gybase`：连接池、可用性、超时和关闭；不得包含业务 SQL或 migration。
- `repositories/traffic`：现有表 SQL 和原始记录类型；只允许参数化查询或经授权的明确写操作。
- `services/traffic`：查询校验、字段语义、HTTP/DNS 解析、聚合、状态机和控制编排。
- `platform/trafficengine`：外部 RPC、请求/响应模型、超时和回执；不得直接依赖 Gin。
- `api/handlers/traffic`：绑定请求、调用 Service、映射 HTTP 状态；不得直接访问数据库。

## 3. 阶段与计划文件

| 顺序 | 交付能力 | 计划文件 | 发布门禁 |
|---:|---|---|---|
| 1 | 只读告警列表、详情、HTTP/DNS 证据、状态接口 | `2026-07-18-traffic-alert-mvp.md` | 必须首先完成 |
| 2 | `network_flow/network_flow_tx` 日志检索与事务分页 | `2026-07-18-traffic-flow-search.md` | 依赖阶段 1 |
| 3 | Dashboard、来源画像、登录分析、统计报表 | `2026-07-18-traffic-analytics.md` | 依赖阶段 1、2 |
| 4 | 引擎、协议、Suricata 规则、知识包、临时规则、情报 | `2026-07-18-traffic-engine-rules-knowledge.md` | 依赖 LicenseGuard 和写权限审批 |
| 5 | 三类全局白名单和配置发布 | `2026-07-18-traffic-whitelist.md` | 依赖阶段 4 的发布回执基础 |
| 6 | 手工封禁、解封、执行回执和对账 | `2026-07-18-traffic-response-block-host.md` | 依赖完整响应权限、LicenseGuard |
| 7 | `ThreatLog/ThreatLogAgg` 历史兼容及 Kafka 去留 | `2026-07-18-traffic-legacy-compatibility.md` | 只在业务确认需要后执行 |

## 4. 跨阶段固定 API

```text
POST /api/traffic/alerts/search
GET  /api/traffic/alerts/:id?occurredAt=yyyy-MM-dd HH:mm:ss
GET  /api/traffic/status

POST /api/traffic/flows/search
GET  /api/traffic/flows/:flowId?flowTime=...&txPage=1&txPageSize=100

POST /api/traffic/dashboard/overview
POST /api/traffic/dashboard/source-profiles
POST /api/traffic/dashboard/login-analysis
POST /api/traffic/dashboard/workbench-kpi
POST /api/traffic/dashboard/latest-disposition
POST /api/traffic/dashboard/stats-report
```

- Web 攻击视图使用 `alerts/search` 的筛选预设，不新增第二套 Web 告警领域。
- 第一阶段 `alerts/search` 的数据源固定为 `api_vulnerabilities`。
- 第七阶段若启用旧告警，只扩展内部数据源选择，不破坏默认 API 契约。

## 5. 权限矩阵

| 权限 | super_admin | admin | user | guest |
|---|---:|---:|---:|---:|
| `traffic:read` | 是 | 是 | 否 | 否 |
| `traffic:manage` | 是 | 否 | 否 | 否 |
| `traffic:import` | 是 | 否 | 否 | 否 |
| `traffic:respond` | 是 | 否 | 否 | 否 |

业务确认新的分析员角色后再调整矩阵；不得默认给普通用户控制权限。

## 6. 统一失败行为

| 场景 | HTTP | 客户端语义 |
|---|---:|---|
| 参数、IP、协议、时间非法 | 400 | 明确字段错误 |
| 未登录 | 401 | 需要登录 |
| 无权限 | 403 | 权限不足 |
| 记录不存在 | 404 | 数据不存在或不在查询窗口 |
| gybase/引擎不可用 | 503 | 数据源或执行端不可用 |
| 写请求重复 | 200/409 | 返回同一执行结果或幂等冲突 |
| 内部查询/解析异常 | 500 | 通用错误，不泄露底层信息 |

## 7. 总体验收顺序

- [ ] **Gate 1：只读边界** — Repository 中无写 SQL，数据库账号只有 SELECT，MVP 列表和详情通过真实库回放。
- [ ] **Gate 2：流量证据** — 流与事务分页稳定，HTTP/DNS 解析与源系统样本一致。
- [ ] **Gate 3：统计口径** — dashboard 所有部件使用相同窗口，返回 `dataAsOf` 和降级项。
- [ ] **Gate 4：控制面** — LicenseGuard、幂等、审计、desired/applied 状态和引擎回执齐备后才允许启用写路由。
- [ ] **Gate 5：响应面** — 封禁与解封经过权限、确认、回执和对账，HTTP 200 不代表执行成功。
- [ ] **Gate 6：兼容面** — 只有在业务确认历史数据价值后才启用旧 `ThreatLog`；Kafka 不因配置存在而自动恢复。

## 8. 总体验证命令

```powershell
gofmt -w internal/api/handlers/traffic internal/api/routes/traffic internal/models/traffic_*.go internal/platform/db/gybase internal/platform/trafficengine internal/repositories/traffic internal/services/traffic
go test ./internal/api/handlers/traffic/... ./internal/api/routes/traffic/... ./internal/platform/db/gybase/... ./internal/platform/trafficengine/... ./internal/repositories/traffic/... ./internal/services/traffic/... -v
go test ./...
go vet ./...
git diff --check
```

Expected: 所有命令退出码为 0；未启用写能力的阶段不得出现写 SQL；已有扫描、资产、任务测试保持通过。

## 9. 明确不归入本迁移的相邻能力

- 源项目 `/system/rule`、`rule/rule_audit/rule_sync_log` 是独立通用规则域，不等同于流量页面使用的 `api_suricata_rule`；本路线图只迁移后者。若要迁移通用规则域，应单独立项，不能并入 Traffic Repository。
- 源 `/traffic/alerts/action` 没有设备回执和持久化生命周期，因此不迁移该占位接口；真实 BLOCK/UNBLOCK 由响应计划提供。
- ScopeSentry 统一跨域 Alert、完整 IAM、共享 LicenseGuard 和中心侧能力不由流量模块私自实现；控制阶段把它们列为发布前置依赖。
- 前端迁移不在这些后端计划内；前端应在告警 MVP API 稳定后单独制定 Vue 3/TypeScript 计划。
