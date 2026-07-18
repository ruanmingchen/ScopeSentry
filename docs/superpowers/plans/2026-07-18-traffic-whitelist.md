# 流量全局白名单 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 在 ScopeSentry 中管理现有 `strategy_white` 三类白名单，并通过现有 `cp_to_engine_conf` 发布配置，返回可审计的提交状态。

**Architecture:** API 使用显式产品模型，不把源表 `white_type/threat_type_sub` 复用语义直接暴露给前端；Service 负责 IP、CIDR、域名、URL、重叠和重复校验，Repository 映射到现有表并写现有审计/发布表。发布状态与 CRUD 结果分开，数据库写成功不等于引擎已应用。

**Tech Stack:** Go 1.24、Gin、gybase、ScopeSentry 权限、LicenseGuard、Redis 幂等键

## Global Constraints

- 只使用现有 `strategy_white`、`audit`、`cp_to_engine_conf`；不建表、不改表。
- 固定三类产品模型：`TARGET_INTELLIGENCE`、`INTERNAL_ASSET_IP`、`MONITORED_IP_RANGE`。
- IP 方向显式为 `SOURCE/DESTINATION/ANY`；域名通配显式为 boolean；不得让一个 API 字段承担两种含义。
- 创建、修改、删除和发布使用 `traffic:manage`、共享 LicenseGuard、requestId、idempotencyKey 和审计。
- 读接口 `traffic:read`；默认只有 super_admin 可写。
- 删除只删除一个明确 ID；禁止批量删除。
- 配置发布写入现有类型 `audit_strategy_white_issued` 或 `global_white_list`；具体映射必须由测试固定。
- 数据库写成功返回 `SUBMITTED`；只有现有引擎回执能证明应用时才返回 `APPLIED`。

---

## Prerequisite Gate

- [ ] Run: `Test-Path internal/platform/licensing; rg -n "type .*Guard|LicenseGuard" internal/platform/licensing internal/api/middleware`
- [ ] Expected: shared LicenseGuard exists and rejects expired、revoked、clock_invalid. If absent, stop before Task 1; whitelist write routes must not be registered with a local stub.

---

### Task 1: 定义白名单产品契约和源表映射

**Files:**
- Create: `internal/models/traffic_whitelist.go`
- Create: `internal/services/traffic/whitelist/mapping.go`
- Test: `internal/services/traffic/whitelist/mapping_test.go`

**Interfaces:**

```go
type WhitelistCategory string
const (
	WhitelistTargetIntelligence WhitelistCategory = "TARGET_INTELLIGENCE"
	WhitelistInternalAssetIP    WhitelistCategory = "INTERNAL_ASSET_IP"
	WhitelistMonitoredIPRange   WhitelistCategory = "MONITORED_IP_RANGE"
)

type WhitelistDirection string
const (
	DirectionSource      WhitelistDirection = "SOURCE"
	DirectionDestination WhitelistDirection = "DESTINATION"
	DirectionAny         WhitelistDirection = "ANY"
)
```

- [ ] **Step 1: 写失败映射测试** — 三类 category 到 `white_type=1/2/3`；SOURCE/DESTINATION/ANY 到源编码；domain wildcard 映射；非法组合拒绝。
- [ ] **Step 2: 运行** — `go test ./internal/services/traffic/whitelist -run TestMapping -v`；Expected: FAIL。
- [ ] **Step 3: 实现双向映射** — `ToRecord(request)`、`ToModel(record)`；未知源编码保留 `UNKNOWN` 并禁止编辑，不能静默猜测。
- [ ] **Step 4: 验证** — `gofmt -w internal/models/traffic_whitelist.go internal/services/traffic/whitelist; go test ./internal/services/traffic/whitelist -v`；Expected: PASS。
- [ ] **Step 5: 提交** — `feat: define traffic whitelist contracts`。

---

### Task 2: 实现白名单验证器

**Files:**
- Create: `internal/services/traffic/whitelist/validator.go`
- Test: `internal/services/traffic/whitelist/validator_test.go`

- [ ] **Step 1: 写失败测试** — IPv4、IPv6、CIDR、范围起止、域名、通配域名、URL、空值、反向范围、完全重复、IP/CIDR 包含关系和编辑时排除自身。
- [ ] **Step 2: 运行** — `go test ./internal/services/traffic/whitelist -run TestValidate -v`；Expected: FAIL。
- [ ] **Step 3: 实现纯函数验证** — 使用 `net/netip`；域名转小写并去尾点；URL 只允许 http/https 且禁止凭据部分；输出规范化值供 Repository 保存。
- [ ] **Step 4: 验证** — `gofmt -w internal/services/traffic/whitelist; go test ./internal/services/traffic/whitelist -run TestValidate -v`；Expected: PASS。
- [ ] **Step 5: 提交** — `feat: validate traffic whitelists`。

---

### Task 3: 实现 Whitelist Repository

**Files:**
- Create: `internal/repositories/traffic/whitelist/repository.go`
- Create: `internal/repositories/traffic/whitelist/sql.go`
- Test: `internal/repositories/traffic/whitelist/repository_test.go`

**Interfaces:**

```go
type Repository interface {
	Search(context.Context, models.WhitelistQuery) ([]Record, int64, error)
	FindByID(context.Context, uint64) (*Record, error)
	FindOverlaps(context.Context, NormalizedTarget, *uint64) ([]Record, error)
	Create(context.Context, Record) (uint64, error)
	Update(context.Context, uint64, Record) error
	Delete(context.Context, uint64) error
	Publish(context.Context, PublishRecord) error
	Audit(context.Context, AuditRecord) error
}
```

- [ ] **Step 1: 写 SQLMock 失败测试** — 分页、类型筛选、重复/重叠查询、CRUD、受影响行数、publish type、审计和事务回滚。
- [ ] **Step 2: 运行** — `go test ./internal/repositories/traffic/whitelist -v`；Expected: FAIL。
- [ ] **Step 3: 实现参数化 SQL** — 所有 UPDATE/DELETE 都带明确 ID；Create/Update/Delete 与 audit 可使用同一数据库事务，外部引擎应用不纳入该事务。
- [ ] **Step 4: 验证** — `gofmt -w internal/repositories/traffic/whitelist; go test ./internal/repositories/traffic/whitelist -v`；Expected: PASS。
- [ ] **Step 5: 提交** — `feat: add traffic whitelist repository`。

---

### Task 4: 实现白名单 Service 和发布状态

**Files:**
- Create: `internal/services/traffic/whitelist/service.go`
- Test: `internal/services/traffic/whitelist/service_test.go`

- [ ] **Step 1: 用 Fake Repository 写失败测试** — 列表、创建、重复拒绝、重叠拒绝、编辑排除自身、删除不存在、发布失败、审计失败、重复幂等键。
- [ ] **Step 2: 运行** — `go test ./internal/services/traffic/whitelist -run TestService -v`；Expected: FAIL。
- [ ] **Step 3: 实现** — 规范化后查重叠；CRUD 成功后写发布记录；响应返回 record、publishStatus、requestId。使用 Redis `traffic:whitelist:idempotency:<key>`，TTL 24 小时，SETNX 保证同键只执行一次。
- [ ] **Step 4: 验证** — `go test -race ./internal/services/traffic/whitelist -v`；Expected: PASS。
- [ ] **Step 5: 提交** — `feat: manage traffic whitelists`。

---

### Task 5: 注册白名单 API

**Files:**
- Create: `internal/api/handlers/traffic/whitelist.go`
- Test: `internal/api/handlers/traffic/whitelist_test.go`
- Modify: `internal/api/routes/traffic/traffic.go`
- Modify: i18n locale files
- Modify: Swagger generated files

**Endpoints:**

```text
POST   /api/traffic/whitelists/search
POST   /api/traffic/whitelists
PUT    /api/traffic/whitelists/:id
DELETE /api/traffic/whitelists/:id
```

- [ ] **Step 1: 写 Handler 失败测试** — 读写权限、LicenseGuard、非法 category/direction/target、409 重复或重叠、404、发布失败状态。
- [ ] **Step 2: 运行** — `go test ./internal/api/handlers/traffic -run TestWhitelist -v`；Expected: FAIL。
- [ ] **Step 3: 实现** — Search 使用 `traffic:read`；其余使用 `traffic:manage + LicenseGuard`；写请求必须提供 requestId/idempotencyKey。
- [ ] **Step 4: 全量门禁** — `gofmt -w internal/api/handlers/traffic internal/api/routes/traffic; go test ./internal/repositories/traffic/whitelist/... ./internal/services/traffic/whitelist/... ./internal/api/handlers/traffic/...; go test ./...; go vet ./...; git diff --check`；Expected: 全部通过。
- [ ] **Step 5: 提交** — `feat: expose traffic whitelist APIs`。
