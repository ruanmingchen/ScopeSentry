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

import {
  getTrafficEngines,
  getTrafficKnowledgePackages,
  getTrafficProtocolList,
  getTrafficRule,
  getTrafficTempRules,
  searchTrafficRules
} from './control'
import type { TrafficRuleSearchRequest } from './types/control'

describe('traffic control read api', () => {
  beforeEach(() => {
    mocks.get.mockReset().mockResolvedValue({ code: 200, data: [], message: '' })
    mocks.post.mockReset().mockResolvedValue({ code: 200, data: {}, message: '' })
  })

  it.each([
    ['protocols', getTrafficProtocolList, '/api/traffic/engine/protocols'],
    ['engines', getTrafficEngines, '/api/traffic/engine/nodes'],
    ['packages', getTrafficKnowledgePackages, '/api/traffic/knowledge/packages'],
    ['temporary rules', getTrafficTempRules, '/api/traffic/knowledge/temp-rules']
  ])('loads %s from the exact published route', async (_, call, url) => {
    await call('silent')

    expect(mocks.get).toHaveBeenCalledWith({ url, feedback: 'silent' })
  })

  it('searches rules with the exact public request body', async () => {
    const request: TrafficRuleSearchRequest = {
      page: 2,
      pageSize: 50,
      keyword: 'web',
      category: 'attempted-admin',
      riskLevel: 'high',
      enabled: true
    }

    await searchTrafficRules(request, 'default')

    expect(mocks.post).toHaveBeenCalledWith({
      url: '/api/traffic/rules/search',
      data: request,
      feedback: 'default'
    })
  })

  it('loads one rule by SID', async () => {
    await getTrafficRule(2100010, 'silent')

    expect(mocks.get).toHaveBeenCalledWith({
      url: '/api/traffic/rules/2100010',
      feedback: 'silent'
    })
  })

  it('does not export unpublished write APIs or legacy paths', async () => {
    const api = await import('./control')
    const serialized = JSON.stringify(Object.keys(api))

    expect(serialized).not.toMatch(/update|upload|import|download|delete|restore|create/i)
    expect(serialized).not.toMatch(/engine-status|knowledge-base/)
  })
})
