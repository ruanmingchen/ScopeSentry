# 流量响应与主机封禁 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 在 ScopeSentry 中提供可审计、幂等、带真实引擎回执的手工封禁和解封能力，并消除源项目占位“告警处置成功”的误导。

**Architecture:** `block_host` 是封禁记录来源，`trafficengine` RPC 执行设备动作，Response Service 明确维护 REQUESTED、EXECUTING、APPLIED、FAILED、UNKNOWN 语义并进行查询对账。API 不提供通用 Map 处置接口；首个动作只支持 BLOCK_IP/UNBLOCK_IP，告警到响应通过明确 alertId/occurredAt 关联参数传递。

**Tech Stack:** Go 1.24、Gin、gybase、外部引擎 RPC、Redis 幂等键、LicenseGuard、审计

## Global Constraints

- 前置：引擎 RPC Client、`traffic:respond` 权限、共享 LicenseGuard 和审计能力可用。
- 只使用现有 `block_host` 和 `audit`；不建表、不改表。
- 只支持单 IP 封禁/解封；不支持网段批量封禁、域名封禁或任意设备命令。
- 只有 super_admin 默认拥有 `traffic:respond`；读列表使用 `traffic:read`。
- 所有写请求需要 requestId、idempotencyKey、reason、operator 和明确目标；幂等键保留 24 小时。
- 封禁前校验 IP、当前有效记录、白名单冲突和重复请求；白名单冲突默认拒绝。
- 源兼容 SID 公式 `sid = id + 1100000000` 必须集中封装并测试，不得散落在 Handler/SQL。
- RPC 超时或回执不明确返回 UNKNOWN，不得返回 APPLIED。
- 解封先获得引擎明确成功回执，再把现有记录状态更新为 0；引擎失败时记录保持 active。
- 禁止批量删除；封禁记录不提供删除接口。

---

## Prerequisite Gate

- [ ] Run: `Test-Path internal/platform/licensing; rg -n "type .*Guard|LicenseGuard" internal/platform/licensing internal/api/middleware`
- [ ] Expected: shared LicenseGuard exists and has state tests; if absent, stop this plan before Task 1. Response execution must never ship behind a traffic-local allow-all guard.

---

### Task 1: 定义响应动作和状态机

**Files:**
- Create: `internal/models/traffic_response.go`
- Create: `internal/services/traffic/response/state.go`
- Test: `internal/services/traffic/response/state_test.go`
- Modify: `internal/constants/permissions.go`

**Interfaces:**

```go
type ResponseAction string
const (
	ActionBlockIP   ResponseAction = "BLOCK_IP"
	ActionUnblockIP ResponseAction = "UNBLOCK_IP"
)

type ResponseStatus string
const (
	ResponseRequested ResponseStatus = "REQUESTED"
	ResponseExecuting ResponseStatus = "EXECUTING"
	ResponseApplied   ResponseStatus = "APPLIED"
	ResponseFailed    ResponseStatus = "FAILED"
	ResponseUnknown   ResponseStatus = "UNKNOWN"
)
```

- [ ] **Step 1: 写失败测试** — 合法转换、FAILED 重试、UNKNOWN 对账、APPLIED 不重复执行、非法动作和非法状态转换。
- [ ] **Step 2: 运行** — `go test ./internal/services/traffic/response -run TestState -v`；Expected: FAIL。
- [ ] **Step 3: 实现** — 定义 BlockRequest、UnblockRequest、BlockRecord、ExecutionReceipt；新增 `PermissionTrafficRespond`，仅 super_admin。
- [ ] **Step 4: 验证** — `gofmt -w internal/models/traffic_response.go internal/services/traffic/response internal/constants/permissions.go; go test ./internal/services/traffic/response -v`；Expected: PASS。
- [ ] **Step 5: 提交** — `feat: define traffic response contracts`。

---

### Task 2: 实现封禁 Repository

**Files:**
- Create: `internal/repositories/traffic/response/repository.go`
- Create: `internal/repositories/traffic/response/sql.go`
- Test: `internal/repositories/traffic/response/repository_test.go`

**Interfaces:**

```go
type Repository interface {
	Search(context.Context, models.BlockQuery) ([]BlockRecord, int64, error)
	FindByID(context.Context, uint64) (*BlockRecord, error)
	FindActiveByIP(context.Context, netip.Addr) (*BlockRecord, error)
	InsertBlock(context.Context, BlockRecord) (uint64, error)
	SetSID(context.Context, uint64, uint64) error
	MarkUnblocked(context.Context, uint64, time.Time) error
	InsertAudit(context.Context, AuditRecord) error
}
```

- [ ] **Step 1: 写 SQLMock 失败测试** — 全部/活跃/历史分页、按 IP 查询、insert、SID 更新、解封状态、受影响行数和审计。
- [ ] **Step 2: 运行** — `go test ./internal/repositories/traffic/response -v`；Expected: FAIL。
- [ ] **Step 3: 实现** — `status=1` 映射 active，`status=0` 映射 unblocked；所有更新使用明确 ID 和当前状态条件，避免重复解封覆盖。
- [ ] **Step 4: 验证** — `gofmt -w internal/repositories/traffic/response; go test ./internal/repositories/traffic/response -v`；Expected: PASS。
- [ ] **Step 5: 提交** — `feat: add traffic block repository`。

---

### Task 3: 扩展 Engine RPC 的封禁接口

**Files:**
- Modify: `internal/platform/trafficengine/client.go`
- Modify: `internal/platform/trafficengine/models.go`
- Test: `internal/platform/trafficengine/block_test.go`

**Endpoints:**

```text
/api/block_host/block
/api/block_host/unblock
```

- [ ] **Step 1: 用 httptest.Server 写失败测试** — block/unblock 成功、业务拒绝、超时、未知 JSON、重试边界和回执字段。
- [ ] **Step 2: 运行** — `go test ./internal/platform/trafficengine -run TestBlock -v`；Expected: FAIL。
- [ ] **Step 3: 实现** — 新路径加入固定 allowlist；响应必须解析 engineCode、message、receiptId；缺少明确成功标志视为 UNKNOWN。
- [ ] **Step 4: 验证** — `gofmt -w internal/platform/trafficengine; go test ./internal/platform/trafficengine -run TestBlock -v`；Expected: PASS。
- [ ] **Step 5: 提交** — `feat: add traffic block engine client`。

---

### Task 4: 实现白名单冲突检查和 SID 规则

**Files:**
- Create: `internal/services/traffic/response/precheck.go`
- Test: `internal/services/traffic/response/precheck_test.go`

**Interfaces:**

```go
func EngineBlockSID(recordID uint64) (uint64, error)
func PrecheckBlock(ctx context.Context, ip netip.Addr) error
```

- [ ] **Step 1: 写失败测试** — SID 正常值、溢出、已有 active、内部资产/监控范围白名单命中、无冲突。
- [ ] **Step 2: 运行** — `go test ./internal/services/traffic/response -run TestPrecheck -v`；Expected: FAIL。
- [ ] **Step 3: 实现** — SID 只在该函数生成；Precheck 复用 whitelist Service 的规范化匹配，不复制白名单 SQL。
- [ ] **Step 4: 验证** — `gofmt -w internal/services/traffic/response; go test ./internal/services/traffic/response -run TestPrecheck -v`；Expected: PASS。
- [ ] **Step 5: 提交** — `feat: validate traffic response targets`。

---

### Task 5: 实现封禁/解封编排和幂等

**Files:**
- Create: `internal/services/traffic/response/service.go`
- Create: `internal/services/traffic/response/idempotency.go`
- Test: `internal/services/traffic/response/service_test.go`

- [ ] **Step 1: 写 Fake Repository/RPC 失败测试** — 成功封禁、重复 IP、白名单拒绝、insert 失败、RPC 失败、RPC 超时 UNKNOWN、成功解封、解封 RPC 失败保持 active、重复幂等键。
- [ ] **Step 2: 运行** — `go test ./internal/services/traffic/response -run TestService -v`；Expected: FAIL。
- [ ] **Step 3: 实现封禁流程** — Redis `traffic:response:idempotency:<key>` SETNX；Precheck；插入 block_host；计算并更新 SID；调用 RPC；记录审计；返回真实 applyStatus。RPC 失败不能声称成功。
- [ ] **Step 4: 实现解封流程** — 读取 active 记录；RPC unblock；明确成功后更新状态和 end time；失败只审计错误，不更新 active 状态。
- [ ] **Step 5: 验证并提交** — `go test -race ./internal/services/traffic/response -v`；Expected: PASS。Commit: `feat: orchestrate traffic block actions`。

---

### Task 6: 注册封禁 API

**Files:**
- Create: `internal/api/handlers/traffic/response.go`
- Test: `internal/api/handlers/traffic/response_test.go`
- Modify: `internal/api/routes/traffic/traffic.go`
- Modify: i18n locale files
- Modify: Swagger generated files

**Endpoints:**

```text
POST  /api/traffic/blocks/search
POST  /api/traffic/blocks/active/search
POST  /api/traffic/blocks/history/search
POST  /api/traffic/blocks
PATCH /api/traffic/blocks/:id/unblock
```

- [ ] **Step 1: 写 Handler 失败测试** — read/respond 权限、LicenseGuard、非法 IP、reason 为空、白名单冲突 409、重复 active 409、UNKNOWN 回执和解封失败。
- [ ] **Step 2: 运行** — `go test ./internal/api/handlers/traffic -run TestResponse -v`；Expected: FAIL。
- [ ] **Step 3: 实现** — 三个查询接口使用 `traffic:read`；两个执行接口使用 `traffic:respond + LicenseGuard`；移除通用 `/alerts/action` 语义，不返回伪 SUCCESS。
- [ ] **Step 4: 验证** — `gofmt -w internal/api/handlers/traffic internal/api/routes/traffic; go test ./internal/api/handlers/traffic -run TestResponse -v`；Expected: PASS。
- [ ] **Step 5: 提交** — `feat: expose traffic response APIs`。

---

### Task 7: 故障回放和发布验收

**Files:**
- Create: `internal/services/traffic/response/service_integration_test.go`

- [ ] **Step 1: 在仿真 RPC 中回放** — 成功、拒绝、超时、连接断开、重复回调、解封失败和重试。
- [ ] **Step 2: 对账检查** — 每个引擎回执与 `block_host` active/history 结果一致；UNKNOWN 保留人工核对信息。
- [ ] **Step 3: 权限检查** — 只读账号无法写；manage 用户无法 respond；许可证失效时所有执行请求被服务端拒绝。
- [ ] **Step 4: 全量门禁** — `go test -race ./internal/platform/trafficengine/... ./internal/repositories/traffic/response/... ./internal/services/traffic/response/... ./internal/api/handlers/traffic/...; go test ./...; go vet ./...; git diff --check`；Expected: 全部通过。
- [ ] **Step 5: 提交** — `test: verify traffic response workflow`。
