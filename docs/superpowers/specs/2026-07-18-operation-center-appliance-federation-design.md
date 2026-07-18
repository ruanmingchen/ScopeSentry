# 安全运营中心与 ScopeSentry 一体机联邦管理详细设计

> 状态：已完成产品与架构评审，待进入实施计划。
>
> 日期：2026-07-18
>
> 范围：安全运营中心和客户一体机两端的客户/实例管理、注册激活、连接状态、运营摘要、SSO 下钻、授权许可、异常恢复及接口契约。

## 1. 执行摘要

ScopeSentry 的资产、扫描、网站风险、主机安全、Agent、蜜罐、流量检测、响应和本地报告等安全子系统，均以一体机形式部署在客户服务器。安全运营中心独立部署在运营方环境，负责维护客户及一体机目录、展示客户使用情况、汇总实例状态，并允许运营人员通过一次性 SSO Ticket 下钻到指定客户的一体机。

本设计采用“双侧完整设计、分仓分阶段实现”：

- 安全运营中心是多客户控制面，拥有客户、一体机、许可证、快照和下钻记录。
- ScopeSentry 一体机是单客户数据面，保留全部本地安全业务事实和执行能力。
- 两端不共享数据库，只通过版本化 Connector、Federation 和 SSO 契约交互。
- 一体机主动注册、发送心跳和运营摘要；中心仅在连接测试、实例刷新和下钻前按需访问一体机。
- 默认支持公网 HTTPS 直连，同时建模仅允许出站和隔离离线场景。
- 激活码只用于首次绑定；签名许可证决定服务期限。许可证到期后立即关闭全部业务执行，只保留登录、续费和基础管理。
- 本期不声明永久性的跨边界数据或控制能力禁止清单。实际开放范围通过 `contractVersion`、`capabilities` 和 `scopes` 逐版本定义。

## 2. 当前代码基线

当前仓库已经具备以下一体机侧基础：

- `/federation/v1/health`、`overview`、`widgets/:code` 和 `metrics/metadata`。
- Federation HMAC-SHA256 请求签名、时间窗和 nonce 校验。
- `/external/sso/consume` Ticket 验签和持久化 nonce 防重放。
- `secret_ref`、`external_system`、`external_credential` 和 `ops_ticket_nonce`。
- 五项 Mongo 实时指标：资产、子域名、敏感信息、URL 和漏洞总数。
- MongoDB 扫描/资产事实源、Redis `NodeTask:*` 和 `TaskInfo:*` 扫描执行链路。

当前缺口：

- 没有中心侧客户和一体机目录。
- 没有一体机主动注册、激活、心跳、摘要推送和 Outbox。
- 没有正式的服务期限许可证、续费、临期提醒和执行闸门。
- 当前 Federation 签名未覆盖查询参数，nonce 只保存在进程内。
- 当前 SSO 返回 JSON `sessionToken`，尚未形成浏览器安全 Cookie 和本地身份映射。
- 当前运营中心只是单实例实时统计，不是多客户中心读模型。

本设计保留现有扫描主链路和 Mongo/Redis 事实源，不修改 `NodeTask`/`TaskInfo` ABI。

## 3. 术语

| 术语 | 定义 |
|---|---|
| 安全运营中心 | 独立部署的多客户控制面。 |
| 一体机 | 部署在单个客户服务器上的完整 ScopeSentry 平台。 |
| Connector | 一体机主动调用中心的出站连接组件。 |
| Federation | 中心按需调用一体机的版本化机器接口。 |
| Enrollment Token | 一次性激活码，只用于首次绑定。 |
| License Entitlement | 中心签发的不可变、可离线验证的授权许可。 |
| Summary Snapshot | 一体机在某个时间点生成的运营指标快照。 |
| Drilldown Launch | 中心发起的一次下钻记录。 |
| External Session | 一体机为已验证中心用户创建的短时本地会话。 |
| Execution Lease | 后续供扫描节点自检执行授权的短期租约，不占用 `NodeTask` ABI。 |

## 4. 目标与非目标

### 4.1 目标

1. 中心准确展示客户数、一体机总数、在线状态、版本和许可证状态。
2. 一体机能够主动注册、持续心跳、可靠推送摘要并在断网后恢复。
3. 中心能够按需查询公网可达的一体机，而不是在首页实时扇出。
4. 中心运营人员能够安全下钻到指定一体机，并由一体机执行本地授权。
5. 支持三年等固定期限授权，临期提醒、到期关闭业务、续费恢复。
6. 公网直连、仅出站和隔离离线采用同一实例模型。
7. 中心故障不影响未到期许可证下的一体机本地业务。

### 4.2 本期非目标

1. 不在当前 ScopeSentry 仓库实现安全运营中心业务代码。
2. 不迁移现有扫描、资产和结果集合。
3. 不建立中心与一体机共享数据库。
4. 不在本期实现反向隧道、VPN 或专线产品；只保留连接模式和扩展字段。
5. 不在本期实现中心对一体机的远程扫描或响应动作。
6. 不把本期接口范围解释为未来永久禁止传递其他数据或控制能力。

## 5. 架构决策

| 编号 | 决策 |
|---|---|
| A01 | 中心与一体机独立部署、独立数据库、独立权限域。 |
| A02 | 一体机主动注册、心跳和推送摘要；中心按需拉取。 |
| A03 | 中心首页只读中心快照，禁止逐实例实时扇出。 |
| A04 | 一体机连接状态、生命周期状态和许可证状态分开建模。 |
| A05 | 机器接口第一期使用现有 HMAC-SHA256；凭证按方向分离。 |
| A06 | 许可证使用 Ed25519 非对称签名；一体机不持有签名私钥。 |
| A07 | Ticket 一次性、短时、绑定 `aud=applianceId`，落地后换本地 Cookie 会话。 |
| A08 | 许可证到期没有业务宽限期，到期立即关闭全部业务执行。 |
| A09 | 一体机 Connector 使用 Outbox 实现最终送达和幂等。 |
| A10 | 现有 Mongo/Redis 扫描事实源和节点 ABI 保持不变。 |

## 6. 部署拓扑

```mermaid
flowchart LR
  subgraph OC[安全运营中心]
    CUI[中心前端]
    CAPI[中心 API]
    CR[客户与实例目录]
    CM[指标快照]
    CL[许可证服务]
    CD[下钻与 Ticket 服务]
    CDB[(中心关系数据库)]
  end

  subgraph A1[客户 A 一体机]
    A1C[Connector]
    A1F[Federation API]
    A1S[SSO Consumer]
    A1L[License Guard]
    A1B[本地安全业务]
    A1DB[(Mongo / Redis / OceanBase)]
  end

  subgraph A2[客户 B 一体机]
    A2C[Connector]
    A2F[Federation API]
    A2S[SSO Consumer]
    A2L[License Guard]
    A2B[本地安全业务]
    A2DB[(Mongo / Redis / OceanBase)]
  end

  CUI --> CAPI
  CAPI --> CR
  CAPI --> CM
  CAPI --> CL
  CAPI --> CD
  CR --> CDB
  CM --> CDB
  CL --> CDB
  CD --> CDB

  A1C -->|注册 / 心跳 / 摘要 / 许可回执| CAPI
  A2C -->|注册 / 心跳 / 摘要 / 许可回执| CAPI
  CAPI -->|按需 Federation| A1F
  CAPI -->|按需 Federation| A2F
  CUI -.浏览器 Ticket 下钻.-> A1S
  CUI -.浏览器 Ticket 下钻.-> A2S

  A1L --> A1B
  A2L --> A2B
  A1B --> A1DB
  A2B --> A2DB
```

## 7. 组件边界

### 7.1 安全运营中心

| 组件 | 职责 |
|---|---|
| Customer Registry | 客户主档、状态、联系人和标签。 |
| Appliance Registry | 一体机身份、连接模式、端点、版本和状态。 |
| Connector Ingress | 接收注册、激活、心跳、摘要和许可回执。 |
| Metrics Read Model | 保存并查询一体机指标快照。 |
| License Service | 签发、续费、撤销、交付许可证和生成提醒。 |
| Credential Service | 管理每台一体机的方向隔离凭证。 |
| Drilldown Broker | 创建下钻记录、签发 Ticket 和记录结果。 |
| Center Audit | 记录客户、实例、凭证、授权和下钻操作。 |

### 7.2 ScopeSentry 一体机

| 组件 | 职责 |
|---|---|
| Appliance Identity | 保存中心、客户、一体机和连接身份。 |
| Connector Client | 主动注册、心跳、摘要、许可同步和重试。 |
| Connector Outbox | 可靠保存待发送事件。 |
| Summary Projector | 从现有 Mongo 事实源生成不可变快照。 |
| Federation Provider | 对中心提供按需查询接口。 |
| SSO Consumer | 消费 Ticket、映射身份、创建短会话。 |
| Licensing | 验签、安装、评估、提醒和执行闸门。 |
| Local Audit | 记录注册、授权、下钻、拒绝和执行关闭事件。 |

## 8. 端到端流程

```mermaid
sequenceDiagram
  autonumber
  actor Admin as 中心管理员
  actor Operator as 中心运营人员
  participant UI as 安全运营中心前端
  participant Center as 安全运营中心 API
  participant CDB as 中心数据库
  participant Connector as 一体机 Connector
  participant Appliance as 一体机 Federation/SSO
  participant ADB as 一体机本地存储
  participant Browser as 运营人员浏览器

  rect rgb(240,246,255)
    Admin->>UI: 创建客户和待激活一体机
    UI->>Center: POST /api/v1/customers
    UI->>Center: POST /api/v1/customers/{id}/appliances
    Center->>CDB: 写入 customer / appliance
    UI->>Center: POST /api/v1/appliances/{id}/enrollment-token
    Center->>CDB: 保存激活码摘要和有效期
    Center-->>UI: 一次性 enrollmentToken
  end

  rect rgb(241,255,244)
    Connector->>Center: POST /connector/v1/enroll
    Center->>CDB: 校验激活码、设备和客户
    alt 激活码无效
      Center-->>Connector: ENROLLMENT_TOKEN_INVALID
    else 激活码有效
      Center->>CDB: 生成方向隔离凭证
      Center-->>Connector: customerId / applianceId / 凭证 / 策略
      Connector->>ADB: 加密保存身份、凭证和初始许可
      Connector->>Center: POST /connector/v1/appliances/{id}/activate
      Center->>CDB: 消费激活码并激活设备
    end
  end

  rect rgb(255,250,238)
    loop 默认每 60 秒
      Connector->>Center: PUT heartbeat（签名）
      Center->>CDB: 更新当前健康和连接状态
    end
    loop 默认每 5 分钟或指标变化
      Connector->>ADB: 生成 SummarySnapshot
      Connector->>Center: PUT summary（snapshotId 幂等）
      Center->>CDB: 写入快照和指标
    end
  end

  rect rgb(249,243,255)
    Operator->>UI: 打开客户和一体机列表
    UI->>Center: GET /api/v1/customers 或 /appliances
    Center->>CDB: 查询中心读模型
    Center-->>UI: 客户数、实例数、在线和许可证状态
  end

  rect rgb(239,252,252)
    Operator->>UI: 要求刷新实例
    UI->>Center: POST connection-test
    alt public_direct
      Center->>Appliance: GET manifest / overview（签名）
      Appliance->>ADB: 读取同一快照
      Appliance-->>Center: 最新快照
      Center->>CDB: 更新中心读模型
    else outbound_only 或 offline
      Center-->>UI: 返回最近一次推送及连接说明
    end
  end

  rect rgb(255,241,246)
    Operator->>UI: 点击进入一体机
    UI->>Center: POST /api/v1/appliances/{id}/drilldowns
    Center->>CDB: 创建 launchId
    Center-->>UI: launchUrl
    Browser->>Center: GET launchUrl
    Center-->>Browser: 自动提交 Ticket 的表单
    Browser->>Appliance: POST /external/sso/consume
    Appliance->>Appliance: 校验签名、aud、时间和 nonce
    Appliance->>ADB: 映射本地身份并创建短会话
    Appliance-->>Browser: Set-Cookie + 303 target
    Browser->>Appliance: GET 本地 target
    Appliance-->>Browser: 展示一体机页面
  end
```

## 9. 统一接口约定

### 9.1 版本

- 管理面：`/api/v1`。
- 中心接收面：`/connector/v1`。
- 一体机 Federation：保留 `/federation/v1`。
- 请求头携带 `X-Contract-Version: 1.0`。
- 双方在 `manifest` 和注册响应中声明支持的版本与能力。
- 不支持版本返回 HTTP `426` 和 `CONTRACT_VERSION_UNSUPPORTED`。

### 9.2 请求头

```http
X-Contract-Version: 1.0
X-Key-Id: key_...
X-Timestamp: 1784340000
X-Nonce: random
X-Signature: hex-hmac-sha256
X-Request-Id: req_...
Idempotency-Key: evt_...   # 机器写请求必填
```

### 9.3 HMAC 规范字符串

签名覆盖查询参数。查询参数按键和值 UTF-8 字典序排序，RFC 3986 编码；重复键保留全部值。

```text
UPPER(method)
normalizedPath
canonicalQuery
timestamp
nonce
hex(sha256(body))
```

### 9.4 成功和错误信封

成功：

```json
{
  "requestId": "req_01J...",
  "data": {}
}
```

错误：

```json
{
  "code": "APPLIANCE_NOT_ACTIVE",
  "message": "appliance is not active",
  "requestId": "req_01J...",
  "retryable": false,
  "details": {}
}
```

### 9.5 幂等

- 中心以调用方身份加 `Idempotency-Key` 建唯一键。
- 相同 Key、相同 payload hash 返回首次结果。
- 相同 Key、不同 payload hash 返回 `409 IDEMPOTENCY_CONFLICT`。
- `snapshotId`、`eventId`、`launchId` 和 `licenseId` 均为业务幂等标识。

## 10. 安全运营中心管理 API

### 10.1 客户与实例

| 方法 | 路径 | 用途 |
|---|---|---|
| POST | `/api/v1/customers` | 创建客户。 |
| GET | `/api/v1/customers` | 查询客户及使用汇总。 |
| GET | `/api/v1/customers/{customerId}` | 客户详情。 |
| PATCH | `/api/v1/customers/{customerId}` | 修改客户主档和状态。 |
| POST | `/api/v1/customers/{customerId}/appliances` | 创建待激活一体机。 |
| GET | `/api/v1/appliances` | 查询一体机。 |
| GET | `/api/v1/appliances/{applianceId}` | 一体机详情。 |
| POST | `/api/v1/appliances/{applianceId}/enrollment-token` | 签发一次性激活码。 |
| POST | `/api/v1/appliances/{applianceId}/connection-test` | 连接测试和按需刷新。 |
| POST | `/api/v1/appliances/{applianceId}/credentials/rotate` | 发起凭证轮换。 |
| GET | `/api/v1/appliances/{applianceId}/metrics` | 查询指标快照。 |
| GET | `/api/v1/appliances/{applianceId}/events` | 查询实例事件。 |

创建客户：

```json
{
  "code": "customer-code",
  "name": "客户名称",
  "tags": ["region-south"],
  "contacts": [
    {"name": "联系人", "email": "contact@example.com", "mobile": ""}
  ]
}
```

创建一体机：

```json
{
  "name": "生产一体机",
  "expectedAccessMode": "public_direct",
  "tags": ["production"]
}
```

客户列表至少返回：

```json
{
  "items": [
    {
      "customerId": "cus_...",
      "customerName": "客户名称",
      "applianceTotal": 2,
      "applianceOnline": 1,
      "licenseActive": 1,
      "licenseExpiring": 1,
      "licenseExpired": 0,
      "lastSummaryAt": "2026-07-18T10:00:00+08:00"
    }
  ],
  "total": 1
}
```

“正在使用客户数”定义为：客户状态为 `active`，且至少存在一台生命周期为 `active`、许可证为 `active` 或 `expiring` 的一体机。在线客户数另行统计，不与已授权客户数混用。

### 10.2 下钻

| 方法 | 路径 | 用途 |
|---|---|---|
| POST | `/api/v1/appliances/{id}/drilldowns` | 创建下钻。 |
| GET | `/api/v1/drilldowns/{launchId}/launch` | 生成浏览器自动提交表单。 |
| GET | `/api/v1/drilldowns/{launchId}` | 查询下钻结果。 |

请求：

```json
{
  "target": "/asset-information",
  "context": {
    "metricCode": "asm.asset.total",
    "filters": {}
  },
  "reason": "customer_operation"
}
```

响应：

```json
{
  "launchId": "dl_01J...",
  "launchUrl": "/api/v1/drilldowns/dl_01J.../launch",
  "expiresAt": "2026-07-18T10:02:00+08:00"
}
```

### 10.3 许可证

| 方法 | 路径 | 用途 |
|---|---|---|
| POST | `/api/v1/appliances/{id}/licenses` | 首次签发或续费。 |
| GET | `/api/v1/appliances/{id}/licenses` | 许可历史。 |
| GET | `/api/v1/licenses/{licenseId}` | 许可和交付详情。 |
| POST | `/api/v1/licenses/{licenseId}/revoke` | 撤销许可。 |
| GET | `/api/v1/licenses/{licenseId}/package` | 下载离线许可包。 |

签发/续费请求：

```json
{
  "notBefore": "2026-08-01T00:00:00+08:00",
  "expiresAt": "2029-07-31T23:59:59+08:00",
  "edition": "enterprise",
  "capabilities": ["*"],
  "limits": {},
  "deliveryMode": "online"
}
```

续费生成更高 `revision` 的新许可，不修改旧许可的签名载荷。

## 11. 中心 Connector 接收 API

| 方法 | 路径 | 用途 |
|---|---|---|
| POST | `/connector/v1/enroll` | 首次注册。 |
| POST | `/connector/v1/appliances/{id}/activate` | 确认激活。 |
| PUT | `/connector/v1/appliances/{id}/heartbeat` | 上报心跳。 |
| PUT | `/connector/v1/appliances/{id}/summary` | 上报摘要。 |
| GET | `/connector/v1/appliances/{id}/desired-config` | 拉取连接配置。 |
| GET | `/connector/v1/appliances/{id}/license` | 拉取新许可。 |
| POST | `/connector/v1/appliances/{id}/license/ack` | 许可安装回执。 |
| PUT | `/connector/v1/appliances/{id}/license/status` | 上报当前许可状态。 |
| POST | `/connector/v1/appliances/{id}/credential-rotation/confirm` | 凭证轮换确认。 |

### 11.1 注册

```json
{
  "enrollmentToken": "enr_xxx",
  "instanceFingerprint": "sha256:...",
  "instanceName": "ScopeSentry",
  "softwareVersion": "2.1.0",
  "contractVersions": ["1.0"],
  "capabilities": [
    "heartbeat.v1",
    "summary.v1",
    "federation.metrics.v1",
    "sso.ticket.v1",
    "license.v1"
  ],
  "accessMode": "public_direct",
  "publicEndpoint": "https://security.customer.example"
}
```

成功响应包含 `customerId`、`applianceId`、心跳/摘要周期、中心时间、凭证明文一次性响应、中心许可证验签公钥及初始许可。凭证保存成功后，一体机必须调用 `activate`；激活码在激活事务中消费。

### 11.2 心跳

```json
{
  "sequence": 1024,
  "observedAt": "2026-07-18T10:00:00+08:00",
  "softwareVersion": "2.1.0",
  "contractVersion": "1.0",
  "lifecycleStatus": "active",
  "connectionStatus": "online",
  "licenseStatus": "active",
  "endpoint": {
    "accessMode": "public_direct",
    "baseUrl": "https://security.customer.example"
  },
  "resources": {},
  "services": []
}
```

### 11.3 摘要

```json
{
  "snapshotId": "snap_01J...",
  "sequence": 48,
  "contractVersion": "1.0",
  "observedAt": "2026-07-18T10:00:00+08:00",
  "metrics": [
    {
      "metricCode": "asm.asset.total",
      "definitionVersion": "v1",
      "value": 100,
      "unit": "count",
      "dataAsOf": "2026-07-18T09:59:55+08:00",
      "qualityStatus": "ok"
    }
  ],
  "extensions": {}
}
```

## 12. 一体机 Federation 与 SSO API

### 12.1 Federation

| 方法 | 路径 | 鉴权 | 用途 |
|---|---|---|---|
| GET | `/federation/v1/health` | 无或轻量 | 基础存活。 |
| GET | `/federation/v1/manifest` | HMAC | 版本、能力、实例时间。 |
| GET | `/federation/v1/overview` | HMAC | 最新聚合概览。 |
| GET | `/federation/v1/widgets/{metricCode}` | HMAC | 单指标。 |
| GET | `/federation/v1/metrics/metadata` | HMAC | 指标定义。 |
| GET | `/federation/v1/snapshots/{snapshotId}` | HMAC | 校验指定快照。 |

中心首页不调用这些接口。它们只用于连接测试、实例详情刷新、推送校验和下钻前检查。

### 12.2 Ticket 格式

```json
{
  "iss": "operation-center",
  "aud": "app_01J...",
  "sub": "center-user-id",
  "user": {
    "displayName": "operator",
    "roles": ["security_operator"]
  },
  "target": "/asset-information",
  "context": {
    "metricCode": "asm.asset.total",
    "filters": {}
  },
  "launchId": "dl_01J...",
  "keyId": "extk_xxx",
  "nonce": "random",
  "iat": 1784340000,
  "nbf": 1784340000,
  "exp": 1784340120
}
```

### 12.3 Ticket 消费

```http
POST /external/sso/consume
Content-Type: application/x-www-form-urlencoded

ticket=...
```

处理顺序：

1. 解码 `keyId`。
2. 解析该一体机对应的 `ticket_sign` 凭证。
3. 校验签名、`iss`、`aud`、`nbf`、`iat`、`exp`。
4. 原子消费 nonce。
5. 校验 `target` 为已登记的本地路由。
6. 按中心用户或角色映射本地身份。
7. 创建五分钟 `ExternalSession`。
8. 写入 `HttpOnly + Secure + SameSite=Lax` Cookie。
9. 返回 `303` 跳转到本地目标。

当前 JSON `sessionToken` 响应仅作为迁移兼容模式，目标模式不得将会话 Token 暴露给页面 JavaScript。

## 13. 中心端数据模型

中心端使用关系数据库。所有跨系统标识使用 ULID/UUID，内部可使用数据库主键但不得进入协议。

### 13.1 `customer`

| 字段 | 类型/约束 |
|---|---|
| id | varchar(32), PK |
| code | varchar(64), UNIQUE |
| name | varchar(128), NOT NULL |
| status | active / disabled |
| tags_json | JSON |
| contact_json | JSON |
| created_at | timestamp |
| updated_at | timestamp |

### 13.2 `appliance`

| 字段 | 类型/约束 |
|---|---|
| id | varchar(32), PK |
| customer_id | FK customer.id |
| name | varchar(128) |
| instance_fingerprint_hash | varchar(128), UNIQUE |
| lifecycle_status | pending_enrollment / activating / active / disabled |
| connection_status | unknown / online / degraded / offline |
| license_status | pending / active / expiring / expired / suspended / revoked / clock_invalid |
| access_mode | public_direct / outbound_only / offline |
| software_version | varchar(64) |
| contract_version | varchar(32) |
| capabilities_json | JSON |
| current_license_id | nullable FK |
| last_heartbeat_at | timestamp nullable |
| last_summary_at | timestamp nullable |
| activated_at | timestamp nullable |
| disabled_at | timestamp nullable |
| created_at / updated_at | timestamp |

索引：

- `UNIQUE(instance_fingerprint_hash)`。
- `INDEX(customer_id, lifecycle_status)`。
- `INDEX(connection_status, last_heartbeat_at)`。
- `INDEX(license_status, current_license_id)`。

### 13.3 `appliance_endpoint`

字段：`id`、`appliance_id`、`endpoint_type`、`base_url`、`priority`、`tls_fingerprint`、`status`、`last_checked_at`、`last_error_code`。一台设备可有公网、私网或未来反向连接端点。

### 13.4 `appliance_enrollment_token`

字段：`id`、`appliance_id`、`token_hash`、`expires_at`、`consumed_at`、`created_by`、`created_at`。只保存 SHA-256 摘要；默认 24 小时有效且只能消费一次。

### 13.5 `appliance_credential`

字段：`id`、`appliance_id`、`purpose`、`key_id`、`secret_ref`、`scopes_json`、`status`、`valid_from`、`valid_until`、`rotated_at`、`last_used_at`、`created_at`。

约束：

- `purpose` 为 `connector_push`、`federation_read` 或 `ticket_sign`。
- `UNIQUE(key_id)`。
- 同一设备同一 purpose 最多一个 `active`，轮换期允许一个 `rotating`。

### 13.6 `appliance_heartbeat_current`

字段：`appliance_id` PK、`sequence`、`observed_at`、`received_at`、`health_status`、`software_version`、`license_status`、`resource_json`、`services_json`、`endpoint_json`、`payload_hash`。只保存当前状态，历史变化进入事件表。

### 13.7 `appliance_summary_snapshot`

字段：`id`、`snapshot_id`、`appliance_id`、`sequence`、`contract_version`、`observed_at`、`received_at`、`payload_hash`、`source_status`、`raw_extension_json`。

约束：

- `UNIQUE(appliance_id, snapshot_id)`。
- `UNIQUE(appliance_id, sequence)`。
- `INDEX(appliance_id, observed_at)`。

### 13.8 `appliance_summary_metric`

字段：`snapshot_id`、`metric_code`、`definition_version`、`value_json`、`unit`、`data_as_of`、`quality_status`、`extension_json`。

- `PRIMARY KEY(snapshot_id, metric_code)`。
- `INDEX(metric_code, data_as_of)`。

### 13.9 `metric_definition`

字段：`appliance_id`、`metric_code`、`definition_version`、`display_name`、`subject_type`、`unit`、`aggregation`、`description`、`schema_json`、`first_seen_at`、`last_seen_at`。

### 13.10 `license_entitlement`

字段：`id`、`license_id`、`customer_id`、`appliance_id`、`product_code`、`edition`、`revision`、`not_before`、`expires_at`、`capabilities_json`、`limits_json`、`signing_key_id`、`signature_alg`、`signed_payload`、`signature`、`payload_hash`、`administrative_status`、`issued_by`、`issued_at`、`revoked_at`、`replaced_by_license_id`。

约束：

- `UNIQUE(license_id)`。
- `UNIQUE(appliance_id, revision)`。
- `INDEX(appliance_id, expires_at)`。
- `INDEX(customer_id, expires_at)`。

`active`、`expiring` 和 `expired` 由时间计算；`suspended`、`revoked` 和 `superseded` 属于管理状态。

### 13.11 `license_delivery`

字段：`id`、`license_id`、`appliance_id`、`delivery_mode`、`delivery_status`、`request_id`、`delivered_at`、`acknowledged_at`、`error_code`、`error_message`。

### 13.12 `license_reminder`

字段：`id`、`license_id`、`threshold_days`、`reminder_type`、`channel`、`recipient`、`status`、`triggered_at`、`sent_at`。

唯一键：`license_id + threshold_days + reminder_type + channel + recipient`。

### 13.13 `drilldown_launch`

字段：`id`、`customer_id`、`appliance_id`、`center_user_id`、`target`、`context_json`、`reason`、`status`、`ticket_key_id`、`issued_at`、`expires_at`、`consumed_at`、`failure_code`、`request_id`。

状态：`issued`、`launching`、`consumed`、`rejected`、`expired`、`failed`。

### 13.14 `appliance_event`

字段：`id`、`customer_id`、`appliance_id`、`event_type`、`severity`、`source`、`request_id`、`payload_json`、`occurred_at`、`received_at`。

事件包括注册、激活、上线、降级、离线、恢复、临期、到期、续费、凭证轮换和下钻。

## 14. 一体机数据模型与存储落位

### 14.1 存储原则

- 存量扫描任务、资产和结果继续写 MongoDB。
- Redis 继续承载 `NodeTask:*`、`TaskInfo:*` 和短时外部会话。
- 现有 OceanBase `secret_ref`、`external_system`、`external_credential`、`ops_ticket_nonce` 继续承载中心信任和凭证。
- 许可证元数据写 MongoDB，并原子缓存签名包到本地 `current.lic`；许可证判断不能只依赖 OceanBase。

### 14.2 `ApplianceIdentity` Mongo 集合

单例文档，字段：`customerId`、`applianceId`、`instanceFingerprint`、`centerBaseUrl`、`accessMode`、`publicEndpoint`、`contractVersion`、`capabilities`、`state`、`enrolledAt`、`activatedAt`。

### 14.3 `ConnectorOutbox` Mongo 集合

字段：`eventId`、`eventType`、`aggregateId`、`sequence`、`payload`、`payloadHash`、`idempotencyKey`、`status`、`attempts`、`nextRetryAt`、`lastErrorCode`、`createdAt`、`sentAt`。

约束：

- `UNIQUE(eventId)`。
- `UNIQUE(eventType, idempotencyKey)`。
- `INDEX(status, nextRetryAt)`。
- 心跳只保留最新待发送项；摘要和许可回执不可被后续心跳覆盖。

### 14.4 `LocalSummarySnapshot` Mongo 集合

字段：`snapshotId`、`sequence`、`contractVersion`、`metrics`、`observedAt`、`payloadHash`、`pushStatus`、`createdAt`。Connector 推送和 Federation 查询必须读取同一份快照。

### 14.5 `ApplianceLicense` Mongo 集合

保存：`licenseId`、`revision`、`signedPayload`、`signature`、`source`、`installedAt`、`verifiedAt`、`active`。所有历史许可保留。

### 14.6 `LicenseRuntimeState`

单例状态：`currentLicenseId`、`revision`、`evaluatedStatus`、`executionAllowed`、`reason`、`maxTrustedTime`、`evaluatedAt`、`expiresAt`、`nextReminderAt`。

### 14.7 外部身份映射

`external_principal_mapping` 字段：`issuer`、`external_subject`、`external_role`、`local_user_id`、`local_role`、`status`、`valid_until`、`created_at`、`updated_at`。

匹配顺序：

1. `issuer + external_subject` 精确映射。
2. `issuer + external_role` 角色映射。
3. 无映射时拒绝，不自动创建本地管理员。

### 14.8 外部短时会话

Redis Key `ExternalSession:{sessionId}`，值包含 `launchId`、`externalSubject`、`localUserId`、`localRole`、`target`、`context`、`issuedAt`、`expiresAt`。TTL 默认五分钟，Cookie 只保存随机 Session ID。

## 15. 许可证设计

### 15.1 签名包

许可证使用 Ed25519，中心持有私钥，一体机只持有公钥。

```json
{
  "licenseId": "lic_01J...",
  "customerId": "cus_01J...",
  "applianceId": "app_01J...",
  "productCode": "scopesentry-appliance",
  "edition": "enterprise",
  "revision": 2,
  "notBefore": "2026-08-01T00:00:00+08:00",
  "expiresAt": "2029-07-31T23:59:59+08:00",
  "capabilities": ["*"],
  "limits": {},
  "issuedAt": "2026-07-18T10:00:00+08:00",
  "issuer": "operation-center",
  "keyId": "license-signing-key-2026"
}
```

离线包结构：

```json
{
  "alg": "EdDSA",
  "kid": "license-signing-key-2026",
  "payload": "base64url-json",
  "signature": "base64url-signature"
}
```

所有签名时间在协议和数据库中保存为 UTC 时间点，接口使用 RFC 3339；前端按用户时区显示。许可证判断比较绝对时间点，不按浏览器时区或日期字符串计算。

### 15.2 状态

```mermaid
stateDiagram-v2
  [*] --> Pending
  Pending --> Active: 安装有效许可
  Active --> Expiring: 进入提醒阈值
  Expiring --> Expired: 到达 expiresAt
  Active --> Expired: 未配置更早提醒阈值
  Active --> Suspended: 中心暂停
  Expiring --> Suspended: 中心暂停
  Active --> Revoked: 中心撤销
  Expiring --> Revoked: 中心撤销
  Active --> ClockInvalid: 时间回拨
  Expiring --> ClockInvalid: 时间回拨
  Expired --> Active: 安装续费许可
  Suspended --> Active: 安装或恢复有效许可
  ClockInvalid --> Active: 时间恢复且许可有效
```

### 15.3 临期和到期提醒

- 默认提前 90、30、7、1 天提醒。
- 一体机全局横幅、登录提示、授权页和系统通知显示提醒。
- 中心客户/实例列表和通知渠道同步提醒。
- 到期后每次管理员登录都提示续费。
- 提醒事件按许可证、阈值、类型、渠道和接收人幂等生成。

### 15.4 到期执行闸门

`LicenseGuard` 必须接入：

- 扫描任务创建、启动和重测。
- 周期任务和页面监测调度。
- Redis `NodeTask` 下发。
- 服务端插件执行。
- MCP 写工具。
- 后续 Agent、蜜罐、流量和响应动作。

到期处理：

1. 原子设置 `executionAllowed=false`。
2. 停止产生新运行。
3. 移除未开始队列项。
4. 使用现有 `stop_task` 消息停止运行任务。
5. 运行任务标记为 `stopped_by_license`。
6. 普通业务 API 返回 `LICENSE_EXPIRED`。
7. 保留登录、许可证状态、在线同步、离线导入和基础网络/时间/中心连接配置。
8. 不删除任何历史业务数据。

续费安装成功后立即恢复执行能力；被停止的历史任务不自动重跑，周期任务从下一个合法调度点继续。

### 15.5 可信时间

- 保存中心心跳提供的可信时间上限。
- 本地时间低于 `maxTrustedTime` 超过五分钟时进入 `clock_invalid`。
- `clock_invalid` 关闭业务执行但保留时间配置和续费。
- 离线许可的 `issuedAt` 可推进可信时间，不得倒退。

### 15.6 暂停与撤销的离线边界

中心的暂停或撤销操作通过签名控制指令随 Connector 在线同步，一体机验签后进入 `suspended` 或 `revoked`。完全离线的一体机在重新联网或导入签名控制包之前无法获知中心的新撤销决定，因此离线场景可保证的最迟关闭时间是当前许可证的 `expiresAt`。本设计不把“中心可实时关闭完全离线的一体机”作为能力承诺。

## 16. 状态计算

一体机使用三个正交状态：

```text
lifecycleStatus: pending_enrollment / activating / active / disabled
connectionStatus: unknown / online / degraded / offline
licenseStatus: pending / active / expiring / expired / suspended / revoked / clock_invalid
```

默认心跳间隔 60 秒，连续两次异常为 `degraded`，连续三次未收到合法心跳为 `offline`，恢复后立即回到 `online`。阈值由中心配置并由 Connector 拉取。

## 17. 重试、异常与降级

| 场景 | 处理 |
|---|---|
| 激活码无效/过期/已消费 | 不无限重试，重新签发。 |
| 注册网络错误或 5xx | 5s、30s、2m、10m 指数退避。 |
| 心跳失败 | 合并为最新心跳，不积压历史。 |
| 摘要失败 | Outbox 按 snapshotId 幂等重试。 |
| Outbox 达最大重试 | 当前项进入 dead，后续新事件继续。 |
| 中心不可用 | 本地业务继续，前提是许可证有效。 |
| Federation 失败 | 中心保留旧快照并显示失败原因。 |
| Ticket 失败 | 不自动重试，不创建会话。 |
| 许可同步失败 | 继续使用本地已安装且未过期许可。 |
| 许可安装崩溃 | 原子文件替换，重启后保持完整旧许可或完整新许可。 |

## 18. 安全设计

### 18.1 传输和机器鉴权

- 公网生产接口强制 HTTPS。
- HMAC 校验方法、路径、查询、时间、nonce 和 body hash。
- nonce 使用 Redis 或 OceanBase TTL 存储，进程重启不丢失五分钟防重放窗口。
- 凭证按 `connector_push`、`federation_read` 和 `ticket_sign` 分离。
- 凭证轮换默认保留 24 小时双 Key 窗口，确认新 Key 后撤销旧 Key。
- 激活码、Ticket、凭证明文和许可证私钥不得进入日志。

### 18.2 端点验证

- `publicEndpoint` 必须使用 HTTPS。
- 中心连接测试必须防 SSRF：重新解析 DNS，校验目标地址和端口。
- 回环、链路本地、组播和云元数据地址不能作为公网端点。
- 重定向后的地址重新执行相同校验。

### 18.3 SSO

- Ticket 默认两分钟有效，只能消费一次。
- `aud` 必须等于当前一体机 ID。
- `target` 只能来自登记的本地路由，禁止外部 URL 和路径穿越。
- Cookie 使用 `HttpOnly`、`Secure`、`SameSite=Lax`。
- 写请求继续执行一体机本地权限和 CSRF 校验。
- 中心和一体机用同一 `launchId` 关联审计。

### 18.4 许可证

- 私钥只存在中心签名服务。
- 一体机验证签名、客户、设备、产品、revision 和时间范围。
- 旧 revision 不得覆盖新 revision。
- 安装使用临时文件、fsync、验签和原子 rename。

## 19. 一体机代码模块设计

新增模块：

```text
internal/platform/connector/
  client.go
  enrollment.go
  heartbeat.go
  summary.go
  license_sync.go
  outbox.go
  repository.go

internal/platform/licensing/
  model.go
  verifier.go
  evaluator.go
  guard.go
  installer.go
  reminder.go
  repository.go

internal/platform/federation/
  manifest.go
  overview.go
  snapshot.go

internal/api/routes/license/
internal/api/handlers/license/

frontend/src/views/Configuration/License.vue
frontend/src/views/LicenseExpired/
```

现有 `internal/platform/external` 继续承载中心信任、凭证和 Ticket 契约。`internal/ops/overview` 演进为可生成不可变本地快照的投影服务。

`LicenseGuard` 通过接口注入任务服务、调度器、插件服务、MCP 写工具和节点下发服务，不在每个 Handler 复制授权判断。

## 20. 中心端建议模块

中心是独立项目，建议领域模块：

```text
customer
appliance
connector-ingress
credential
license
metrics
drilldown
audit
notification
```

这些模块共享中心关系数据库但各自拥有 Repository 和服务边界。Connector Ingress 不直接写 UI 查询表以外的业务域对象，所有状态变化通过应用服务处理。

## 21. 兼容与迁移

### 21.1 现有一体机升级

- 第一迁移版本增加 `license.enforcement` 特性开关，默认关闭，避免存量客户升级即停机。
- 中心为存量一体机建立实例并签发迁移许可证。
- 一体机成功安装并 ACK 后，才允许将该实例的 enforcement 切为开启。
- 新安装的一体机默认必须激活并安装许可证后才能执行业务。
- enforcement 开启后不得由普通本地用户关闭。

### 21.2 Federation 兼容

- 保留现有路径。
- 增加 `manifest` 和 `snapshots/{id}`。
- 请求签名升级为覆盖查询参数；由于中心尚未正式部署，双方直接按本设计统一实现。
- 旧五行签名仅作为显式兼容模式，默认关闭并记录告警。

### 21.3 SSO 兼容

- 保留现有 Ticket HMAC 纯函数。
- Claims 增加 `iss`、`aud`、`launchId`、`nbf` 和用户角色。
- 目标模式使用 POST + Cookie + 303。
- JSON `sessionToken` 模式只在迁移期开启。

## 22. 测试设计

### 22.1 单元测试

- HMAC 规范化、查询排序、篡改和重放。
- 激活码一次性消费和过期。
- 心跳状态计算和乱序拒绝。
- Outbox 幂等、退避、合并和死信。
- Ed25519 签名、绑定字段、revision 和时间校验。
- 许可证临期、到期、续费、撤销和时间回拨。
- Ticket 的签名、aud、nonce、时间和路由校验。
- 外部身份映射和本地授权。

### 22.2 集成测试

- 创建客户、一体机和激活码。
- 一体机注册、保存凭证和激活。
- 心跳和摘要进入中心读模型。
- 重复 snapshotId 不产生重复指标。
- 中心按需调用 Federation。
- 浏览器 Ticket 下钻并获得本地 Cookie 会话。
- 许可证在线同步和离线导入。
- 到期后所有业务执行入口返回 `LICENSE_EXPIRED`。

### 22.3 故障与安全测试

- 中心停机、DNS、TLS 和超时。
- MongoDB、Redis、OceanBase 分别不可用。
- 一体机重启后恢复 Outbox。
- 心跳乱序、重复和时间偏移。
- 凭证轮换双方短暂版本不一致。
- Ticket 重放和跨一体机 Ticket。
- 公网端点 SSRF、DNS rebinding 和重定向。
- 系统时间前拨、回拨和时区变化。
- 许可证安装中断和原子恢复。

## 23. 验收标准

1. 中心准确展示客户总数、正在使用客户数、一体机总数、在线数、版本和许可证状态。
2. 中心列表只读中心快照，不对全部一体机实时扇出。
3. 一体机中心连接中断时，未到期的本地业务继续运行。
4. 连续三次心跳缺失后中心标记离线，恢复心跳后自动上线。
5. 相同 snapshotId 重试不产生重复数据。
6. Federation 查询和 Connector 写入均拒绝签名篡改、过期请求和 nonce 重放。
7. Ticket 只能用于指定一体机、指定本地路由且只能消费一次。
8. 许可证到期前 90、30、7、1 天及到期后均产生续费提醒。
9. 到达 expiresAt 后，任务、调度、节点下发、插件和 MCP 写工具全部关闭。
10. 续费许可在线同步或离线导入后无需重装即可恢复执行。
11. 中心、一体机和浏览器日志不出现激活码、凭证明文、Ticket 或许可证私钥。
12. 新增联邦和许可组件失败不改变现有 Mongo/Redis 扫描数据结构和 `NodeTask` ABI。

## 24. 实施切片建议

本设计应拆成以下实施计划切片，逐个设计迁移与测试：

1. 契约公共类型、HMAC 规范化和错误码。
2. 一体机身份、Connector Outbox 和中心 Mock。
3. 中心客户/实例/注册激活服务。
4. 心跳、摘要快照和中心读模型。
5. License Service、Ed25519 许可和本地 LicenseGuard。
6. 临期/到期提醒和全部执行入口接线。
7. Federation manifest/snapshot 与持久化 nonce。
8. SSO Ticket v2、身份映射、Cookie 会话和下钻审计。
9. 前端中心客户/实例页及一体机许可证页。
10. 公网 E2E、离线许可和故障演练。

每个切片必须能够独立回滚；Connector 和中心对接失败不阻塞许可证仍有效时的一体机本地扫描主路径。
