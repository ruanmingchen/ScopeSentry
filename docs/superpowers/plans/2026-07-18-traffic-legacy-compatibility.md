# 旧 ThreatLog 兼容与 Kafka 去留 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 在不破坏默认 `api_vulnerabilities` 告警链的前提下，按明确业务价值兼容旧 `ThreatLog/ThreatLogAgg` 历史数据，并对源 Kafka 旁路作出可验证的保留或停止决定。

**Architecture:** 旧告警通过独立 legacy Repository 映射为已有 TrafficAlert API 模型；默认数据源仍是 `api-vulnerability`，只有显式 `dataSource=threat-log` 才查询旧表。Kafka 不因源配置存在而迁入 ScopeSentry；只有拿到正式生产者契约、容量和可靠性要求后，才另立 ingestion 子项目。

**Tech Stack:** Go 1.24、Gin、gybase、现有 traffic alert/analytics 模型

## Global Constraints

- 本计划不是首发依赖；只有业务确认必须查询旧历史告警后执行。
- 只查询现有 `ThreatLog`、`ThreatLogAgg`、`dns_threat_info`、`http_threat_info`、`http_proxy_threat_info`、`http_threat_rule_info`、`packet_threat_info`、`ip_threat_info`。
- 不建表、不改表、不写旧告警表。
- 默认 API 数据源始终为 `api-vulnerability`；禁止恢复源项目 `auto` 隐式切换导致同一接口口径漂移。
- 旧告警和新规则命中必须返回 `sourceSystem/sourceEventId/dataSource`，不得假装字段完全等价。
- `ThreatLogAgg` 仅用于显式历史聚合，不作为当前告警明细或默认 dashboard 数据源。
- Kafka 默认决策为 `KEEP_DISABLED`；不在 ScopeSentry 增加 Kafka 依赖、消费者或 `traffic_logs` 写入。
- 若未来确认 Kafka 必须启用，必须先提供版本化消息契约、消费语义、DLQ、重放、容量、幂等和监控要求，再创建独立计划。
- 禁止批量删除；本计划不删除源配置或文件。

---

### Task 1: 输出旧数据价值与字段覆盖检查

**Files:**
- Create: `docs/traffic/legacy-traffic-compatibility-decision.md`

- [ ] **Step 1: 执行只读计数** — 对批准的同一 7 天窗口分别统计 `api_vulnerabilities`、`ThreatLog`、两者按时间/端点/SID 的可关联率和仅旧表存在的事件数。
- [ ] **Step 2: 检查详情覆盖** — 每种详情表至少抽取一条脱敏样本，记录字段、空值率和关联键；不复制原始 payload 到文档。
- [ ] **Step 3: 固定执行结论** — 文档只允许 `MIGRATE_LEGACY_READ` 或 `DO_NOT_MIGRATE`。若旧表没有独立业务价值，选择后者并结束本计划。
- [ ] **Step 4: Kafka 结论** — 记录当前源 `@KafkaListener` 注释、页面不查询 `traffic_logs`、队列满丢弃和异常确认事实；结论固定 `KEEP_DISABLED`。
- [ ] **Step 5: 提交** — `docs: decide legacy traffic compatibility`。

---

### Task 2: 定义显式 legacy 数据源契约

**Files:**
- Modify: `internal/models/traffic_alert.go`
- Create: `internal/services/traffic/legacy/mapping.go`
- Test: `internal/services/traffic/legacy/mapping_test.go`

**Interfaces:**

```go
type TrafficAlertDataSource string
const (
	DataSourceAPIVulnerability TrafficAlertDataSource = "api-vulnerability"
	DataSourceThreatLog        TrafficAlertDataSource = "threat-log"
)
```

- [ ] **Step 1: 写失败映射测试** — 旧风险等级、状态、IPv4/IPv6、协议、规则、时间和详情类型映射；不等价字段输出空值和 capability flag。
- [ ] **Step 2: 运行** — `go test ./internal/services/traffic/legacy -run TestMapping -v`；Expected: FAIL。
- [ ] **Step 3: 实现** — AlertSearchRequest 增加 `dataSource`，空值固定默认 `api-vulnerability`；列表项增加 `sourceSystem/sourceEventId/capabilities`。
- [ ] **Step 4: 验证** — `gofmt -w internal/models/traffic_alert.go internal/services/traffic/legacy; go test ./internal/services/traffic/legacy -v`；Expected: PASS。
- [ ] **Step 5: 提交** — `feat: define legacy traffic source mapping`。

---

### Task 3: 实现 ThreatLog Repository

**Files:**
- Create: `internal/repositories/traffic/legacy/repository.go`
- Create: `internal/repositories/traffic/legacy/threatlog.go`
- Create: `internal/repositories/traffic/legacy/details.go`
- Test: `internal/repositories/traffic/legacy/repository_test.go`

**Interfaces:**

```go
type Repository interface {
	SearchThreatLogs(context.Context, LegacyQuery) ([]ThreatLogRecord, int64, error)
	FindThreatLog(context.Context, uint64, TimeWindow) (*ThreatLogRecord, error)
	FindDNSDetail(context.Context, uint64, TimeWindow) (*DNSDetailRecord, error)
	FindHTTPDetail(context.Context, uint64, TimeWindow) (*HTTPDetailRecord, error)
	FindPacketDetail(context.Context, uint64, TimeWindow) (*PacketDetailRecord, error)
	FindIPDetail(context.Context, uint64, TimeWindow) (*IPDetailRecord, error)
	HistoricalAggregate(context.Context, TimeWindow) ([]AggregateRecord, error)
}
```

- [ ] **Step 1: 写 SQLMock 失败测试** — 列表/详情必须带时间范围；协议详情表按 threat ID 和时间；Agg 仅在显式方法查询；未知详情类型不发无关 SQL。
- [ ] **Step 2: 运行** — `go test ./internal/repositories/traffic/legacy -v`；Expected: FAIL。
- [ ] **Step 3: 实现只读 SQL** — 不使用无时间的 ID fallback；宽表只选择 API 所需列；空详情表返回 capability 缺失而非整个告警 404。
- [ ] **Step 4: 只读检查** — `go test ./internal/repositories/traffic/legacy -v; rg -n -i "insert|update|delete|replace|create|alter|drop|truncate" internal/repositories/traffic/legacy`；Expected: PASS 且无写 SQL。
- [ ] **Step 5: 提交** — `feat: query legacy threat logs`。

---

### Task 4: 接入统一 Alert Service 和 API

**Files:**
- Create: `internal/services/traffic/legacy/service.go`
- Test: `internal/services/traffic/legacy/service_test.go`
- Modify: `internal/services/traffic/alerts/service.go`
- Modify: `internal/api/handlers/traffic/alerts.go`
- Test: `internal/api/handlers/traffic/alerts_test.go`
- Modify: Swagger generated files

- [ ] **Step 1: 写失败测试** — 默认 source 不变、显式 threat-log、未知 source 400、旧详情各协议、详情缺失、来源字段和能力标识。
- [ ] **Step 2: 运行** — `go test ./internal/services/traffic/legacy ./internal/services/traffic/alerts ./internal/api/handlers/traffic -run "TestLegacy|TestDataSource" -v`；Expected: FAIL。
- [ ] **Step 3: 实现显式分派** — Service 根据枚举选择 Repository；不得根据表是否有数据自动 fallback；详情 URL 仍要求 occurredAt。
- [ ] **Step 4: 验证** — `gofmt -w internal/services/traffic/legacy internal/services/traffic/alerts internal/api/handlers/traffic; go test ./internal/services/traffic/legacy ./internal/services/traffic/alerts ./internal/api/handlers/traffic -v`；Expected: PASS。
- [ ] **Step 5: 提交** — `feat: expose legacy traffic alerts`。

---

### Task 5: 历史统计和最终门禁

**Files:**
- Modify: `internal/services/traffic/analytics/statistics.go`
- Test: `internal/services/traffic/analytics/statistics_test.go`
- Create: `internal/repositories/traffic/legacy/repository_integration_test.go`

- [ ] **Step 1: 写失败测试** — 只有显式 `dataSource=threat-log-agg` 才调用 HistoricalAggregate；默认 analytics 仍使用 api_vulnerabilities。
- [ ] **Step 2: 实现历史统计分支** — 响应 source 必须标明 `ThreatLogAgg`，指标定义与新告警统计分开。
- [ ] **Step 3: 真实库只读回放** — `go test -tags=integration ./internal/repositories/traffic/legacy -v`；Expected: 固定窗口计数和抽样详情与源查询一致。
- [ ] **Step 4: 全量门禁** — `go test ./...; go vet ./...; git diff --check; rg -n "segmentio/kafka|sarama|KafkaListener|traffic_logs" go.mod internal`；Expected: 测试通过，目标后端没有新增 Kafka 消费或 traffic_logs 写链。
- [ ] **Step 5: 提交** — `test: verify legacy traffic compatibility`。
