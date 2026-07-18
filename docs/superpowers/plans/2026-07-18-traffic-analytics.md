# 流量态势、来源画像与统计 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 基于现有告警、流和事务表提供统一统计窗口的态势总览、来源画像、登录分析、工作台 KPI、最新处置和统计报表。

**Architecture:** Analytics Repository 只提供可复用的聚合查询，Service 固定统计口径、桶宽和降级规则；每个响应携带 `beginTime/endTime/dataAsOf/source/degraded`。不复制源前端九个请求各自决定窗口的行为，也不把 `ThreatLogAgg` 作为默认数据源。

**Tech Stack:** Go 1.24、Gin、gybase、现有 traffic alerts/flows Repository、标准库并发控制

## Global Constraints

- 前置计划 `traffic-alert-mvp` 和 `traffic-flow-search` 均完成。
- 默认数据源固定为 `api_vulnerabilities`、`network_flow`、`network_flow_tx`、`workbench_data`；不自动切换 `ThreatLogAgg`。
- 默认窗口 24 小时，最大 7 天；所有部件必须使用同一规范化窗口。
- 桶宽：≤6 小时用 5 分钟，≤24 小时用 15 分钟，其他使用 1 小时。
- 统计接口必须返回 `dataAsOf`、`source`、`degradedItems`，空数据和数据源失败不得混为一体。
- Web 攻击页面复用告警查询条件，不新建 Web 专属表或第二套告警 API。
- 来源画像总数必须来自明确 count 或标为 TopN；不得把当前返回行数冒充全量 total。
- SSH 登录分析在有可靠 parser 前返回 `supported=false`，不得伪造结果。
- 查询并发必须有上限并继承请求 context；禁止使用无界 common pool 等价实现。
- API 只读，权限 `traffic:read`；不创建表、不写 gybase。
- 禁止批量删除；本计划不删除文件。

---

### Task 1: 锁定统一 Analytics 契约

**Files:**
- Create: `internal/models/traffic_analytics.go`
- Create: `internal/services/traffic/analytics/window.go`
- Test: `internal/services/traffic/analytics/window_test.go`

**Interfaces:**

```go
type TrafficAnalyticsRequest struct {
	BeginTime string `json:"beginTime"`
	EndTime   string `json:"endTime"`
	Limit     int    `json:"limit"`
}

type TrafficAnalyticsMeta struct {
	BeginTime     string   `json:"beginTime"`
	EndTime       string   `json:"endTime"`
	DataAsOf      time.Time `json:"dataAsOf"`
	Source        string   `json:"source"`
	DegradedItems []string `json:"degradedItems"`
}
```

- [ ] **Step 1: 写失败测试** — 24 小时默认、7 天截断、5m/15m/1h 桶宽、TopN 默认 20 最大 50、同一窗口复用。
- [ ] **Step 2: 运行** — `go test ./internal/services/traffic/analytics -run TestWindow -v`；Expected: FAIL。
- [ ] **Step 3: 实现** — `NormalizeAnalyticsWindow(req, now, loc)` 和 `ResolveBucket(window)`；所有响应嵌入相同 Meta。
- [ ] **Step 4: 验证** — `gofmt -w internal/models/traffic_analytics.go internal/services/traffic/analytics; go test ./internal/services/traffic/analytics -v`；Expected: PASS。
- [ ] **Step 5: 提交** — `feat: define traffic analytics contracts`。

---

### Task 2: 实现聚合 Repository

**Files:**
- Create: `internal/repositories/traffic/analytics/repository.go`
- Create: `internal/repositories/traffic/analytics/sql.go`
- Create: `internal/repositories/traffic/analytics/records.go`
- Test: `internal/repositories/traffic/analytics/repository_test.go`

**Interfaces:**

```go
type Repository interface {
	CountAlerts(context.Context, TimeWindow) (int64, error)
	CountDistinctSources(context.Context, TimeWindow) (int64, error)
	CountDistinctRules(context.Context, TimeWindow) (int64, error)
	AlertTrend(context.Context, TimeWindow, time.Duration) ([]TrendRecord, error)
	TopSources(context.Context, TimeWindow, int) ([]SourceRecord, error)
	TopRules(context.Context, TimeWindow, int) ([]RuleRecord, error)
	SeverityDistribution(context.Context, TimeWindow) ([]BucketRecord, error)
	ThreatDistribution(context.Context, TimeWindow) ([]BucketRecord, error)
	DailyStatistics(context.Context, TimeWindow) ([]DailyRecord, error)
	LatestAlerts(context.Context, TimeWindow, int) ([]AlertRecord, error)
	LatestBlockRecords(context.Context, TimeWindow, int) ([]BlockRecord, error)
	WorkbenchKPI(context.Context, TimeWindow) (*WorkbenchRecord, error)
	TransactionsForLoginAnalysis(context.Context, TimeWindow, int) ([]TransactionRecord, error)
}
```

- [ ] **Step 1: 写 SQLMock 失败测试** — 每个查询断言时间谓词、稳定排序、limit、空结果和数据库错误；趋势断言桶表达式与目标桶宽一致。
- [ ] **Step 2: 运行** — `go test ./internal/repositories/traffic/analytics -v`；Expected: FAIL。
- [ ] **Step 3: 实现聚合 SQL** — 原始告警源固定为 `api_vulnerabilities`；`workbench_data` 仅用于可验证 KPI，不用于替代原始数量；资产数无法从当前表可靠得到时不返回虚假 0。
- [ ] **Step 4: 只读检查** — `go test ./internal/repositories/traffic/analytics -v; rg -n -i "insert|update|delete|replace|create|alter|drop|truncate" internal/repositories/traffic/analytics`；Expected: PASS 且无写 SQL。
- [ ] **Step 5: 提交** — `feat: query traffic analytics`。

---

### Task 3: 实现 Dashboard 聚合 Service

**Files:**
- Create: `internal/services/traffic/analytics/dashboard.go`
- Test: `internal/services/traffic/analytics/dashboard_test.go`

**Interfaces:**

```go
type DashboardService interface {
	Overview(context.Context, models.TrafficAnalyticsRequest) (*models.TrafficOverview, error)
	WorkbenchKPI(context.Context, models.TrafficAnalyticsRequest) (*models.TrafficWorkbenchKPI, error)
	LatestDisposition(context.Context, models.TrafficAnalyticsRequest) (*models.TrafficLatestDisposition, error)
}
```

- [ ] **Step 1: 用 Fake Repository 写失败测试** — 全成功、单部件失败、全部失败、空数据、超时取消、同一窗口、`dataAsOf` 一致。
- [ ] **Step 2: 运行** — `go test ./internal/services/traffic/analytics -run TestDashboard -v`；Expected: FAIL。
- [ ] **Step 3: 实现有界并发** — 最多 4 个并发查询；单部件失败加入 `degradedItems`，全部核心查询失败才返回 503；不使用裸 goroutine 泄漏请求。
- [ ] **Step 4: 验证** — `go test -race ./internal/services/traffic/analytics -run TestDashboard -v`；Expected: PASS，无竞态。
- [ ] **Step 5: 提交** — `feat: aggregate traffic dashboard`。

---

### Task 4: 实现来源画像和登录分析

**Files:**
- Create: `internal/services/traffic/analytics/source_profile.go`
- Create: `internal/services/traffic/analytics/login_analysis.go`
- Test: `internal/services/traffic/analytics/source_profile_test.go`
- Test: `internal/services/traffic/analytics/login_analysis_test.go`

- [ ] **Step 1: 写失败测试** — 来源 TopN、内部/外部来源特征、无地域、HTTP 用户名、认证状态、未知协议、SSH unsupported。
- [ ] **Step 2: 运行** — `go test ./internal/services/traffic/analytics -run "TestSource|TestLogin" -v`；Expected: FAIL。
- [ ] **Step 3: 实现** — 复用 HTTP/DNS parser；来源结果明确 `isTopN=true` 和 `limit`；只在能从事务字段判断时输出认证状态。
- [ ] **Step 4: 验证** — `gofmt -w internal/services/traffic/analytics; go test ./internal/services/traffic/analytics -run "TestSource|TestLogin" -v`；Expected: PASS。
- [ ] **Step 5: 提交** — `feat: add traffic source and login analysis`。

---

### Task 5: 实现统计报表 Service

**Files:**
- Create: `internal/services/traffic/analytics/statistics.go`
- Test: `internal/services/traffic/analytics/statistics_test.go`

- [ ] **Step 1: 写失败测试** — 日统计、等级分布、规则 Top、来源 Top、威胁类型分布、跨日窗口和空数据。
- [ ] **Step 2: 运行** — `go test ./internal/services/traffic/analytics -run TestStatistics -v`；Expected: FAIL。
- [ ] **Step 3: 实现** — 返回机器字段和产品 label 分离；所有 count 口径在响应中给出 `metricDefinitions`，避免把“规则数”“事件数”“来源数”混用。
- [ ] **Step 4: 验证** — `go test ./internal/services/traffic/analytics -run TestStatistics -v`；Expected: PASS。
- [ ] **Step 5: 提交** — `feat: add traffic statistics report`。

---

### Task 6: 关联现有 IP 资产并输出最新处置

**Files:**
- Create: `internal/services/traffic/analytics/asset_lookup.go`
- Create: `internal/services/traffic/analytics/asset_link.go`
- Create: `internal/services/traffic/analytics/disposition.go`
- Test: `internal/services/traffic/analytics/asset_link_test.go`
- Test: `internal/services/traffic/analytics/disposition_test.go`

**Interfaces:**

```go
type AssetLookup interface {
	FindIPAssets(context.Context, []string) (map[string]models.IPAsset, error)
}
```

- [ ] **Step 1: 写失败测试** — 精确 IPv4/IPv6 匹配、无资产、重复 IP 去重、Mongo 查询失败降级、最新 active/history 封禁映射。
- [ ] **Step 2: 运行** — `go test ./internal/services/traffic/analytics -run "TestAssetLink|TestDisposition" -v`；Expected: FAIL。
- [ ] **Step 3: 实现** — `asset_lookup.go` 包装 `internal/repositories/assets/ip.Repository.Find`，固定使用 `bson.M{"ip": bson.M{"$in": ips}}` 一次批量查询并按 `IPAsset.IP` 建 map；只在来源画像返回 `assetMatched/assetRef`，不修改 IPAsset。最新处置只读查询 `block_host`，明确 `status=1` active、`status=0` unblocked。
- [ ] **Step 4: 验证** — `gofmt -w internal/services/traffic/analytics; go test ./internal/services/traffic/analytics -run "TestAssetLink|TestDisposition" -v`；Expected: PASS。
- [ ] **Step 5: 提交** — `feat: link traffic analytics to assets`。

---

### Task 7: 注册 Analytics API

**Files:**
- Create: `internal/api/handlers/traffic/analytics.go`
- Test: `internal/api/handlers/traffic/analytics_test.go`
- Modify: `internal/api/routes/traffic/traffic.go`
- Modify: i18n locale files

**Endpoints:**

```text
POST /api/traffic/dashboard/overview
POST /api/traffic/dashboard/source-profiles
POST /api/traffic/dashboard/login-analysis
POST /api/traffic/dashboard/workbench-kpi
POST /api/traffic/dashboard/latest-disposition
POST /api/traffic/dashboard/stats-report
```

- [ ] **Step 1: 写 Handler 失败测试** — 六接口成功、非法窗口、部分降级、全部失败 503、认证和权限。
- [ ] **Step 2: 运行** — `go test ./internal/api/handlers/traffic -run TestAnalytics -v`；Expected: FAIL。
- [ ] **Step 3: 实现** — 所有接口使用 `traffic:read`，统一绑定 `TrafficAnalyticsRequest`，不接受前端指定 SQL 数据源。
- [ ] **Step 4: 验证** — `gofmt -w internal/api/handlers/traffic internal/api/routes/traffic; go test ./internal/api/handlers/traffic ./internal/api/routes/traffic -v`；Expected: PASS。
- [ ] **Step 5: 提交** — `feat: expose traffic analytics APIs`。

---

### Task 8: 统计口径和性能验收

**Files:**
- Create: `internal/repositories/traffic/analytics/repository_integration_test.go`
- Modify: Swagger generated files under `docs/`

- [ ] **Step 1: 建立固定回放窗口** — 使用批准的已知时间段，记录源 SQL 的事件数、来源数、规则数、趋势和 TopN 作为只读期望。
- [ ] **Step 2: 运行 integration 测试** — `go test -tags=integration ./internal/repositories/traffic/analytics -v`；Expected: 所有口径与固定窗口一致。
- [ ] **Step 3: 性能验证** — 对最慢聚合运行 `EXPLAIN`，检查时间索引；单接口 P95 目标在批准数据量下小于 2 秒，超时返回明确降级。
- [ ] **Step 4: 全量门禁** — `go test -race ./internal/services/traffic/analytics/...; go test ./...; go vet ./...; git diff --check`；Expected: 全部通过。
- [ ] **Step 5: 提交** — `test: verify traffic analytics`。
