import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const mocks = vi.hoisted(() => ({
  login: vi.fn(),
  profiles: vi.fn(),
  push: vi.fn(),
  query: {} as Record<string, string>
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
  Echart: { props: ['options'], template: '<div data-testid="login-chart"></div>' }
}))

vi.mock('@/api/traffic/analytics', () => ({
  getTrafficLoginAnalysis: mocks.login,
  getTrafficSourceProfiles: mocks.profiles
}))

import type { TrafficLoginAnalysis, TrafficSourceProfiles } from '@/api/traffic/types/analytics'
import SourceProfiles from './SourceProfiles.vue'

const meta = {
  beginTime: '2026-07-17 12:00:00',
  endTime: '2026-07-18 12:00:00',
  dataAsOf: '2026-07-18 12:00:03',
  source: 'api_vulnerabilities',
  degradedItems: [] as string[]
}

const profiles: TrafficSourceProfiles = {
  ...meta,
  rows: [
    {
      sourceIp: '10.0.0.8',
      location: 'unknown',
      networkZone: 'internal',
      alertCount: 7,
      topThreat: 'credential_attack',
      assetMatched: true,
      assetRef: '64b64c2f8bcf86d130000001'
    },
    {
      sourceIp: '198.51.100.8',
      location: 'US',
      networkZone: 'external',
      alertCount: 3,
      assetMatched: false
    }
  ],
  total: 25,
  isTopN: true,
  limit: 10
}

const login: TrafficLoginAnalysis = {
  ...meta,
  source: 'network_flow_tx',
  totalAttempts: 3,
  successCount: 1,
  failureCount: 1,
  unknownCount: 1,
  attempts: [
    {
      transactionId: 56312,
      occurredAt: '2026-07-18 11:45:00',
      username: 'alice',
      protocol: 'HTTP',
      authenticationStatus: 'success'
    }
  ],
  protocols: [
    { protocol: 'HTTP', supported: true },
    { protocol: 'SSH', supported: false }
  ]
}

const response = <T>(data: T) => ({ code: 200, data, message: '' })

const mountPage = () => mount(SourceProfiles)

describe('TrafficSourceProfiles', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date(2026, 6, 18, 12, 0, 0))
    Object.defineProperty(document, 'hidden', { configurable: true, value: false })
    mocks.query = {}
    mocks.push.mockReset()
    mocks.profiles.mockReset().mockResolvedValue(response(profiles))
    mocks.login.mockReset().mockResolvedValue(response(login))
  })

  afterEach(() => {
    vi.restoreAllMocks()
    vi.useRealTimers()
  })

  it('uses one frozen request and presents explicit TopN, total, asset, and protocol semantics', async () => {
    const wrapper = mountPage()
    await flushPromises()

    const profileRequest = mocks.profiles.mock.calls[0][0]
    const loginRequest = mocks.login.mock.calls[0][0]
    expect(profileRequest).toBe(loginRequest)
    expect(Object.isFrozen(profileRequest)).toBe(true)
    expect(profileRequest).toEqual({
      beginTime: '2026-07-11 12:00:00',
      endTime: '2026-07-18 12:00:00',
      limit: 20
    })
    expect(wrapper.text()).toContain('Top 10')
    expect(wrapper.text()).toContain('25')
    expect(wrapper.text()).toContain('unknown')
    expect(wrapper.text()).toContain('64b64c2f8bcf86d130000001')
    expect(wrapper.text()).toContain('HTTP')
    expect(wrapper.text()).toContain('alice')
    expect(wrapper.get('[data-testid="protocol-SSH"]').attributes('data-supported')).toBe('false')
    wrapper.unmount()
  })

  it('honors the supported analytics drill-down window', async () => {
    mocks.query = {
      beginTime: '2026-07-17 00:00:00',
      endTime: '2026-07-18 11:00:00'
    }

    const wrapper = mountPage()
    await flushPromises()

    expect(mocks.profiles).toHaveBeenCalledWith(
      {
        beginTime: '2026-07-17 00:00:00',
        endTime: '2026-07-18 11:00:00',
        limit: 20
      },
      'default'
    )
    wrapper.unmount()
  })

  it('does not invent a total when the backend omits it', async () => {
    mocks.profiles.mockResolvedValueOnce(
      response({ ...profiles, total: undefined, degradedItems: ['sourceTotal'] })
    )

    const wrapper = mountPage()
    await flushPromises()

    expect(wrapper.find('[data-testid="source-total"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('sourceTotal')
    wrapper.unmount()
  })

  it('applies source filters client-side without changing or repeating the API request', async () => {
    const wrapper = mountPage()
    await flushPromises()

    await wrapper.get('[data-testid="source-filter-ip"]').setValue('198.51')
    expect(wrapper.text()).not.toContain('10.0.0.8')
    expect(wrapper.text()).toContain('198.51.100.8')
    expect(mocks.profiles).toHaveBeenCalledTimes(1)

    await wrapper.get('[data-testid="source-filter-asset"]').setValue('matched')
    expect(wrapper.find('[data-testid="profile-empty"]').exists()).toBe(true)
    expect(mocks.profiles).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })

  it('keeps source profiles usable when login analysis fails', async () => {
    mocks.login.mockRejectedValueOnce(new Error('login unavailable'))

    const wrapper = mountPage()
    await flushPromises()

    expect(wrapper.text()).toContain('10.0.0.8')
    expect(wrapper.find('[data-testid="login-error"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="login-chart"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('drills a source IP into the bounded alert search', async () => {
    const wrapper = mountPage()
    await flushPromises()

    await wrapper.get('[data-testid="profile-alert-10.0.0.8"]').trigger('click')

    expect(mocks.push).toHaveBeenCalledWith({
      path: '/traffic/alerts',
      query: {
        beginTime: '2026-07-11 12:00:00',
        endTime: '2026-07-18 12:00:00',
        sourceIp: '10.0.0.8'
      }
    })
    wrapper.unmount()
  })
})
