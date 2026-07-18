export type TrafficSeverity = 'critical' | 'high' | 'medium' | 'low'

export type TrafficEvidenceStatus =
  | 'FOUND'
  | 'FOUND_AND_MERGED'
  | 'NO_TX_ID'
  | 'NO_L7_TRANSACTION'
  | 'TX_NOT_FOUND'

export interface TrafficAlertSearchRequest {
  page: number
  pageSize: number
  beginTime: string
  endTime: string
  sourceIp?: string
  destinationIp?: string
  severity?: TrafficSeverity
  sid?: number
  keyword?: string
}

export interface TrafficAlertListItem {
  id: number
  occurredAt: string
  sid: number
  severity: TrafficSeverity
  title: string
  summary: string
  threatType?: string
  sourceIp?: string
  sourcePort?: number
  destinationIp?: string
  destinationPort?: number
  protocol?: number
  application?: string
}

export interface TrafficHTTPEvidence {
  method?: string
  host?: string
  uri?: string
  statusCode?: string
  requestHeaders?: string
  requestBody?: string
  responseHeaders?: string
  responseBody?: string
  username?: string
}

export interface TrafficDNSEvidence {
  queryDomain?: string
  queryType?: string
  responseCode?: string
  answers?: string[]
}

export interface TrafficEvidence {
  status: TrafficEvidenceStatus
  application?: string
  http?: TrafficHTTPEvidence
  dns?: TrafficDNSEvidence
  rawSummary?: string
}

export interface TrafficFlowEvidence {
  flowId: number
  occurredAt: string
  sourceIp?: string
  sourcePort?: number
  destinationIp?: string
  destinationPort?: number
  protocol?: string
  application?: string
  packetCount?: number
  byteCount?: number
  upBytes?: number
  downBytes?: number
  duration?: number
}

export interface TrafficAlertDetail {
  alert: TrafficAlertListItem
  flowId?: number
  transactionId?: number
  ruleContent?: string
  payload?: string
  flow?: TrafficFlowEvidence
  evidence: TrafficEvidence
}

export interface TrafficSourceStatus {
  available: boolean
  reasonCode?: string
  checkedAt: string
}
