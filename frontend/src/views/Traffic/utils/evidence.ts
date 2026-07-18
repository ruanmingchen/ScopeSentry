import type { TrafficEvidenceStatus } from '@/api/traffic/types/alerts'

const evidenceStatusText: Record<TrafficEvidenceStatus, string> = {
  FOUND: '已关联应用层证据',
  FOUND_AND_MERGED: '已关联并合并 DNS 证据',
  NO_TX_ID: '告警未提供事务编号',
  NO_L7_TRANSACTION: '未发现可关联的应用层事务',
  TX_NOT_FOUND: '未找到对应事务记录'
}

export const formatEvidenceStatus = (status: TrafficEvidenceStatus): string =>
  evidenceStatusText[status]

export const formatEvidenceValue = (value: string | number | null | undefined): string =>
  value === undefined || value === null || value === '' ? '-' : String(value)

export const formatEndpoint = (ip?: string, port?: number): string => {
  if (!ip && port === undefined) return '-'
  const normalizedIp = ip?.includes(':') ? `[${ip}]` : formatEvidenceValue(ip)
  return port === undefined ? normalizedIp : `${normalizedIp}:${port}`
}
