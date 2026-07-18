import { defineComponent, nextTick, ref } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const mocks = vi.hoisted(() => ({
  disposition: vi.fn(),
  overview: vi.fn(),
  push: vi.fn(),
  workbench: vi.fn()
}))

vi.mock('vue-router', async () => {
  const actual = await vi.importActual<typeof import('vue-router')>('vue-router')
  return { ...actual, useRouter: () => ({ push: mocks.push }) }
})

vi.mock('@/hooks/web/useI18n', () => ({
  useI18n: () => ({ t: (key: string) => key })
}))

vi.mock('@/components/ContentWrap', () => ({
  ContentWrap: { template: '<section><slot name="header"></slot><slot></slot></section>' }
}))

vi.mock('@/components/Echart', () => ({
  Echart: { props: ['options'], template: '<div data-testid="chart"></div>' }
}))

vi.mock('@/api/traffic/analytics', () => ({
  getTrafficLatestDisposition: mocks.disposition,
  getTrafficOverview: mocks.overview,
  getTrafficWorkbenchKPI: mocks.workbench
}))

import type {
  TrafficLatestDisposition,
  TrafficOverview,
  TrafficWorkbenchKPI
} from '@/api/traffic/types/analytics'
import Dashboard from './Dashboard.vue'

const meta = {
  beginTime: '2026-07-17 12:00:00',
  endTime: '2026-07-18 12:00:00',
  dataAsOf: '2026-07-18 12:00:05',
  source: 'api_vulnerabilities',
  degradedItems: ['latest_disposition']
}

const overview: TrafficOverview = {
  ...meta,
  todayAlertCount: 12,
  activeSourceCount: 4,
  activeRuleCount: 3,
  trend: [{ bucketStart: '2026-07-18 11:00:00', alertCount: 7, sourceCount: 2 }],
  topSources: [{ sourceIp: '198.51.100.10', location: 'unknown', count: 9 }],
  latestAlerts: [
    {
      id: 42,
      occurredAt: '2026-07-18 11:30:00',
      severity: 'high',
      threatType: 'scan',
      sourceIp: '198.51.100.10',
      destinationIp: '203.0.113.20',
      destinationPort: 443,
      sid: 2100498,
      flowId: 60705406544193,
      transactionId: 56312
    }
  ]
}

const workbench: TrafficWorkbenchKPI = {
  ...meta,
  todayAlertTotal: 30,
  dailyTrend: [{ date: '2026-07-18', count: 30 }]
}

const disposition: TrafficLatestDisposition = {
  ...meta,
  rows: [
    {
      id: 8,
      sourceIp: '198.51.100.10',
      startedAt: '2026-07-18 11:00:00',
      endsAt: '2026-07-18 13:00:00',
      alertId: 42,
      status: 'active'
    }
  ],
  total: 1
}

const response = <T>(data: T) => ({ code: 200, data, message: '' })

const deferred = <T>() => {
  let resolve!: (value: T) => void
  const promise = new Promise<T>((done) => {
    resolve = done
  })
  return { promise, resolve }
}

const mountDashboard = () =>
  mount(Dashboard, {
    global: {
      stubs: {
        Echart: {
          props: ['options'],
          template: '<div data-testid="chart"></div>'
        }
      }
    }
  })

describe('TrafficDashboard', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date(2026, 6, 18, 12, 0, 0))
    Object.defineProperty(document, 'hidden', { configurable: true, value: false })
    mocks.push.mockReset()
    mocks.overview.mockReset().mockResolvedValue(response(overview))
    mocks.workbench.mockReset().mockResolvedValue(response(workbench))
    mocks.disposition.mockReset().mockResolvedValue(response(disposition))
  })

  afterEach(() => {
    vi.restoreAllMocks()
    vi.useRealTimers()
  })

  it('sends one frozen time-window request to all panels and renders analytics metadata', async () => {
    const wrapper = mountDashboard()
    await flushPromises()

    const requests = [
      mocks.overview.mock.calls[0][0],
      mocks.workbench.mock.calls[0][0],
      mocks.disposition.mock.calls[0][0]
    ]
    expect(requests[0]).toBe(requests[1])
    expect(requests[1]).toBe(requests[2])
    expect(Object.isFrozen(requests[0])).toBe(true)
    expect(requests[0]).toEqual({
      beginTime: '2026-07-11 12:00:00',
      endTime: '2026-07-18 12:00:00',
      limit: 10
    })
    expect(wrapper.text()).toContain('12')
    expect(wrapper.text()).toContain('30')
    expect(wrapper.text()).toContain('2026-07-18 12:00:05')
    expect(wrapper.text()).toContain('api_vulnerabilities')
    expect(wrapper.text()).toContain('latest_disposition')
    wrapper.unmount()
  })

  it('keeps panels independent when an analytics request fails', async () => {
    mocks.overview.mockRejectedValueOnce(new Error('overview unavailable'))

    const wrapper = mountDashboard()
    await flushPromises()

    expect(wrapper.find('[data-testid="overview-error"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('30')
    expect(wrapper.text()).toContain('198.51.100.10')
    expect(wrapper.find('[data-testid="overview-kpis"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('shows explicit empty states instead of inventing analytics data', async () => {
    mocks.overview.mockResolvedValueOnce(
      response({ ...overview, trend: [], topSources: [], latestAlerts: [] })
    )
    mocks.workbench.mockResolvedValueOnce(response({ ...workbench, dailyTrend: [] }))
    mocks.disposition.mockResolvedValueOnce(response({ ...disposition, rows: [], total: 0 }))

    const wrapper = mountDashboard()
    await flushPromises()

    expect(wrapper.findAll('[data-testid="panel-empty"]').length).toBeGreaterThanOrEqual(3)
    wrapper.unmount()
  })

  it('drills a latest alert down using only supported alert query names', async () => {
    const wrapper = mountDashboard()
    await flushPromises()

    await wrapper.get('[data-testid="latest-alert-42"]').trigger('click')

    expect(mocks.push).toHaveBeenCalledWith({
      path: '/traffic/alerts',
      query: {
        beginTime: '2026-07-11 12:00:00',
        endTime: '2026-07-18 12:00:00',
        severity: 'high',
        sourceIp: '198.51.100.10',
        sid: '2100498'
      }
    })
    wrapper.unmount()
  })

  it('uses default feedback manually and silent feedback on the timer without clearing data', async () => {
    const wrapper = mountDashboard()
    await flushPromises()

    await wrapper.get('[data-testid="dashboard-refresh"]').trigger('click')
    await flushPromises()
    expect(mocks.overview).toHaveBeenLastCalledWith(expect.any(Object), 'default')

    const pending = deferred<ReturnType<typeof response<TrafficOverview>>>()
    mocks.overview.mockReturnValueOnce(pending.promise)
    await vi.advanceTimersByTimeAsync(60_000)

    expect(mocks.overview).toHaveBeenLastCalledWith(expect.any(Object), 'silent')
    expect(wrapper.text()).toContain('198.51.100.10')
    expect(wrapper.find('[data-testid="dashboard-silent"]').exists()).toBe(true)

    pending.resolve(response(overview))
    await flushPromises()
    wrapper.unmount()
  })

  it('pauses while hidden and refreshes after visibility and keep-alive activation', async () => {
    const show = ref(true)
    const Host = defineComponent({
      components: { Dashboard },
      setup: () => ({ show }),
      template: '<KeepAlive><Dashboard v-if="show" /></KeepAlive>'
    })
    const wrapper = mount(Host, {
      global: { stubs: { Echart: { template: '<div></div>' } } }
    })
    await flushPromises()
    const initialCalls = mocks.overview.mock.calls.length

    Object.defineProperty(document, 'hidden', { configurable: true, value: true })
    document.dispatchEvent(new Event('visibilitychange'))
    await vi.advanceTimersByTimeAsync(60_000)
    expect(mocks.overview).toHaveBeenCalledTimes(initialCalls)

    Object.defineProperty(document, 'hidden', { configurable: true, value: false })
    document.dispatchEvent(new Event('visibilitychange'))
    await flushPromises()
    expect(mocks.overview).toHaveBeenLastCalledWith(expect.any(Object), 'silent')

    show.value = false
    await nextTick()
    const deactivatedCalls = mocks.overview.mock.calls.length
    await vi.advanceTimersByTimeAsync(60_000)
    expect(mocks.overview).toHaveBeenCalledTimes(deactivatedCalls)

    show.value = true
    await nextTick()
    await flushPromises()
    expect(mocks.overview).toHaveBeenLastCalledWith(expect.any(Object), 'silent')
    wrapper.unmount()
  })
})
