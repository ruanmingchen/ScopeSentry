# 流量引擎、规则与知识库控制 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 在 ScopeSentry 中安全承接采集协议、检测引擎、Suricata 规则、规则包、临时规则和情报导入能力，并明确 desired/applied 状态和外部引擎回执。

**Architecture:** 查询继续使用 gybase Repository；写操作由 Control Service 编排现有 gybase 表、外部引擎 RPC 和受控文件目录。所有控制请求带 requestId/idempotencyKey，先记录期望状态，再调用引擎并读取回执，最终返回明确的提交/应用/失败状态；不使用数据库事务伪装成跨数据库、RPC、文件的原子事务。

**Tech Stack:** Go 1.24、Gin、gybase、HTTP client、multipart、ScopeSentry 权限、共享 LicenseGuard、Redis、文件哈希

## Global Constraints

- 只使用现有表：`agreement_config`、`global_config`、`self_response_policy`、`ruleupdate`、`api_suricata_rule`、`temp_rule`、`SlIntel`、`cp_to_engine_conf`、`audit`。
- 不建表、不改表、不执行 DDL；上线前必须核实上述表在目标 gybase 实例均存在。
- 控制接口使用独立最小写权限账号；只读查询账号不得拥有写权限。
- 写接口必须经过认证、`traffic:manage` 或 `traffic:import`、共享 `LicenseGuard`、审计和幂等检查。
- 当前仓库没有完整 LicenseGuard 时，可以开发 Repository/Service/测试，但不得注册可用写路由或通过发布门禁。
- 引擎 RPC base URL 和允许路径必须配置化；禁止调用用户提供的任意 URL，避免 SSRF。
- RPC 超时固定：连接 3 秒、单次请求 10 秒；最多重试 2 次，仅重试网络错误和 502/503/504，不重试业务拒绝。
- 上传文件写入 ScopeSentry 受控目录，使用随机临时文件、SHA-256、大小上限和原子 rename；不得复用源项目绝对路径。
- 规则包最大 500 MiB、情报文件最大 600 MiB；超过上限在读取完整内容前拒绝。
- API 不得把 HTTP 200 等同于引擎应用成功；返回 `SUBMITTED/APPLIED/FAILED/UNKNOWN`。
- 禁止批量删除；删除包或临时规则时仅删除一个已解析且位于受控目录内的明确文件。

---

## Prerequisite Gate

- [ ] Run: `Test-Path internal/platform/licensing; rg -n "type .*Guard|LicenseGuard" internal/platform/licensing internal/api/middleware`
- [ ] Expected: licensing package and server-side guard middleware exist and have tests for active、expired、revoked、clock_invalid. If the package is absent, stop this plan before Task 1 and execute the platform licensing implementation plan; do not create a traffic-local bypass guard.

---

### Task 1: 定义控制契约、权限和状态

**Files:**
- Create: `internal/models/traffic_control.go`
- Modify: `internal/constants/permissions.go`
- Test: `internal/services/traffic/control/state_test.go`

**Interfaces:**

```go
type ApplyStatus string
const (
	ApplySubmitted ApplyStatus = "SUBMITTED"
	ApplyApplied   ApplyStatus = "APPLIED"
	ApplyFailed    ApplyStatus = "FAILED"
	ApplyUnknown   ApplyStatus = "UNKNOWN"
)

type ControlRequestMeta struct {
	RequestID      string `json:"requestId" binding:"required"`
	IdempotencyKey string `json:"idempotencyKey" binding:"required"`
}
```

- [ ] **Step 1: 写失败测试** — 固定状态枚举、requestId/idempotencyKey 必填、重复键返回同一结果、未知状态不映射成功。
- [ ] **Step 2: 运行** — `go test ./internal/services/traffic/control -run TestState -v`；Expected: FAIL。
- [ ] **Step 3: 实现** — 新增 `PermissionTrafficManage`、`PermissionTrafficImport`，默认仅 super_admin；定义协议、引擎、规则、包、临时规则 DTO。
- [ ] **Step 4: 验证** — `gofmt -w internal/models/traffic_control.go internal/constants/permissions.go; go test ./internal/services/traffic/control -v`；Expected: PASS。
- [ ] **Step 5: 提交** — `feat: define traffic control contracts`。

---

### Task 2: 实现受限 Engine RPC Client

**Files:**
- Create: `internal/config/traffic_engine.go`
- Modify: `internal/config/config.go`
- Create: `internal/platform/trafficengine/client.go`
- Create: `internal/platform/trafficengine/models.go`
- Test: `internal/platform/trafficengine/client_test.go`

**Allowed paths:**

```text
/api/rules_open/switch
/api/sniffer/status
/api/self_response/accused_switch
/api/suricata/rule
/api/custom/rule
```

- [ ] **Step 1: 用 httptest.Server 写失败测试** — 成功、业务拒绝、超时、502 重试、400 不重试、非法路径拒绝、base URL 非 http/https 拒绝。
- [ ] **Step 2: 运行** — `go test ./internal/platform/trafficengine -v`；Expected: FAIL。
- [ ] **Step 3: 实现 Client** — 构造时校验 base URL；方法按固定 path 调用；日志只记录 requestId、path、状态码和耗时，不记录规则正文或凭据。
- [ ] **Step 4: 验证** — `gofmt -w internal/platform/trafficengine internal/config; go test ./internal/platform/trafficengine -v`；Expected: PASS。
- [ ] **Step 5: 提交** — `feat: add traffic engine rpc client`。

---

### Task 3: 实现 Engine/Rule Repository

**Files:**
- Create: `internal/repositories/traffic/control/repository.go`
- Create: `internal/repositories/traffic/control/engine.go`
- Create: `internal/repositories/traffic/control/rules.go`
- Create: `internal/repositories/traffic/control/audit.go`
- Test: `internal/repositories/traffic/control/repository_test.go`

**Interfaces:**

```go
type Repository interface {
	ListProtocols(context.Context) ([]ProtocolRecord, error)
	UpdateProtocolStatus(context.Context, string, bool) error
	ListEngines(context.Context) ([]EngineRecord, error)
	UpdateEngineStatus(context.Context, string, bool) error
	SearchRules(context.Context, RuleQuery) ([]RuleRecord, int64, error)
	FindRule(context.Context, uint64) (*RuleRecord, error)
	UpdateRuleStatus(context.Context, uint64, bool) error
	PublishConfig(context.Context, string, []byte) error
	InsertAudit(context.Context, AuditRecord) error
}
```

- [ ] **Step 1: 写 SQLMock 失败测试** — 每个 SELECT/UPDATE、受影响行数 0、审计失败、发布表失败、参数化 SID/name。
- [ ] **Step 2: 运行** — `go test ./internal/repositories/traffic/control -v`；Expected: FAIL。
- [ ] **Step 3: 实现** — 只允许已列出的表和字段；UPDATE 必须带主键/唯一业务键；受影响行数不是 1 时返回冲突错误。
- [ ] **Step 4: 验证** — `gofmt -w internal/repositories/traffic/control; go test ./internal/repositories/traffic/control -v`；Expected: PASS。
- [ ] **Step 5: 提交** — `feat: add traffic engine repositories`。

---

### Task 4: 实现协议、引擎和规则控制 Service

**Files:**
- Create: `internal/services/traffic/control/engine.go`
- Create: `internal/services/traffic/control/rules.go`
- Create: `internal/services/traffic/control/idempotency.go`
- Test: `internal/services/traffic/control/engine_test.go`
- Test: `internal/services/traffic/control/rules_test.go`

- [ ] **Step 1: 写 Fake Repository/RPC 失败测试** — 查询、成功应用、RPC 拒绝、超时 UNKNOWN、重复幂等键、审计失败、数据库更新失败。
- [ ] **Step 2: 运行** — `go test ./internal/services/traffic/control -run "TestEngine|TestRule" -v`；Expected: FAIL。
- [ ] **Step 3: 实现编排** — 每个结果返回 desiredStatus、appliedStatus、applyStatus、requestId、message；RPC 失败不得返回 APPLIED。幂等使用现有 `internal/database/redis.Client`，固定键 `traffic:control:idempotency:<idempotencyKey>`、TTL 24 小时、SETNX 抢占；值保存 requestId、动作摘要和最终结果，重复相同动作返回原结果，重复键但动作摘要不同返回 409。
- [ ] **Step 4: 验证** — `go test -race ./internal/services/traffic/control -run "TestEngine|TestRule" -v`；Expected: PASS。
- [ ] **Step 5: 提交** — `feat: control traffic engines and rules`。

---

### Task 5: 实现安全文件存储

**Files:**
- Create: `internal/platform/trafficengine/files.go`
- Test: `internal/platform/trafficengine/files_test.go`

- [ ] **Step 1: 写失败测试** — 路径穿越、符号链接逃逸、大小上限、哈希、同名文件、单文件删除和临时文件清理。
- [ ] **Step 2: 运行** — `go test ./internal/platform/trafficengine -run TestFile -v`；Expected: FAIL。
- [ ] **Step 3: 实现** — `StoreUpload(reader, originalName, maxBytes)` 返回受控相对路径、SHA-256、大小；`DeleteFile(relativePath)` 校验 resolved path 仍在根目录且一次只删一个文件。
- [ ] **Step 4: 验证** — `gofmt -w internal/platform/trafficengine; go test ./internal/platform/trafficengine -run TestFile -v`；Expected: PASS。
- [ ] **Step 5: 提交** — `feat: secure traffic rule package storage`。

---

### Task 6: 实现规则包、临时规则和情报 Repository/Service

**Files:**
- Create: `internal/repositories/traffic/control/knowledge.go`
- Create: `internal/services/traffic/control/knowledge.go`
- Test: `internal/repositories/traffic/control/knowledge_test.go`
- Test: `internal/services/traffic/control/knowledge_test.go`

- [ ] **Step 1: 写失败测试** — 包查询/启停/删除、Suricata 导入、SlIntel 分批 1000、临时规则最大 100、恢复、引擎拒绝和文件回滚。
- [ ] **Step 2: 运行** — `go test ./internal/repositories/traffic/control ./internal/services/traffic/control -run TestKnowledge -v`；Expected: FAIL。
- [ ] **Step 3: 实现** — 文件先校验并落临时路径；数据库操作与 RPC 每一步记录状态；失败时只清理本请求创建的一个临时文件，不批量删除目录。
- [ ] **Step 4: 验证** — `gofmt -w internal/repositories/traffic/control internal/services/traffic/control; go test ./internal/repositories/traffic/control ./internal/services/traffic/control -run TestKnowledge -v`；Expected: PASS。
- [ ] **Step 5: 提交** — `feat: manage traffic knowledge packages`。

---

### Task 7: 注册控制 API 和发布门禁

**Files:**
- Create: `internal/api/handlers/traffic/control.go`
- Create: `internal/api/handlers/traffic/knowledge.go`
- Test: `internal/api/handlers/traffic/control_test.go`
- Modify: `internal/api/routes/traffic/traffic.go`
- Modify: i18n locale files
- Modify: Swagger generated files

**Endpoints:**

```text
GET   /api/traffic/engine/protocols
PATCH /api/traffic/engine/protocols/:name/status
GET   /api/traffic/engine/nodes
PATCH /api/traffic/engine/nodes/:id/status
POST  /api/traffic/rules/search
GET   /api/traffic/rules/:sid
PATCH /api/traffic/rules/:sid/status
POST  /api/traffic/rules/import
GET   /api/traffic/knowledge/packages
PATCH /api/traffic/knowledge/packages/:id/status
POST  /api/traffic/knowledge/packages/upload
GET   /api/traffic/knowledge/packages/:id/download
DELETE /api/traffic/knowledge/packages/:id
POST  /api/traffic/knowledge/intelligence/import
GET   /api/traffic/knowledge/temp-rules
POST  /api/traffic/knowledge/temp-rules
PATCH /api/traffic/knowledge/temp-rules/:id/status
PATCH /api/traffic/knowledge/temp-rules/:id/restore
DELETE /api/traffic/knowledge/temp-rules/:id
```

- [ ] **Step 1: 写 Handler 失败测试** — read/manage/import 权限分离、LicenseGuard 拒绝、幂等键缺失、文件过大、RPC 失败和状态响应。
- [ ] **Step 2: 运行** — `go test ./internal/api/handlers/traffic -run "TestControl|TestKnowledge" -v`；Expected: FAIL。
- [ ] **Step 3: 实现** — 读接口 `traffic:read`，状态修改 `traffic:manage`，上传导入 `traffic:import`；所有写接口必须附加 LicenseGuard。
- [ ] **Step 4: 全量门禁** — `go test -race ./internal/platform/trafficengine/... ./internal/repositories/traffic/control/... ./internal/services/traffic/control/... ./internal/api/handlers/traffic/...; go test ./...; go vet ./...; git diff --check`；Expected: 全部通过且 LicenseGuard 测试存在。
- [ ] **Step 5: 提交** — `feat: expose traffic engine management APIs`。
