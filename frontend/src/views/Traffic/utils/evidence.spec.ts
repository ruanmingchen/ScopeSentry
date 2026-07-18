import { describe, expect, it } from 'vitest'

import { formatEndpoint, formatEvidenceStatus, formatEvidenceValue } from './evidence'
import type { TrafficEvidenceStatus } from '@/api/traffic/types/alerts'

describe('traffic evidence formatting', () => {
  it.each<[TrafficEvidenceStatus, string]>([
    ['FOUND', '已关联应用层证据'],
    ['FOUND_AND_MERGED', '已关联并合并 DNS 证据'],
    ['NO_TX_ID', '告警未提供事务编号'],
    ['NO_L7_TRANSACTION', '未发现可关联的应用层事务'],
    ['TX_NOT_FOUND', '未找到对应事务记录']
  ])('formats %s', (status, expected) => {
    expect(formatEvidenceStatus(status)).toBe(expected)
  })

  it('formats missing values and endpoints without inventing data', () => {
    expect(formatEvidenceValue(undefined)).toBe('-')
    expect(formatEvidenceValue('')).toBe('-')
    expect(formatEvidenceValue(0)).toBe('0')
    expect(formatEndpoint(undefined, undefined)).toBe('-')
    expect(formatEndpoint('192.0.2.10', 8080)).toBe('192.0.2.10:8080')
    expect(formatEndpoint('2001:db8::1', 443)).toBe('[2001:db8::1]:443')
  })
})
