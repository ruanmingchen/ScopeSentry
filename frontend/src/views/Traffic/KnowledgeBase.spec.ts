import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const mocks = vi.hoisted(() => ({
  packages: vi.fn(),
  tempRules: vi.fn()
}))

vi.mock('@/hooks/web/useI18n', () => ({
  useI18n: () => ({ t: (key: string) => key })
}))

vi.mock('@/components/ContentWrap', () => ({
  ContentWrap: { template: '<section><slot name="header"></slot><slot></slot></section>' }
}))

vi.mock('@/api/traffic/control', () => ({
  getTrafficKnowledgePackages: mocks.packages,
  getTrafficTempRules: mocks.tempRules
}))

import type { TrafficKnowledgePackage, TrafficTempRule } from '@/api/traffic/types/control'
import KnowledgeBase from './KnowledgeBase.vue'

const packages: TrafficKnowledgePackage[] = [
  {
    id: 3,
    filename: 'suricata-20260718.rules',
    type: 1,
    typeLabel: 'Suricata rules',
    enabled: true,
    ruleCount: 285,
    status: 'ready',
    updatedAt: '2026-07-18T11:30:00+08:00',
    userName: 'operator',
    description: 'production rules',
    writable: false,
    relativePath: 'rules/suricata-20260718.rules'
  }
]

const tempRules: TrafficTempRule[] = [
  {
    id: 9,
    createdAt: '2026-07-18T10:00:00+08:00',
    updatedAt: '2026-07-18T11:00:00+08:00',
    enabled: false,
    deleted: true,
    info: 'temporary suspicious source',
    protocol: 'TCP',
    port: '443',
    remark: 'incident-42',
    showType: 'source'
  }
]

const response = <T>(data: T) => ({ code: 200, data, message: '' })

describe('TrafficKnowledgeBase', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    Object.defineProperty(document, 'hidden', { configurable: true, value: false })
    mocks.packages.mockReset().mockResolvedValue(response(packages))
    mocks.tempRules.mockReset().mockResolvedValue(response(tempRules))
  })

  afterEach(() => {
    vi.restoreAllMocks()
    vi.useRealTimers()
  })

  it('lazy-loads package and temporary-rule tabs with exact read fields', async () => {
    const wrapper = mount(KnowledgeBase)
    await flushPromises()

    expect(mocks.packages).toHaveBeenCalledWith('default')
    expect(mocks.tempRules).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('suricata-20260718.rules')
    expect(wrapper.text()).toContain('Suricata rules')
    expect(wrapper.text()).toContain('285')
    expect(wrapper.text()).toContain('ready')
    expect(wrapper.text()).toContain('2026-07-18T11:30:00+08:00')
    expect(wrapper.text()).toContain('traffic.knowledge.readOnly')
    expect(wrapper.text()).not.toContain('readOnlyReason')

    await wrapper.get('[data-testid="tab-temp-rules"]').trigger('click')
    await flushPromises()
    expect(mocks.tempRules).toHaveBeenCalledWith('default')
    expect(wrapper.text()).toContain('temporary suspicious source')
    expect(wrapper.text()).toContain('TCP')
    expect(wrapper.text()).toContain('443')
    expect(wrapper.text()).toContain('incident-42')
    expect(wrapper.text()).toContain('traffic.knowledge.deleted')
    wrapper.unmount()
  })

  it('silently refreshes only the active knowledge tab', async () => {
    const wrapper = mount(KnowledgeBase)
    await flushPromises()
    await wrapper.get('[data-testid="tab-temp-rules"]').trigger('click')
    await flushPromises()
    const packageCalls = mocks.packages.mock.calls.length

    await vi.advanceTimersByTimeAsync(60_000)
    await flushPromises()

    expect(mocks.tempRules).toHaveBeenLastCalledWith('silent')
    expect(mocks.packages).toHaveBeenCalledTimes(packageCalls)
    wrapper.unmount()
  })

  it('keeps failures and empty data explicit per active tab', async () => {
    mocks.packages.mockRejectedValueOnce(new Error('503'))

    const wrapper = mount(KnowledgeBase)
    await flushPromises()

    expect(wrapper.find('[data-testid="package-error"]').exists()).toBe(true)
    expect(wrapper.text()).not.toContain('suricata-20260718.rules')

    mocks.tempRules.mockResolvedValueOnce(response([]))
    await wrapper.get('[data-testid="tab-temp-rules"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-testid="knowledge-empty"]').exists()).toBe(true)
    wrapper.unmount()
  })

  it('contains no unpublished download, import, manage, or bulk controls', async () => {
    const wrapper = mount(KnowledgeBase)
    await flushPromises()
    await wrapper.get('[data-testid="tab-temp-rules"]').trigger('click')
    await flushPromises()

    expect(wrapper.find('input[type="file"]').exists()).toBe(false)
    expect(wrapper.find('input[type="checkbox"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="knowledge-download"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="knowledge-import"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="temp-create"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="temp-delete"]').exists()).toBe(false)
    expect(wrapper.html()).not.toMatch(/v-hasPermi|knowledge-base\/|relativePath/)
    wrapper.unmount()
  })
})
