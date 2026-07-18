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

import { getTrafficFlowDetail, searchTrafficFlows } from './flows'
import type { TrafficFlowSearchRequest } from './types/flows'

const search: TrafficFlowSearchRequest = {
  page: 2,
  pageSize: 50,
  beginTime: '2026-07-11 12:00:00',
  endTime: '2026-07-18 12:00:00',
  flowId: '60705406544193',
  sourceIp: '10.0.0.130',
  destinationIp: '91.189.91.81',
  transportProtocol: 'TCP',
  applicationProtocol: 'HTTP'
}

describe('traffic flow api', () => {
  beforeEach(() => {
    mocks.get.mockReset()
    mocks.post.mockReset()
  })

  it('searches the backend flow page and forwards feedback', async () => {
    const response = {
      code: 200,
      data: { total: 0, list: [], page: 2, pageSize: 50 },
      message: ''
    }
    mocks.post.mockResolvedValue(response)

    await expect(searchTrafficFlows(search, 'silent')).resolves.toBe(response)
    expect(mocks.post).toHaveBeenCalledWith({
      url: '/api/traffic/flows/search',
      data: search,
      feedback: 'silent'
    })
  })

  it('loads a database-paged transaction detail', async () => {
    const response = { code: 200, data: {}, message: '' }
    const params = {
      flowTime: '2026-07-18 20:00:02',
      txPage: 2,
      txPageSize: 100
    }
    mocks.get.mockResolvedValue(response)

    await expect(getTrafficFlowDetail(60705406544193, params, 'default')).resolves.toBe(response)
    expect(mocks.get).toHaveBeenCalledWith({
      url: '/api/traffic/flows/60705406544193',
      params,
      feedback: 'default'
    })
  })
})
