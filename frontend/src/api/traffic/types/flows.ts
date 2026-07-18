import type { TrafficEvidence } from './alerts'

export type TrafficTransportProtocol = 'TCP' | 'UDP' | 'ICMP'
export type TrafficApplicationProtocol = 'DNS' | 'HTTP' | 'TLS' | 'SMTP' | 'FTP' | 'STUN' | 'SSH'

export interface TrafficFlowSearchRequest {
  page: number
  pageSize: number
  beginTime: string
  endTime: string
  flowId?: string
  sourceIp?: string
  destinationIp?: string
  transportProtocol?: TrafficTransportProtocol
  applicationProtocol?: TrafficApplicationProtocol
}

export interface TrafficFlowListItem {
  id: number
  flowId: number
  occurredAt: string
  sourceIp?: string
  sourcePort?: number
  destinationIp?: string
  destinationPort?: number
  transportProtocol?: string
  applicationProtocol?: string
  packetCount?: number
  byteCount?: number
  upBytes?: number
  downBytes?: number
  duration?: number
}

export interface TrafficTransactionItem {
  id: number
  transactionId: number
  occurredAt: string
  application?: string
  trafficLogType: number
  evidence: TrafficEvidence
}

export interface TrafficTransactionPage {
  txTotal: number
  txPage: number
  txPageSize: number
  txHasMore: boolean
  transactions: TrafficTransactionItem[]
}

export interface TrafficFlowDetail {
  flow: TrafficFlowListItem
  transactionPage: TrafficTransactionPage
}
