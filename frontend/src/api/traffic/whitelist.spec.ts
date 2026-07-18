import { beforeEach, describe, expect, it, vi } from 'vitest'

const mocks = vi.hoisted(() => ({ post: vi.fn() }))

vi.mock('@/axios', () => ({ default: { post: mocks.post } }))

import { searchTrafficWhitelists } from './whitelist'
import type { TrafficWhitelistQuery } from './types/whitelist'

describe('traffic whitelist read api', () => {
  beforeEach(() => mocks.post.mockReset().mockResolvedValue({ code: 200, data: {}, message: '' }))

  it('posts the exact bounded product query and feedback', async () => {
    const query: TrafficWhitelistQuery = {
      page: 2,
      pageSize: 20,
      category: 'TARGET_INTELLIGENCE',
      keyword: 'example.com',
      targetType: 'DOMAIN'
    }
    await searchTrafficWhitelists(query, 'silent')
    expect(mocks.post).toHaveBeenCalledWith({
      url: '/api/traffic/whitelists/search',
      data: query,
      feedback: 'silent'
    })
  })

  it('does not expose legacy paging or unpublished writes', async () => {
    const api = await import('./whitelist')
    expect(JSON.stringify(Object.keys(api))).not.toMatch(/create|update|delete|publish|\/page/i)
  })
})
