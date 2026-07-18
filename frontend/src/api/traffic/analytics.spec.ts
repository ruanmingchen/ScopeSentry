import { beforeEach, describe, expect, it, vi } from 'vitest'

const mocks = vi.hoisted(() => ({ post: vi.fn() }))

vi.mock('@/axios', () => ({ default: { post: mocks.post } }))

import {
  getTrafficLatestDisposition,
  getTrafficLoginAnalysis,
  getTrafficOverview,
  getTrafficSourceProfiles,
  getTrafficStatistics,
  getTrafficWorkbenchKPI
} from './analytics'
import type { TrafficAnalyticsRequest } from './types/analytics'

const request = Object.freeze<TrafficAnalyticsRequest>({
  beginTime: '2026-07-17 20:00:00',
  endTime: '2026-07-18 20:00:00',
  limit: 20
})

describe('traffic analytics api', () => {
  beforeEach(() => {
    mocks.post.mockReset().mockResolvedValue({ code: 200, data: {}, message: '' })
  })

  it.each([
    ['overview', getTrafficOverview],
    ['source-profiles', getTrafficSourceProfiles],
    ['login-analysis', getTrafficLoginAnalysis],
    ['workbench-kpi', getTrafficWorkbenchKPI],
    ['latest-disposition', getTrafficLatestDisposition],
    ['stats-report', getTrafficStatistics]
  ] as const)('posts the frozen request to %s without mutation', async (path, api) => {
    const before = { ...request }

    await api(request, 'silent')

    expect(mocks.post).toHaveBeenCalledWith({
      url: `/api/traffic/dashboard/${path}`,
      data: request,
      feedback: 'silent'
    })
    expect(request).toEqual(before)
  })
})
