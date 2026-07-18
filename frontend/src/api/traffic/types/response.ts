import type { ControlRequestMeta } from './control'

export type ResponseAction = 'BLOCK_IP' | 'UNBLOCK_IP'
export type ResponseStatus = 'REQUESTED' | 'EXECUTING' | 'APPLIED' | 'FAILED' | 'UNKNOWN'

export interface TrafficBlockSearchRequest {
  page: number
  pageSize: number
  ip?: string
  active?: boolean
}

export interface TrafficBlockRequest extends ControlRequestMeta {
  ip: string
  reason: string
  alertId?: number
  occurredAt?: string
}

export interface TrafficUnblockRequest extends ControlRequestMeta {
  reason: string
}

export interface TrafficBlockRecord {
  id: number
  sid: number
  ip: string
  sourcePort: number
  sourceLocation?: string
  destinationRange: string
  hostIpBlockType: string
  destinationPort: string
  policyName: string
  scheduleId: string
  reason?: string
  operator?: string
  active: boolean
  executionState: ResponseStatus
  startedAt: string
  endedAt?: string
  alertId?: number
  occurredAt?: string
}

export interface TrafficExecutionReceipt {
  requestId: string
  action: ResponseAction
  status: ResponseStatus
  engineCode?: number
  message?: string
  receiptId?: string
  appliedAt?: string
}

export interface TrafficResponseResult {
  record?: TrafficBlockRecord
  receipt: TrafficExecutionReceipt
}

export interface TrafficBlockPage {
  rows: TrafficBlockRecord[]
  total: number
  page: number
  pageSize: number
}
