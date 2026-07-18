import { beforeEach, describe, expect, it, vi } from 'vitest'

const mocks = vi.hoisted(() => ({ post: vi.fn() }))

vi.mock('@/axios', () => ({ default: { post: mocks.post } }))

import {
  searchActiveTrafficBlocks,
  searchTrafficBlockHistory,
  searchTrafficBlocks
} from './response'
import type { TrafficBlockSearchRequest } from './types/response'

describe('traffic response read api', () => {
  beforeEach(() => mocks.post.mockReset().mockResolvedValue({ code: 200, data: {}, message: '' }))

  it.each([
    ['all', searchTrafficBlocks, '/api/traffic/blocks/search'],
    ['active', searchActiveTrafficBlocks, '/api/traffic/blocks/active/search'],
    ['history', searchTrafficBlockHistory, '/api/traffic/blocks/history/search']
  ] as const)('posts the exact %s search contract', async (_scope, search, url) => {
    const query: TrafficBlockSearchRequest = { page: 2, pageSize: 20, ip: '192.0.2.10' }

    await search(query, 'silent')

    expect(mocks.post).toHaveBeenCalledWith({ url, data: query, feedback: 'silent' })
  })

  it('does not inject synthetic active fields for dedicated searches', async () => {
    const query: TrafficBlockSearchRequest = { page: 1, pageSize: 50 }

    await searchActiveTrafficBlocks(query)
    await searchTrafficBlockHistory(query)

    expect(mocks.post.mock.calls[0]?.[0].data).toBe(query)
    expect(mocks.post.mock.calls[1]?.[0].data).toBe(query)
    expect(mocks.post.mock.calls.flat()).not.toContainEqual(
      expect.objectContaining({ active: expect.any(Boolean) })
    )
  })

  it('does not expose legacy paths or unpublished write operations', async () => {
    const api = await import('./response')
    expect(JSON.stringify(Object.keys(api))).not.toMatch(
      /blockTraffic|unblock|create|update|delete/i
    )
    expect(JSON.stringify(mocks.post.mock.calls)).not.toMatch(/block-host|alerts\/action/i)
  })
})
