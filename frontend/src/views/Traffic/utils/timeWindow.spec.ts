import { describe, expect, it } from 'vitest'

import { normalizeTrafficTimeRange } from './timeWindow'

const now = new Date(2026, 6, 18, 12, 30, 45)

describe('normalizeTrafficTimeRange', () => {
  it('defaults to the latest seven days using the backend local-time format', () => {
    expect(normalizeTrafficTimeRange([], now)).toEqual([
      '2026-07-11 12:30:45',
      '2026-07-18 12:30:45'
    ])
  })

  it('clamps a future end to now', () => {
    expect(normalizeTrafficTimeRange(['2026-07-17 09:00:00', '2026-07-20 09:00:00'], now)).toEqual([
      '2026-07-17 09:00:00',
      '2026-07-18 12:30:45'
    ])
  })

  it('clamps ranges longer than seven days from the effective end', () => {
    expect(normalizeTrafficTimeRange(['2026-06-01 00:00:00', '2026-07-16 08:00:00'], now)).toEqual([
      '2026-07-09 08:00:00',
      '2026-07-16 08:00:00'
    ])
  })

  it.each([
    ['not-a-date', '2026-07-18 12:30:45'],
    ['2026-02-30 00:00:00', '2026-07-18 12:30:45'],
    ['2026-07-18 12:30:45', '2026-07-17 12:30:45']
  ])('falls back for an invalid range %#', (begin, end) => {
    expect(normalizeTrafficTimeRange([begin, end], now)).toEqual([
      '2026-07-11 12:30:45',
      '2026-07-18 12:30:45'
    ])
  })
})
