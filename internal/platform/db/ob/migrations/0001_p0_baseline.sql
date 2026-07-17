-- P0 底座基线建表(仅保留当前代码实际使用的表)。
-- OceanBase MySQL 模式。
-- 存量扫描业务仍在 Mongo;本脚本只服务已落地的新能力(机密/外部对接)。

-- ============ 机密引用:只写不回显 ============
CREATE TABLE IF NOT EXISTS secret_ref (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  purpose VARCHAR(32) NOT NULL,
  alias VARCHAR(128) NOT NULL,
  cipher TEXT NULL,
  kms_ref VARCHAR(256) NULL,
  rotated_at TIMESTAMP NULL,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY uk_secret_purpose_alias (purpose, alias)
);

-- ============ 外部运维平台对接 ============
CREATE TABLE IF NOT EXISTS external_system (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  name VARCHAR(128) NOT NULL,
  kind VARCHAR(32) NOT NULL,
  status TINYINT NOT NULL DEFAULT 1,
  allowed_scope_json JSON NULL,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY uk_external_system_name (name)
);

-- Connector 凭证:purpose 分离(federation 只读 / ticket_sign 跳转签名)
CREATE TABLE IF NOT EXISTS external_credential (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  external_system_id BIGINT NOT NULL,
  key_id VARCHAR(128) NOT NULL,
  secret_ref VARCHAR(128) NOT NULL,
  purpose VARCHAR(32) NOT NULL,
  scope_json JSON NULL,
  rotated_at TIMESTAMP NULL,
  last_used_at TIMESTAMP NULL,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY uk_external_credential_key (key_id),
  KEY idx_external_credential_sys (external_system_id)
);

-- 入站跳转 Ticket nonce 防重放
CREATE TABLE IF NOT EXISTS ops_ticket_nonce (
  nonce VARCHAR(128) PRIMARY KEY,
  exp TIMESTAMP NOT NULL,
  consumed_at TIMESTAMP NULL
);
