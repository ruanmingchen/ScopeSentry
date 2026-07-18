import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const mocks = vi.hoisted(() => ({
  push: vi.fn(),
  query: {} as Record<string, string>,
  statistics: vi.fn()
}))

vi.mock('vue-router', async () => {
  const actual = await vi.importActual<typeof import('vue-router')>('vue-router')
  return {
    ...actual,
    useRoute: () => ({ query: mocks.query }),
    useRouter: () => ({ push: mocks.push })
  }
})

vi.mock('@/hooks/web/useI18n', () => ({
  useI18n: () => ({ t: (key: string) => key })
}))

vi.mock('@/components/ContentWrap', () => ({
  ContentWrap: { template: '<section><slot name="header"></slot><slot></slot></section>' }
}))

vi.mock('@/components/Echart', () => ({
  Echart: { props: ['options'], template: '<div data-testid="statistics-chart"></div>' }
}))

vi.mock('@/api/traffic/analytics', () => ({
  getTrafficStatistics: mocks.statistics
}))

import type { TrafficStatisticsReport } from '@/api/traffic/types/analytics'
import Statistics from './Statistics.vue'

const report: TrafficStatisticsReport = {
  beginTime: '2026-07-17 00:00:00',
  endTime: '2026-07-18 12:00:00',
  dataAsOf: '2026-07-18 12:00:04',
  source: 'api_vulnerabilities',
  degradedItems: ['threatDistribution'],
  dailyStatistics: [
    { date: '2026-07-17', alertCount: 3, sourceCount: 2, targetCount: 1 },
    { date: '2026-07-18', alertCount: 5, sourceCount: 3, targetCount: 2 }
  ],
  severityDistribution: [{ key: 'critical', label: '严重', count: 4 }],
  topRules: [{ metricCode: 'ruleHitCount', key: '2100010', label: 'web_attack', count: 4 }],
  topSources: [{ metricCode: 'sourceAlertCount', key: '192.0.2.1', label: 'US', count: 5 }],
  threatDistribution: [{ key: 'web_attack', label: 'web_attack', count: 6 }],
  metricDefinitions: [
    {
      metricCode: 'ruleHitCount',
      label: '规则命中事件数',
      unit: 'events',
      definition: '按 matching_rule 分组后的告警记录数'
    },
    {
      metricCode: 'sourceAlertCount',
      label: '来源告警事件数',
      unit: 'events',
      definition: '按源 IP 分组后的告警记录数'
    }
  ],
  limit: 10
}

const response = <T>(data: T) => ({ code: 200, data, message: '' })

describe('TrafficStatistics', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date(2026, 6, 18, 12, 0, 0))
    Object.defineProperty(document, 'hidden', { configurable: true, value: false })
    mocks.query = {
      beginTime: '2026-07-17 00:00:00',
      endTime: '2026-07-18 12:00:00'
    }
    mocks.push.mockReset()
    mocks.statistics.mockReset().mockResolvedValue(response(report))
  })

  afterEach(() => {
    vi.restoreAllMocks()
    vi.useRealTimers()
  })

  it('loads the selected cross-day window and all five metric blocks', async () => {
    const wrapper = mount(Statistics)
    await flushPromises()

    expect(mocks.statistics).toHaveBeenCalledWith(
      {
        beginTime: '2026-07-17 00:00:00',
        endTime: '2026-07-18 12:00:00',
        limit: 10
      },
      'default'
    )
    expect(wrapper.text()).toContain('2026-07-17')
    expect(wrapper.text()).toContain('2026-07-18')
    expect(wrapper.find('[data-testid="daily-statistics"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="severity-distribution"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="top-rules"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="top-sources"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="threat-distribution"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('threatDistribution')
    wrapper.unmount()
  })

  it('keeps metric codes distinct from labels, units, and definitions', async () => {
    const wrapper = mount(Statistics)
    await flushPromises()

    const definition = wrapper.get('[data-testid="metric-ruleHitCount"]')
    expect(definition.text()).toContain('ruleHitCount')
    expect(definition.text()).toContain('规则命中事件数')
    expect(definition.text()).toContain('events')
    expect(definition.text()).toContain('按 matching_rule 分组后的告警记录数')
    expect(wrapper.get('[data-testid="rule-2100010"]').text()).toContain('web_attack')
    expect(wrapper.get('[data-testid="rule-2100010"]').text()).toContain('4')
    wrapper.unmount()
  })

  it('renders independent empty states without treating TopN length as a total', async () => {
    mocks.statistics.mockResolvedValueOnce(
      response({
        ...report,
        dailyStatistics: [],
        severityDistribution: [],
        topRules: [],
        topSources: [],
        threatDistribution: []
      })
    )

    const wrapper = mount(Statistics)
    await flushPromises()

    expect(wrapper.findAll('[data-testid="statistics-empty"]')).toHaveLength(5)
    expect(wrapper.text()).not.toContain('total: 0')
    wrapper.unmount()
  })

  it('drills ranked rules and sources into supported alert filters', async () => {
    const wrapper = mount(Statistics)
    await flushPromises()

    await wrapper.get('[data-testid="rule-2100010"]').trigger('click')
    expect(mocks.push).toHaveBeenLastCalledWith({
      path: '/traffic/alerts',
      query: {
        beginTime: '2026-07-17 00:00:00',
        endTime: '2026-07-18 12:00:00',
        sid: '2100010'
      }
    })

    await wrapper.get('[data-testid="source-192.0.2.1"]').trigger('click')
    expect(mocks.push).toHaveBeenLastCalledWith({
      path: '/traffic/alerts',
      query: {
        beginTime: '2026-07-17 00:00:00',
        endTime: '2026-07-18 12:00:00',
        sourceIp: '192.0.2.1'
      }
    })
    wrapper.unmount()
  })

  it('shows a page-level error when the statistics endpoint is unavailable', async () => {
    mocks.statistics.mockRejectedValueOnce(new Error('unavailable'))

    const wrapper = mount(Statistics)
    await flushPromises()

    expect(wrapper.find('[data-testid="statistics-error"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="daily-statistics"]').exists()).toBe(false)
    wrapper.unmount()
  })
})
