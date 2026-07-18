import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const mocks = vi.hoisted(() => ({
  engines: vi.fn(),
  protocols: vi.fn(),
  rule: vi.fn(),
  rules: vi.fn()
}))

vi.mock('@/hooks/web/useI18n', () => ({
  useI18n: () => ({ t: (key: string) => key })
}))

vi.mock('@/components/ContentWrap', () => ({
  ContentWrap: { template: '<section><slot name="header"></slot><slot></slot></section>' }
}))

vi.mock('@/api/traffic/control', () => ({
  getTrafficEngines: mocks.engines,
  getTrafficProtocolList: mocks.protocols,
  getTrafficRule: mocks.rule,
  searchTrafficRules: mocks.rules
}))

import type {
  TrafficEngine,
  TrafficProtocol,
  TrafficRule,
  TrafficRulePage
} from '@/api/traffic/types/control'
import EngineRules from './EngineRules.vue'

const engines: TrafficEngine[] = [
  {
    id: 'suricata',
    label: 'Suricata',
    description: 'Network detection engine',
    bindingSource: 'sync_info',
    bindingKey: 'suricata_status',
    syncInfoType: 'suricata',
    enabled: true,
    writable: false,
    readOnlyReason: 'engine RPC binding unavailable'
  },
  {
    id: 'extractor',
    label: 'Protocol extractor',
    bindingSource: 'protocol_config',
    bindingKey: 'extractor_enabled',
    enabled: false,
    writable: true
  }
]

const protocols: TrafficProtocol[] = [
  {
    id: 8,
    index: 1,
    name: 'http',
    displayName: 'HTTP',
    layer: 'application',
    description: 'HTTP transaction extraction',
    enabled: true
  }
]

const rule: TrafficRule = {
  id: 6,
  sid: 2100010,
  gid: 1,
  source: 'suricata.rules',
  detail: 'alert http any any -> any any (sid:2100010;)',
  name: 'web_attack',
  category: 'attempted-admin',
  riskLevel: 'high',
  enabled: true,
  hitCount: 4
}

const rulePage: TrafficRulePage = {
  rows: [rule],
  total: 51,
  page: 1,
  pageSize: 20
}

const response = <T>(data: T) => ({ code: 200, data, message: '' })

describe('TrafficEngineRules', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    Object.defineProperty(document, 'hidden', { configurable: true, value: false })
    mocks.engines.mockReset().mockResolvedValue(response(engines))
    mocks.protocols.mockReset().mockResolvedValue(response(protocols))
    mocks.rules.mockReset().mockResolvedValue(response(rulePage))
    mocks.rule.mockReset().mockResolvedValue(response(rule))
  })

  afterEach(() => {
    vi.restoreAllMocks()
    vi.useRealTimers()
  })

  it('lazy-loads only the active read tab', async () => {
    const wrapper = mount(EngineRules)
    await flushPromises()

    expect(mocks.engines).toHaveBeenCalledWith('default')
    expect(mocks.protocols).not.toHaveBeenCalled()
    expect(mocks.rules).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('Suricata')
    expect(wrapper.text()).toContain('Network detection engine')
    expect(wrapper.text()).toContain('engine RPC binding unavailable')

    await wrapper.get('[data-testid="tab-protocols"]').trigger('click')
    await flushPromises()
    expect(mocks.protocols).toHaveBeenCalledWith('default')
    expect(wrapper.text()).toContain('HTTP transaction extraction')

    await wrapper.get('[data-testid="tab-rules"]').trigger('click')
    await flushPromises()
    expect(mocks.rules).toHaveBeenCalledWith(
      {
        page: 1,
        pageSize: 20,
        keyword: '',
        category: '',
        riskLevel: '',
        enabled: undefined
      },
      'default'
    )
    wrapper.unmount()
  })

  it('supports rule filters, database pagination, and SID detail', async () => {
    const wrapper = mount(EngineRules)
    await flushPromises()
    await wrapper.get('[data-testid="tab-rules"]').trigger('click')
    await flushPromises()

    await wrapper.get('[data-testid="rule-keyword"]').setValue('web')
    await wrapper.get('[data-testid="rule-category"]').setValue('attempted-admin')
    await wrapper.get('[data-testid="rule-risk"]').setValue('high')
    await wrapper.get('[data-testid="rule-enabled"]').setValue('true')
    await wrapper.get('[data-testid="rule-search"]').trigger('click')
    await flushPromises()
    expect(mocks.rules).toHaveBeenLastCalledWith(
      expect.objectContaining({
        page: 1,
        keyword: 'web',
        category: 'attempted-admin',
        riskLevel: 'high',
        enabled: true
      }),
      'default'
    )

    await wrapper.get('[data-testid="rule-next"]').trigger('click')
    await flushPromises()
    expect(mocks.rules).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2 }), 'default')

    await wrapper.get('[data-testid="rule-2100010"]').trigger('click')
    await flushPromises()
    expect(mocks.rule).toHaveBeenCalledWith(2100010, 'default')
    expect(wrapper.get('[data-testid="rule-detail"]').text()).toContain(rule.detail)
    wrapper.unmount()
  })

  it('reports a read failure without fabricating engine state', async () => {
    mocks.engines.mockRejectedValueOnce(new Error('503'))

    const wrapper = mount(EngineRules)
    await flushPromises()

    expect(wrapper.find('[data-testid="engine-error"]').exists()).toBe(true)
    expect(wrapper.text()).not.toContain('Suricata')
    wrapper.unmount()
  })

  it('silently refreshes only the active tab', async () => {
    const wrapper = mount(EngineRules)
    await flushPromises()
    await wrapper.get('[data-testid="tab-protocols"]').trigger('click')
    await flushPromises()
    const engineCalls = mocks.engines.mock.calls.length
    const ruleCalls = mocks.rules.mock.calls.length

    await vi.advanceTimersByTimeAsync(60_000)
    await flushPromises()

    expect(mocks.protocols).toHaveBeenLastCalledWith('silent')
    expect(mocks.engines).toHaveBeenCalledTimes(engineCalls)
    expect(mocks.rules).toHaveBeenCalledTimes(ruleCalls)
    wrapper.unmount()
  })

  it('does not render write controls while the backend write gate is closed', async () => {
    const wrapper = mount(EngineRules)
    await flushPromises()

    expect(wrapper.find('input[type="checkbox"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="rule-import"]').exists()).toBe(false)
    expect(wrapper.html()).not.toMatch(/v-hasPermi|engine-status|rulePackage/)
    wrapper.unmount()
  })
})
