import { describe, expect, it } from 'vitest'

import { applyStatusView, createControlMeta } from './control'

describe('traffic control view helpers', () => {
  it('creates unique UUID request and idempotency keys', () => {
    const first = createControlMeta()
    const second = createControlMeta()
    const uuid = /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i

    expect(first.requestId).toMatch(uuid)
    expect(first.idempotencyKey).toMatch(uuid)
    expect(first.requestId).not.toBe(first.idempotencyKey)
    expect(second.requestId).not.toBe(first.requestId)
    expect(second.idempotencyKey).not.toBe(first.idempotencyKey)
  })

  it.each([
    ['SUBMITTED', '已提交，等待应用', 'warning'],
    ['APPLIED', '已应用', 'success'],
    ['FAILED', '应用失败', 'danger'],
    ['UNKNOWN', '结果未知，需对账', 'info']
  ] as const)('maps %s without claiming premature success', (status, label, type) => {
    expect(applyStatusView(status)).toEqual({ label, type })
  })

  it('rejects an unknown apply status', () => {
    expect(() => applyStatusView('PENDING' as never)).toThrow('Unknown traffic apply status')
  })
})
