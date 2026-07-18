import type { ApplyStatus, ControlRequestMeta } from './control'

export type WhitelistCategory = 'TARGET_INTELLIGENCE' | 'INTERNAL_ASSET_IP' | 'MONITORED_IP_RANGE'
export type WhitelistDirection = 'SOURCE' | 'DESTINATION' | 'ANY' | 'UNKNOWN'
export type WhitelistTargetType = 'IP' | 'DOMAIN' | 'URL' | 'UNKNOWN'
export type WritableWhitelistDirection = Exclude<WhitelistDirection, 'UNKNOWN'>
export type WritableWhitelistTargetType = Exclude<WhitelistTargetType, 'UNKNOWN'>

export interface TrafficWhitelistRecord {
  id: number
  category: WhitelistCategory | 'UNKNOWN'
  direction: WhitelistDirection
  targetType: WhitelistTargetType
  target: string
  domainWildcard: boolean
  remark?: string
  createdBy?: string
  createdAt: string
  updatedAt: string
  editable: boolean
}

export interface TrafficWhitelistQuery {
  page: number
  pageSize: number
  keyword: string
  category: WhitelistCategory
  targetType: WhitelistTargetType | ''
}

export interface TrafficWhitelistWriteRequest extends ControlRequestMeta {
  category: WhitelistCategory
  direction: WritableWhitelistDirection
  targetType: WritableWhitelistTargetType
  target: string
  domainWildcard: boolean
  remark: string
}

export interface TrafficWhitelistMutationResult {
  record?: TrafficWhitelistRecord
  publishStatus: ApplyStatus
  requestId: string
}

export interface TrafficWhitelistPage {
  rows: TrafficWhitelistRecord[]
  total: number
  page: number
  pageSize: number
}
