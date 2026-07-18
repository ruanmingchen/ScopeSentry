# 流量日志检索 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 在告警 MVP 之上交付 `network_flow` 列表、流量详情和 `network_flow_tx` 事务分页查询。

**Architecture:** 复用 gybase 连接、七天时间窗口、权限和事务解析器；新增独立 flows Repository/Service，避免告警 Service 承担通用流量检索。列表只查 `network_flow`，详情按 `flowId + flowTime` 限定分区窗口，并对事务执行数据库分页。

**Tech Stack:** Go 1.24、Gin、`database/sql`、gybase、现有 traffic alert 基础层

## Global Constraints

- 前置计划 `2026-07-18-traffic-alert-mvp.md` 已完成并通过真实库只读验证。
- 只查询 `network_flow` 和 `network_flow_tx`；不使用主库 `traffic_logs`。
- 默认与最大时间范围均为最近 7 天；页大小默认 50、最大 200。
- 流详情必须携带 `flowTime`，不得在全历史范围只按 `flow_id` 查询。
- `txPageSize` 默认 100、最大 200；不得一次把全部事务加载到内存。
- 源前端存在 `ruleId` 筛选但源 SQL未实现；目标接口第一版不声明该无效筛选。
- API 只读，权限固定为 `traffic:read`；不得新增写 SQL。
- 禁止批量删除；本计划不删除文件。

---

### Task 1: 定义 Flow 查询和响应类型

**Files:**
- Create: `internal/models/traffic_flow.go`
- Create: `internal/services/traffic/flows/query.go`
- Test: `internal/services/traffic/flows/query_test.go`

**Interfaces:**

```go
type TrafficFlowSearchRequest struct {
	Page          int    `json:"page"`
	PageSize      int    `json:"pageSize"`
	BeginTime     string `json:"beginTime"`
	EndTime       string `json:"endTime"`
	FlowID        string `json:"flowId"`
	SourceIP      string `json:"sourceIp"`
	DestinationIP string `json:"destinationIp"`
	Transport     string `json:"transportProtocol"`
	Application   string `json:"applicationProtocol"`
}
```

- [ ] **Step 1: 写失败测试** — 覆盖默认七天、页大小上限、flow ID 数值校验、IPv4/IPv6、TCP/UDP/ICMP 和 DNS/HTTP/TLS/SMTP/FTP/STUN/SSH 映射。
- [ ] **Step 2: 运行** — `go test ./internal/services/traffic/flows -run TestNormalizeFlowQuery -v`；Expected: FAIL。
- [ ] **Step 3: 实现** — 输出 `models.TrafficFlowQuery`、`TrafficFlowListItem`、`TrafficFlowDetail`、`TrafficTransactionPage`。
- [ ] **Step 4: 验证** — `gofmt -w internal/models/traffic_flow.go internal/services/traffic/flows; go test ./internal/services/traffic/flows -v`；Expected: PASS。
- [ ] **Step 5: 提交** — `feat: define traffic flow contracts`。

---

### Task 2: 实现 Flow Repository

**Files:**
- Create: `internal/repositories/traffic/flows/repository.go`
- Create: `internal/repositories/traffic/flows/records.go`
- Create: `internal/repositories/traffic/flows/sql.go`
- Test: `internal/repositories/traffic/flows/repository_test.go`

**Interfaces:**

```go
type Repository interface {
	SearchFlows(context.Context, models.TrafficFlowQuery) ([]FlowRecord, int64, error)
	FindFlow(context.Context, uint64, TimeWindow) (*FlowRecord, error)
	CountTransactions(context.Context, uint64, TimeWindow) (int64, error)
	ListTransactions(context.Context, uint64, TimeWindow, int, int) ([]TransactionRecord, error)
}
```

- [ ] **Step 1: 写 SQLMock 失败测试** — 断言时间范围、flow ID、二进制 IP、L4、`traffic_log_type`、`ORDER BY flow_end_time DESC,id DESC`、事务 `LIMIT/OFFSET`。
- [ ] **Step 2: 运行** — `go test ./internal/repositories/traffic/flows -v`；Expected: FAIL。
- [ ] **Step 3: 实现参数化 SQL** — 列表和 count 使用同一 where builder；详情按 `flow_id + flowTime±1小时`；事务按时间和 ID 升序。
- [ ] **Step 4: 只读检查** — `go test ./internal/repositories/traffic/flows -v; rg -n -i "insert|update|delete|replace|create|alter|drop|truncate" internal/repositories/traffic/flows`；Expected: PASS 且无写 SQL。
- [ ] **Step 5: 提交** — `feat: query network flows and transactions`。

---

### Task 3: 实现 Flow Service 和事务分页

**Files:**
- Create: `internal/services/traffic/flows/service.go`
- Test: `internal/services/traffic/flows/service_test.go`

**Interfaces:**

```go
type Service interface {
	SearchFlows(context.Context, models.TrafficFlowSearchRequest) (*models.TrafficFlowPage, error)
	GetFlowDetail(context.Context, uint64, string, int, int) (*models.TrafficFlowDetail, error)
}
```

- [ ] **Step 1: 用 Fake Repository 写失败测试** — 覆盖空列表、IPv4/IPv6、流不存在、事务 0 条、事务多页、txHasMore、畸形事务内容和数据库不可用。
- [ ] **Step 2: 运行** — `go test ./internal/services/traffic/flows -v`；Expected: FAIL。
- [ ] **Step 3: 实现** — 复用 alert MVP 的 `ParseTransaction`，返回 `txTotal/txPage/txPageSize/txHasMore`；不在 Service 循环请求单条事务。
- [ ] **Step 4: 验证** — `gofmt -w internal/services/traffic/flows; go test ./internal/services/traffic/flows -v`；Expected: PASS。
- [ ] **Step 5: 提交** — `feat: assemble traffic flow details`。

---

### Task 4: 注册 Flow API

**Files:**
- Create: `internal/api/handlers/traffic/flows.go`
- Test: `internal/api/handlers/traffic/flows_test.go`
- Modify: `internal/api/routes/traffic/traffic.go`
- Modify: `internal/i18n/locales/zh-CN.json`
- Modify: `internal/i18n/locales/en-US.json`

**Endpoints:**

```text
POST /api/traffic/flows/search
GET  /api/traffic/flows/:flowId?flowTime=yyyy-MM-dd HH:mm:ss&txPage=1&txPageSize=100
```

- [ ] **Step 1: 写 Handler 失败测试** — 正常分页、非法 flowId、缺少 flowTime、非法 txPage、404、503、认证和权限。
- [ ] **Step 2: 运行** — `go test ./internal/api/handlers/traffic -run TestFlow -v`；Expected: FAIL。
- [ ] **Step 3: 实现路由** — 两个接口均使用 `traffic:read`，响应采用 `PageResponse` 和详情对象。
- [ ] **Step 4: 验证** — `gofmt -w internal/api/handlers/traffic internal/api/routes/traffic; go test ./internal/api/handlers/traffic ./internal/api/routes/traffic -v`；Expected: PASS。
- [ ] **Step 5: 提交** — `feat: expose traffic flow APIs`。

---

### Task 5: 性能和真实库验收

**Files:**
- Create: `internal/repositories/traffic/flows/repository_integration_test.go`
- Modify: Swagger generated files under `docs/`

- [ ] **Step 1: 加 integration 测试** — 查询第一页、已知 flow 详情、事务第二页；不写测试数据。
- [ ] **Step 2: 检查执行计划** — 对批准的固定 SQL 执行 `EXPLAIN`，确认使用时间、flow ID、源/目的 IP 或类型索引，拒绝无时间谓词全表扫描。
- [ ] **Step 3: 运行** — `go test -tags=integration ./internal/repositories/traffic/flows -v`；Expected: PASS。
- [ ] **Step 4: 全量门禁** — `go test ./...; go vet ./...; git diff --check`；Expected: 全部退出码 0。
- [ ] **Step 5: 提交** — `test: verify traffic flow integration`。
