import { describe, expect, it } from 'vitest'

import { mergeTransactionPages } from './transactions'
import type { TrafficTransactionItem, TrafficTransactionPage } from '@/api/traffic/types/flows'

const transaction = (id: number): TrafficTransactionItem => ({
  id,
  transactionId: id * 10,
  occurredAt: `2026-07-18T12:00:0${id}+08:00`,
  application: 'HTTP',
  trafficLogType: 8,
  evidence: { status: 'FOUND', application: 'HTTP' }
})

const page = (
  txPage: number,
  transactions: TrafficTransactionItem[],
  overrides: Partial<TrafficTransactionPage> = {}
): TrafficTransactionPage => ({
  txTotal: 4,
  txPage,
  txPageSize: 2,
  txHasMore: txPage < 2,
  transactions,
  ...overrides
})

describe('mergeTransactionPages', () => {
  it('uses the first database page unchanged when current is empty', () => {
    const current = page(0, [], { txTotal: 0, txPageSize: 100, txHasMore: false })
    const first = page(1, [transaction(1), transaction(2)])

    expect(mergeTransactionPages(current, first)).toEqual(first)
  })

  it('appends a second page in stable order and removes duplicate ids', () => {
    const current = page(1, [transaction(1), transaction(2)])
    const next = page(2, [transaction(2), transaction(3)], {
      txTotal: 3,
      txPageSize: 200,
      txHasMore: false
    })

    expect(mergeTransactionPages(current, next)).toEqual({
      txTotal: 3,
      txPage: 2,
      txPageSize: 200,
      txHasMore: false,
      transactions: [transaction(1), transaction(2), transaction(3)]
    })
  })

  it('keeps transactions while adopting metadata from an empty next page', () => {
    const current = page(1, [transaction(1), transaction(2)])
    const next = page(2, [], { txTotal: 2, txHasMore: false })

    expect(mergeTransactionPages(current, next)).toEqual({
      ...next,
      transactions: current.transactions
    })
  })
})
