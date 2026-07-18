# 流量告警只读闭环 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 在 ScopeSentry 中直接只读查询现有 gybase，交付告警列表、告警详情、关联流量和 HTTP/DNS 证据闭环。

**Architecture:** 新增独立 gybase 连接池；`repositories/traffic/alerts` 封装 `api_vulnerabilities`、规则、字典、流和事务 SQL；`services/traffic/alerts` 完成七天窗口、字段转换和证据合并；Gin Handler 只暴露目标项目契约。ScopeSentry 不建表、不同步数据、不写 gybase。

**Tech Stack:** Go 1.24、Gin、`database/sql`、`go-sql-driver/mysql`、`go-sqlmock`、ScopeSentry JWT/权限、Swag

## Global Constraints

- 前置路线图：`docs/superpowers/plans/2026-07-18-traffic-backend-migration-roadmap.md`。
- 数据表固定为 `api_vulnerabilities`、`api_suricata_rule`、`api_threat_type_dic`、`network_flow`、`network_flow_tx`。
- 不查询 `ThreatLog/ThreatLogAgg`，不创建 migration，不执行写 SQL。
- 默认时间范围最近 7 天，最大 7 天；页大小默认 50，最大 200。
- 详情必须传 `occurredAt`，告警定位窗口 ±1 小时，流和事务窗口 ±2 小时；禁止无时间条件的 ID 回退。
- DNS 候选最多 50 条；HTTP Body、payload 和单个事务内容必须设置响应大小上限。
- API 使用 `internal/api/response.PageResponse`；认证和 `traffic:read` 必须由服务端执行。
- gybase 不可用不阻塞 ScopeSentry 其他业务启动；流量接口返回 503。
- 禁止批量删除；本计划不删除文件。

---

### Task 1: 定义流量告警 API 和领域类型

**Files:**
- Create: `internal/models/traffic_alert.go`
- Create: `internal/models/traffic_evidence.go`
- Create: `internal/services/traffic/alerts/query.go`
- Test: `internal/services/traffic/alerts/query_test.go`

**Interfaces:**
- Produces: `models.TrafficAlertSearchRequest`、`TrafficAlertQuery`、`TrafficAlertListItem`、`TrafficAlertDetail`、`TrafficEvidenceStatus`。
- Produces: `NormalizeAlertQuery(req, now, location)`。
- Consumed by: Repository、Service、Handler。

- [ ] **Step 1: 写失败的查询规范测试**

```go
func TestNormalizeAlertQueryDefaultsToSevenDays(t *testing.T) {
	loc := time.FixedZone("CST", 8*60*60)
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, loc)
	got, err := NormalizeAlertQuery(models.TrafficAlertSearchRequest{}, now, loc)
	if err != nil {
		t.Fatal(err)
	}
	if !got.BeginTime.Equal(now.AddDate(0, 0, -7)) || !got.EndTime.Equal(now) {
		t.Fatalf("unexpected window: %v - %v", got.BeginTime, got.EndTime)
	}
	if got.Page != 1 || got.PageSize != 50 {
		t.Fatalf("unexpected paging: %d/%d", got.Page, got.PageSize)
	}
}
```

同时覆盖：超过 7 天截断、开始晚于结束、页大小 200 上限、IPv4/IPv6、非法 IP、四级 severity、超长 keyword。

- [ ] **Step 2: 运行失败测试**

Run: `go test ./internal/services/traffic/alerts -run TestNormalizeAlertQuery -v`

Expected: FAIL，类型或函数尚不存在。

- [ ] **Step 3: 实现固定类型和规范化函数**

```go
type TrafficAlertSearchRequest struct {
	Page          int    `json:"page"`
	PageSize      int    `json:"pageSize"`
	BeginTime     string `json:"beginTime"`
	EndTime       string `json:"endTime"`
	SourceIP      string `json:"sourceIp"`
	DestinationIP string `json:"destinationIp"`
	Severity      string `json:"severity"`
	SID           uint64 `json:"sid"`
	Keyword       string `json:"keyword"`
}

const (
	EvidenceFound          TrafficEvidenceStatus = "FOUND"
	EvidenceFoundMerged    TrafficEvidenceStatus = "FOUND_AND_MERGED"
	EvidenceNoTxID         TrafficEvidenceStatus = "NO_TX_ID"
	EvidenceNoL7           TrafficEvidenceStatus = "NO_L7_TRANSACTION"
	EvidenceTransactionMiss TrafficEvidenceStatus = "TX_NOT_FOUND"
)
```

- [ ] **Step 4: 运行并格式化**

Run: `gofmt -w internal/models/traffic_alert.go internal/models/traffic_evidence.go internal/services/traffic/alerts/query.go internal/services/traffic/alerts/query_test.go; go test ./internal/services/traffic/alerts -run TestNormalizeAlertQuery -v`

Expected: PASS。

- [ ] **Step 5: 提交**

```text
feat: define traffic alert contracts
```

---

### Task 2: 建立 gybase 只读连接层

**Files:**
- Modify: `internal/config/config.go`
- Modify: `cmd/main/main.go`
- Modify: `single-host-deployment.yml`
- Modify: `single-host-deployment-fix.yml`
- Create: `internal/platform/db/gybase/gybase.go`
- Test: `internal/platform/db/gybase/gybase_test.go`

**Interfaces:**
- Produces: `config.GybaseConfig`、`gybase.Init()`、`DB()`、`Available(ctx)`、`CheckRequiredTables(ctx)`、`Close()`、`ErrUnavailable`。
- Consumed by: Alert Repository、状态接口和所有后续流量计划。

- [ ] **Step 1: 写 DSN 与禁用状态测试**

```go
func TestBuildDSN(t *testing.T) {
	cfg := config.GybaseConfig{IP: "127.0.0.1", Port: 2881, Database: "gybase", Username: "reader", Password: "secret", Params: "parseTime=true&loc=Local"}
	got := BuildDSN(cfg)
	if !strings.Contains(got, "@tcp(127.0.0.1:2881)/gybase?") {
		t.Fatal("unexpected DSN shape")
	}
}

func TestDBDisabled(t *testing.T) {
	ResetForTest()
	_, err := DB()
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("expected ErrUnavailable, got %v", err)
	}
}
```

- [ ] **Step 2: 运行失败测试**

Run: `go test ./internal/platform/db/gybase -v`

Expected: FAIL，连接层尚不存在。

- [ ] **Step 3: 增加配置和连接池**

环境变量固定为：

```text
GYBASE_ENABLE
GYBASE_IP
GYBASE_PORT
GYBASE_DATABASE
GYBASE_USER
GYBASE_PASSWORD
GYBASE_PARAMS
```

默认连接参数：`charset=utf8mb4&parseTime=true&loc=Local&timeout=5s&readTimeout=15s`；最大连接 10、空闲连接 2、生命周期 900 秒。`Init()` 失败只记录不含 DSN 的错误；`main.go` 在路由创建前初始化，退出时 Close；不得调用 migration。`CheckRequiredTables` 使用固定 allowlist，分别执行 `SELECT 1 FROM <fixed_table> LIMIT 0` 检查五张 MVP 表；表名不得来自请求或配置。

- [ ] **Step 4: 验证**

Run: `gofmt -w internal/platform/db/gybase internal/config/config.go cmd/main/main.go; go test ./internal/platform/db/gybase -v`

Expected: PASS；`GYBASE_ENABLE=false` 时主程序仍可创建路由。

- [ ] **Step 5: 提交**

```text
feat: add read-only gybase connection
```

---

### Task 3: 实现告警、流和事务 Repository

**Files:**
- Create: `internal/repositories/traffic/alerts/repository.go`
- Create: `internal/repositories/traffic/alerts/records.go`
- Create: `internal/repositories/traffic/alerts/sql.go`
- Test: `internal/repositories/traffic/alerts/repository_test.go`
- Modify: `go.mod`
- Modify: `go.sum`

**Interfaces:**
- Consumes: `models.TrafficAlertQuery`、`gybase.DB()`。
- Produces: `Repository.SearchAlerts`、`FindAlert`、`FindFlow`、`FindTransaction`、`FindDNSCandidates`。

```go
type Repository interface {
	SearchAlerts(context.Context, models.TrafficAlertQuery) ([]AlertRecord, int64, error)
	FindAlert(context.Context, uint64, TimeWindow) (*AlertRecord, error)
	FindFlow(context.Context, uint64, TimeWindow) (*FlowRecord, error)
	FindTransaction(context.Context, uint64, uint64, TimeWindow) (*TransactionRecord, error)
	FindDNSCandidates(context.Context, uint64, TimeWindow, int) ([]TransactionRecord, error)
}
```

- [ ] **Step 1: 使用 SQLMock 写失败测试**

Run first: `go get -t github.com/DATA-DOG/go-sqlmock@v1.5.2`

覆盖无筛选分页、SID、IPv4、IPv6、severity、keyword、详情、流、事务、DNS 候选、`sql.ErrNoRows` 和数据库失败。断言列表 SQL 必须包含时间范围、`ORDER BY av.time DESC, av.id DESC` 和参数化 `LIMIT/OFFSET`。

- [ ] **Step 2: 运行失败测试**

Run: `go test ./internal/repositories/traffic/alerts -v`

Expected: FAIL，Repository 尚不存在。

- [ ] **Step 3: 移植并收敛源 SQL**

列表只查询必要字段；规则全文和 payload 只在详情查询。IPv4 使用二进制比较，IPv6 使用 `INET6_ATON/INET6_NTOA`。详情必须包含 `id` 和时间谓词；DNS 候选固定 `traffic_log_type=6`、按时间升序、上限 50。

- [ ] **Step 4: 验证只读边界**

Run: `go test ./internal/repositories/traffic/alerts -v; rg -n -i "insert|update|delete|replace|create|alter|drop|truncate" internal/repositories/traffic/alerts`

Expected: 测试 PASS；业务 SQL 零写操作命中。

- [ ] **Step 5: 提交**

```text
feat: query traffic alerts and evidence
```

---

### Task 4: 移植 HTTP/DNS 解析与证据合并

**Files:**
- Create: `internal/services/traffic/alerts/parser.go`
- Create: `internal/services/traffic/alerts/evidence.go`
- Test: `internal/services/traffic/alerts/parser_test.go`

**Interfaces:**
- Consumes: `alertsrepo.TransactionRecord`。
- Produces: `ParseTransaction(record)`、`MergeDNSEvidence(primary, candidates)`。

- [ ] **Step 1: 写失败的黄金样本测试**

测试标准 HTTP、缺少响应、DNS 单事务、DNS 请求/响应分离、重复 answer、畸形 JSON、空内容和超大 Body。DNS 合并断言相同域名或相邻 tx ID，answers 去重且顺序稳定。

- [ ] **Step 2: 运行失败测试**

Run: `go test ./internal/services/traffic/alerts -run "TestParse|TestMergeDNS" -v`

Expected: FAIL。

- [ ] **Step 3: 实现安全解析**

HTTP 输出 method、host、uri、statusCode、请求/响应 Header 摘要、Body 摘要和 username；DNS 输出 queryDomain、queryType、responseCode、answers。解析失败保留受限原始摘要，不写日志，不中断整个详情。

- [ ] **Step 4: 验证**

Run: `gofmt -w internal/services/traffic/alerts; go test ./internal/services/traffic/alerts -run "TestParse|TestMergeDNS" -v`

Expected: PASS。

- [ ] **Step 5: 提交**

```text
feat: parse traffic transaction evidence
```

---

### Task 5: 实现 Alert Service

**Files:**
- Create: `internal/services/traffic/alerts/service.go`
- Test: `internal/services/traffic/alerts/service_test.go`

**Interfaces:**

```go
type Service interface {
	SearchAlerts(context.Context, models.TrafficAlertSearchRequest) (*models.TrafficAlertPage, error)
	GetAlertDetail(context.Context, uint64, string) (*models.TrafficAlertDetail, error)
	Status(context.Context) (*models.TrafficSourceStatus, error)
}
```

- [ ] **Step 1: 用 Fake Repository 写失败测试**

覆盖列表映射、HTTP 详情、DNS 合并、无 tx ID、无 L7、事务未找到、告警不存在、gybase 不可用、原始字段缺失和 payload 截断。

- [ ] **Step 2: 运行失败测试**

Run: `go test ./internal/services/traffic/alerts -run "TestService" -v`

Expected: FAIL。

- [ ] **Step 3: 实现业务语义**

告警摘要固定表达“检测规则命中”，不得表达攻击成功；`matching_rule` 映射为 SID，`flow_id/tx_id` 只作为关联键。详情按 ±1 小时查告警、±2 小时查流/事务；DNS 最多合并 50 条。

- [ ] **Step 4: 验证**

Run: `gofmt -w internal/services/traffic/alerts; go test ./internal/services/traffic/alerts -v`

Expected: PASS。

- [ ] **Step 5: 提交**

```text
feat: assemble traffic alert details
```

---

### Task 6: 注册 API、权限和安全错误响应

**Files:**
- Create: `internal/api/handlers/traffic/alerts.go`
- Create: `internal/api/handlers/traffic/status.go`
- Create: `internal/api/routes/traffic/traffic.go`
- Test: `internal/api/handlers/traffic/alerts_test.go`
- Modify: `internal/api/routes/routes.go`
- Modify: `internal/constants/permissions.go`
- Modify: `internal/api/response/response.go`
- Modify: `internal/i18n/locales/zh-CN.json`
- Modify: `internal/i18n/locales/en-US.json`

**Interfaces:**
- Produces: `POST /api/traffic/alerts/search`、`GET /api/traffic/alerts/:id`、`GET /api/traffic/status`。
- All routes consume: `common.WithAuthAndPermission(constants.PermissionTrafficRead)`。

- [ ] **Step 1: 写 Handler 失败测试**

用 `httptest` 和 Fake Service 覆盖正常分页、非法 JSON、非法 ID、缺少 occurredAt、404、503、500、未登录和无权限。断言 500/503 响应不含 `SELECT`、`tcp(`、用户名或密码。

- [ ] **Step 2: 运行失败测试**

Run: `go test ./internal/api/handlers/traffic ./internal/api/routes/traffic -v`

Expected: FAIL。

- [ ] **Step 3: 实现路由和错误映射**

增加 `PermissionTrafficRead`，默认授予 super_admin/admin；`ServiceUnavailable` 返回 503 和通用 i18n 文案。Handler 不持有 `*sql.DB`，只依赖 Service 接口。状态接口同时检查 Ping 和五张 MVP 表；缺表返回 `available=false`、`reasonCode=SCHEMA_INCOMPATIBLE`，不得自动创建表。

- [ ] **Step 4: 验证**

Run: `gofmt -w internal/api/handlers/traffic internal/api/routes/traffic internal/constants/permissions.go internal/api/response/response.go; go test ./internal/api/handlers/traffic ./internal/api/routes/traffic -v`

Expected: PASS。

- [ ] **Step 5: 提交**

```text
feat: expose read-only traffic alert APIs
```

---

### Task 7: 真实库只读验证与交付

**Files:**
- Create: `internal/repositories/traffic/alerts/repository_integration_test.go`
- Modify: Swagger annotations and generated files under `docs/`

- [ ] **Step 1: 增加 `//go:build integration` 测试**

测试只允许 `PingContext`、`SELECT 1`、列表和已知详情查询；环境变量缺失时 `t.Skip`，禁止自动写测试数据。

- [ ] **Step 2: 验证数据库权限**

Run against the approved test connection: `SHOW GRANTS;`

Expected: 业务表只有 SELECT；无 INSERT、UPDATE、DELETE、CREATE、ALTER、DROP。

- [ ] **Step 3: 执行集成测试**

Run: `go test -tags=integration ./internal/repositories/traffic/alerts -v`

Expected: PASS；源库行数和内容不变化。

- [ ] **Step 4: 执行全量门禁**

Run: `go test ./...; go vet ./...; git diff --check`

Expected: 全部退出码 0。

- [ ] **Step 5: 提交**

```text
test: verify traffic alert integration
```
