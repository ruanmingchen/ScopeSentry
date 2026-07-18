export type ApplyStatus = 'SUBMITTED' | 'APPLIED' | 'FAILED' | 'UNKNOWN'

export interface ControlRequestMeta {
  requestId: string
  idempotencyKey: string
}

export interface ControlResult {
  requestId: string
  desiredStatus: string
  appliedStatus: string
  applyStatus: ApplyStatus
  message?: string
}

export interface TrafficStatusUpdateRequest extends ControlRequestMeta {
  enabled: boolean
}

export interface TrafficProtocol {
  id: number
  index: number
  name: string
  displayName: string
  layer?: string
  description?: string
  enabled: boolean
}

export interface TrafficEngine {
  id: string
  label: string
  description?: string
  bindingSource: string
  bindingKey: string
  syncInfoType?: string
  enabled: boolean
  writable: boolean
  readOnlyReason?: string
}

export interface TrafficRuleSearchRequest {
  page: number
  pageSize: number
  keyword: string
  category: string
  riskLevel: string
  enabled?: boolean
}

export interface TrafficRule {
  id: number
  sid: number
  gid: number
  source?: string
  detail: string
  name: string
  category?: string
  riskLevel?: string
  enabled: boolean
  hitCount: number
}

export interface TrafficRulePage {
  rows: TrafficRule[]
  total: number
  page: number
  pageSize: number
}

export interface TrafficRuleImportRequest extends ControlRequestMeta {
  relativePath: string
  sha256: string
}

export interface TrafficKnowledgePackage {
  id: number
  filename: string
  type: number
  typeLabel: string
  enabled: boolean
  ruleCount: number
  status: string
  updatedAt: string
  userName?: string
  description?: string
  writable: boolean
  relativePath?: string
}

export interface TrafficKnowledgeUploadRequest extends ControlRequestMeta {
  type: number
  description: string
}

export interface TrafficKnowledgeImportResult extends ControlResult {
  filename?: string
  sha256?: string
  size?: number
  importedRows?: number
}

export interface TrafficTempRule {
  id: number
  createdAt: string
  updatedAt: string
  enabled: boolean
  deleted: boolean
  info: string
  protocol: string
  port?: string
  remark?: string
  showType?: string
}

export interface TrafficTempRuleCreateRequest extends ControlRequestMeta {
  info: string
  protocol: string
  port: string
  remark: string
}
