import { beforeEach, describe, expect, it, vi } from 'vitest'

const mocks = vi.hoisted(() => ({
  get: vi.fn(),
  post: vi.fn()
}))

vi.mock('@/axios', () => ({
  default: {
    get: mocks.get,
    post: mocks.post
  }
}))

import { getTrafficAlertDetail, getTrafficSourceStatus, searchTrafficAlerts } from './alerts'
import type { TrafficAlertSearchRequest } from './types/alerts'

const search: TrafficAlertSearchRequest = {
  page: 1,
  pageSize: 20,
  beginTime: '2026-07-11 19:00:00',
  endTime: '2026-07-18 19:00:00',
  sourceIp: '192.0.2.10',
  destinationIp: '198.51.100.20',
  severity: 'high',
  sid: 2100498,
  keyword: 'example.test'
}

describe('traffic alert api', () => {
  beforeEach(() => {
    mocks.get.mockReset()
    mocks.post.mockReset()
  })

  it('searches the stable alert page without reshaping the response', async () => {
    const response = {
      code: 200,
      data: { total: 0, list: [], page: 1, pageSize: 20 },
      message: ''
    }
    mocks.post.mockResolvedValue(response)

    await expect(searchTrafficAlerts(search, 'silent')).resolves.toBe(response)
    expect(mocks.post).toHaveBeenCalledWith({
      url: '/api/traffic/alerts/search',
      data: search,
      feedback: 'silent'
    })
  })

  it('loads detail with the required occurrence time', async () => {
    const response = { code: 200, data: {}, message: '' }
    mocks.get.mockResolvedValue(response)

    await expect(getTrafficAlertDetail(42, '2026-07-18 18:30:45', 'default')).resolves.toBe(
      response
    )
    expect(mocks.get).toHaveBeenCalledWith({
      url: '/api/traffic/alerts/42',
      params: { occurredAt: '2026-07-18 18:30:45' },
      feedback: 'default'
    })
  })

  it('loads traffic source status and forwards silent feedback', async () => {
    const response = { code: 200, data: { available: true }, message: '' }
    mocks.get.mockResolvedValue(response)

    await expect(getTrafficSourceStatus('silent')).resolves.toBe(response)
    expect(mocks.get).toHaveBeenCalledWith({
      url: '/api/traffic/status',
      feedback: 'silent'
    })
  })
})
