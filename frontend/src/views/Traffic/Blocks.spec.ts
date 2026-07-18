import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const mocks = vi.hoisted(() => ({
  all: vi.fn(),
  active: vi.fn(),
  history: vi.fn(),
  replace: vi.fn(),
  route: { query: {} as Record<string, unknown> }
}))

vi.mock('@/hooks/web/useI18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/components/ContentWrap', () => ({
  ContentWrap: { template: '<section><slot name="header"></slot><slot></slot></section>' }
}))
vi.mock('vue-router', () => ({
  useRoute: () => mocks.route,
  useRouter: () => ({ replace: mocks.replace })
}))
vi.mock('@/api/traffic/response', () => ({
  searchTrafficBlocks: mocks.all,
  searchActiveTrafficBlocks: mocks.active,
  searchTrafficBlockHistory: mocks.history
}))

import type { TrafficBlockPage } from '@/api/traffic/types/response'
import Blocks from './Blocks.vue'

const page: TrafficBlockPage = {
  rows: [
    {
      id: 7,
      sid: 1100000007,
      ip: '192.0.2.10',
      sourcePort: 443,
      sourceLocation: 'test network',
      destinationRange: '10.0.0.0/8',
      hostIpBlockType: 'manual',
      destinationPort: 'any',
      policyName: 'edge policy',
      scheduleId: 'schedule-7',
      reason: 'incident review',
      operator: 'operator',
      active: true,
      executionState: 'APPLIED',
      startedAt: '2026-07-18T10:00:00+08:00',
      alertId: 99,
      occurredAt: '2026-07-18T09:58:00+08:00'
    }
  ],
  total: 41,
  page: 1,
  pageSize: 20
}
const response = (data = page) => ({ code: 200, data, message: '' })

describe('TrafficBlocks', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    Object.defineProperty(document, 'hidden', { configurable: true, value: false })
    mocks.route.query = {}
    mocks.replace.mockReset().mockResolvedValue(undefined)
    for (const search of [mocks.all, mocks.active, mocks.history]) {
      search.mockReset().mockResolvedValue(response())
    }
  })

  afterEach(() => {
    vi.restoreAllMocks()
    vi.useRealTimers()
  })

  it('searches all, active, and history without synthetic filters', async () => {
    const wrapper = mount(Blocks)
    await flushPromises()

    expect(mocks.active).toHaveBeenCalledWith({ page: 1, pageSize: 20, ip: '' }, 'default')
    expect(wrapper.text()).toContain('192.0.2.10')
    expect(wrapper.text()).toContain('APPLIED')
    expect(wrapper.text()).toContain('incident review')
    expect(wrapper.text()).toContain('operator')
    expect(wrapper.text()).toContain('1100000007')
    expect(wrapper.text()).toContain('2026-07-18T10:00:00+08:00')

    await wrapper.get('[data-testid="tab-all-blocks"]').trigger('click')
    await flushPromises()
    expect(mocks.all).toHaveBeenLastCalledWith({ page: 1, pageSize: 20, ip: '' }, 'default')

    await wrapper.get('[data-testid="tab-block-history"]').trigger('click')
    await flushPromises()
    expect(mocks.history).toHaveBeenLastCalledWith({ page: 1, pageSize: 20, ip: '' }, 'default')
    expect(JSON.stringify(mocks.history.mock.calls)).not.toContain('active')
    wrapper.unmount()
  })

  it('accepts only a single IPv4 and paginates with backend state', async () => {
    const wrapper = mount(Blocks)
    await flushPromises()

    await wrapper.get('[data-testid="block-ip"]').setValue(' 198.51.100.8 ')
    await wrapper.get('[data-testid="block-search"]').trigger('click')
    await flushPromises()
    expect(mocks.active).toHaveBeenLastCalledWith(
      { page: 1, pageSize: 20, ip: '198.51.100.8' },
      'default'
    )

    for (const invalid of ['2001:db8::1', '192.0.2.0/24', '192.0.2.1-192.0.2.4', 'example.com']) {
      const calls = mocks.active.mock.calls.length
      await wrapper.get('[data-testid="block-ip"]').setValue(invalid)
      await wrapper.get('[data-testid="block-search"]').trigger('click')
      await flushPromises()
      expect(mocks.active).toHaveBeenCalledTimes(calls)
      expect(wrapper.find('[data-testid="block-ip-error"]').exists()).toBe(true)
    }

    await wrapper.get('[data-testid="block-ip"]').setValue('')
    await wrapper.get('[data-testid="block-search"]').trigger('click')
    await flushPromises()
    await wrapper.get('[data-testid="block-next"]').trigger('click')
    await flushPromises()
    expect(mocks.active).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2 }), 'default')
    wrapper.unmount()
  })

  it('consumes the route ip once and replaces the canonical read route', async () => {
    mocks.route.query = { ip: '203.0.113.9', alertId: '42', occurredAt: 'ignored', openBlock: '1' }
    const wrapper = mount(Blocks)
    await flushPromises()

    expect(mocks.active).toHaveBeenCalledWith(
      { page: 1, pageSize: 20, ip: '203.0.113.9' },
      'default'
    )
    expect(mocks.replace).toHaveBeenCalledOnce()
    expect(mocks.replace).toHaveBeenCalledWith({ path: '/traffic/blocks' })
    wrapper.unmount()
  })

  it('does not forward unsupported route targets to the read API', async () => {
    mocks.route.query = { ip: '2001:db8::1' }
    const wrapper = mount(Blocks)
    await flushPromises()

    expect(mocks.active).toHaveBeenCalledWith({ page: 1, pageSize: 20, ip: '' }, 'default')
    expect(mocks.replace).toHaveBeenCalledWith({ path: '/traffic/blocks' })
    wrapper.unmount()
  })

  it('shows 503 and silently refreshes only the active read endpoint', async () => {
    mocks.active.mockRejectedValueOnce(new Error('503'))
    const wrapper = mount(Blocks)
    await flushPromises()
    expect(wrapper.find('[data-testid="blocks-error"]').exists()).toBe(true)

    mocks.active.mockResolvedValue(response())
    await vi.advanceTimersByTimeAsync(60_000)
    await flushPromises()
    expect(mocks.active).toHaveBeenLastCalledWith(expect.any(Object), 'silent')
    expect(mocks.all).not.toHaveBeenCalled()
    expect(mocks.history).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('contains no response writes or legacy controls', async () => {
    const wrapper = mount(Blocks)
    await flushPromises()
    expect(wrapper.find('[data-testid="block-create"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="block-unblock"]').exists()).toBe(false)
    expect(wrapper.html()).not.toMatch(/blockDstRange|srcPort|dstPort|applyStatus|BLOCK_FIVE_TUPLE/)
    expect(wrapper.text()).not.toMatch(/请求封禁|解封/)
    wrapper.unmount()
  })
})
