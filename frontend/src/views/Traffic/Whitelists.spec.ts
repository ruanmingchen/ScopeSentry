import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const mocks = vi.hoisted(() => ({ search: vi.fn() }))
vi.mock('@/hooks/web/useI18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/components/ContentWrap', () => ({
  ContentWrap: { template: '<section><slot name="header"></slot><slot></slot></section>' }
}))
vi.mock('@/api/traffic/whitelist', () => ({ searchTrafficWhitelists: mocks.search }))

import type { TrafficWhitelistPage } from '@/api/traffic/types/whitelist'
import Whitelists from './Whitelists.vue'

const page: TrafficWhitelistPage = {
  rows: [
    {
      id: 7,
      category: 'TARGET_INTELLIGENCE',
      direction: 'ANY',
      targetType: 'DOMAIN',
      target: 'example.com',
      domainWildcard: true,
      remark: 'trusted service',
      createdBy: 'operator',
      createdAt: '2026-07-17T10:00:00+08:00',
      updatedAt: '2026-07-18T10:00:00+08:00',
      editable: true
    },
    {
      id: 8,
      category: 'UNKNOWN',
      direction: 'UNKNOWN',
      targetType: 'UNKNOWN',
      target: 'legacy-row',
      domainWildcard: false,
      createdAt: '2026-07-16T10:00:00+08:00',
      updatedAt: '2026-07-16T10:00:00+08:00',
      editable: false
    }
  ],
  total: 41,
  page: 1,
  pageSize: 20
}
const response = (data = page) => ({ code: 200, data, message: '' })

describe('TrafficWhitelists', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    Object.defineProperty(document, 'hidden', { configurable: true, value: false })
    mocks.search.mockReset().mockResolvedValue(response())
  })
  afterEach(() => {
    vi.restoreAllMocks()
    vi.useRealTimers()
  })

  it('searches the three exact product tabs and displays audit fields', async () => {
    const wrapper = mount(Whitelists)
    await flushPromises()
    expect(mocks.search).toHaveBeenCalledWith(
      { page: 1, pageSize: 20, category: 'TARGET_INTELLIGENCE', keyword: '', targetType: '' },
      'default'
    )
    expect(wrapper.text()).toContain('example.com')
    expect(wrapper.text()).toContain('operator')
    expect(wrapper.text()).toContain('2026-07-17T10:00:00+08:00')
    expect(wrapper.text()).toContain('2026-07-18T10:00:00+08:00')
    expect(wrapper.text()).toContain('traffic.whitelists.readOnly')

    await wrapper.get('[data-testid="tab-internal"]').trigger('click')
    await flushPromises()
    expect(mocks.search).toHaveBeenLastCalledWith(
      expect.objectContaining({ category: 'INTERNAL_ASSET_IP', page: 1 }),
      'default'
    )
    await wrapper.get('[data-testid="tab-range"]').trigger('click')
    await flushPromises()
    expect(mocks.search).toHaveBeenLastCalledWith(
      expect.objectContaining({ category: 'MONITORED_IP_RANGE', page: 1 }),
      'default'
    )
    wrapper.unmount()
  })

  it('supports keyword, target type, and backend pagination', async () => {
    const wrapper = mount(Whitelists)
    await flushPromises()
    await wrapper.get('[data-testid="whitelist-keyword"]').setValue('example')
    await wrapper.get('[data-testid="whitelist-target-type"]').setValue('DOMAIN')
    await wrapper.get('[data-testid="whitelist-search"]').trigger('click')
    await flushPromises()
    expect(mocks.search).toHaveBeenLastCalledWith(
      expect.objectContaining({ keyword: 'example', targetType: 'DOMAIN', page: 1 }),
      'default'
    )
    await wrapper.get('[data-testid="whitelist-next"]').trigger('click')
    await flushPromises()
    expect(mocks.search).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2 }), 'default')
    wrapper.unmount()
  })

  it('shows 503 and silently refreshes only the search endpoint', async () => {
    mocks.search.mockRejectedValueOnce(new Error('503'))
    const wrapper = mount(Whitelists)
    await flushPromises()
    expect(wrapper.find('[data-testid="whitelist-error"]').exists()).toBe(true)
    mocks.search.mockResolvedValue(response())
    await vi.advanceTimersByTimeAsync(60_000)
    await flushPromises()
    expect(mocks.search).toHaveBeenLastCalledWith(expect.any(Object), 'silent')
    wrapper.unmount()
  })

  it('contains no unpublished write or legacy controls', async () => {
    const wrapper = mount(Whitelists)
    await flushPromises()
    expect(wrapper.find('input[type="checkbox"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="whitelist-create"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="whitelist-delete"]').exists()).toBe(false)
    expect(wrapper.html()).not.toMatch(/whiteType|threatTypeSub|v-hasPermi|已生效|\/page/)
    wrapper.unmount()
  })
})
