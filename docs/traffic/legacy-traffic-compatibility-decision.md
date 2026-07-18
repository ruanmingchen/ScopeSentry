# 旧流量告警兼容与 Kafka 去留决策

## 决策

- 旧告警读取：`DO_NOT_MIGRATE`
- Kafka 旁路：`KEEP_DISABLED`

本决策只针对本次流量检测后端迁移。默认告警数据源继续使用
`api_vulnerabilities`，流量日志继续使用已经迁移的
`network_flow/network_flow_tx`。本阶段不增加 `ThreatLog`、`ThreatLogAgg`
读取代码，不增加 Kafka 依赖、消费者或 `traffic_logs` 写入链。

## 只读数据检查

检查时间为 2026-07-18，使用 mysql-gybase 只读连接。未执行写 SQL，未创建或
修改数据库对象，未记录数据库凭据、业务 IP 或原始 payload。

### 固定七天窗口

窗口固定为 `[2026-07-11 10:34:05, 2026-07-18 10:34:05]`。结束时间取
`api_vulnerabilities` 当时的最大 `time`，开始时间向前七天。

| 指标 | 结果 |
|---|---:|
| `api_vulnerabilities` 窗口记录数 | 61,526 |
| `ThreatLog` 窗口记录数 | 0 |
| 按时间（正负 1 秒）、源/目的端点和 SID 可关联的旧记录数 | 0 |
| 只存在于 `ThreatLog` 的记录数 | 0 |
| 旧记录关联率 | 不适用（分母为 0） |

全表交叉检查结果：`api_vulnerabilities` 有 750,648 条，时间范围为
2026-06-23 至 2026-07-18；`ThreatLog` 和 `ThreatLogAgg` 均为 0 条。
因此当前真实库不存在需要通过旧接口补回的独立历史告警或历史聚合。

### 详情表覆盖

| 表 | 记录数 | 预期关联键 | 抽样和空值率 |
|---|---:|---|---|
| `dns_threat_info` | 0 | `ThreatLog.threat_id = id`，并限制 `time` | 无样本，空值率不适用 |
| `http_threat_info` | 0 | `ThreatLog.threat_id = id`，并限制 `time` | 无样本，空值率不适用 |
| `http_proxy_threat_info` | 0 | `ThreatLog.threat_id = id`，并限制 `time` | 无样本，空值率不适用 |
| `http_threat_rule_info` | 0 | `ThreatLog.threat_id = id`，并限制 `time` | 无样本，空值率不适用 |
| `packet_threat_info` | 0 | `ThreatLog.threat_id = id` | 无样本，空值率不适用 |
| `ip_threat_info` | 0 | `ThreatLog.threat_id = id`，并限制 `time` | 无样本，空值率不适用 |

每张详情表均执行了只读 `LIMIT 1` 抽样，但全部返回空结果，因此没有可脱敏
样本，也没有复制任何原始请求体、响应体或检测 payload。

源项目 `ThreatAlertMapper.xml` 与真实表还存在兼容风险：Mapper 对
`packet_threat_info` 使用 `time` 条件，但真实表没有 `time` 列；Mapper 读取的
`http_proxy_threat_info.url_path/host_name/http_req_header/http_req_body` 也不在
真实表结构中。即使未来出现旧数据，也不能直接照搬该 Mapper，必须重新进行
版本化 schema 验证。

## Kafka 现状

源项目代码事实如下：

1. `TrafficConsumer.consume()` 上的 `@KafkaListener` 已被注释，流量 Kafka
   消费者不会由该注解自动启动。
2. 消费异常路径仍会调用 `ack.acknowledge()`，缺少失败重放和 DLQ 保证。
3. `TrafficWriter` 使用容量为 1,000 的内存队列；`offer()` 失败时直接记录
   “Buffer is full, dropping message”，存在明确丢弃语义。
4. 写入目标是 `traffic_logs`，但当前 `/traffic/logs` Service 实际查询
   `network_flow/network_flow_tx`。前端确实调用 `/traffic/logs`，但这不等于
   页面读取 `traffic_logs` 表。
5. 告警页面主链查询 `api_vulnerabilities`；旧 `/traffic/alerts` 才查询
   `ThreatLog`，而真实 `ThreatLog` 当前为空。

因此不能因为 Kafka 配置、实体或旧写入器仍在源代码中就恢复旁路。当前没有
版本化消息契约、消费语义、DLQ、重放、容量、幂等和监控要求，结论固定为
`KEEP_DISABLED`。

## 后续触发条件

本计划按 `DO_NOT_MIGRATE` 在 Task 1 结束，Task 2 至 Task 5 不执行。只有出现
以下新证据时才重新立项：

- 正式确认的客户历史查询需求；
- 非空且具有独立业务价值的 `ThreatLog/ThreatLogAgg` 数据集；
- 与当前真实 schema 对齐的字段和详情关联契约；
- 若需 Kafka，则同时提供版本化消息契约、至少一次或精确一次语义、DLQ、
  重放、容量、幂等和可观测性要求。
