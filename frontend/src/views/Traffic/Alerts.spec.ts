import { defineComponent, h, nextTick } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const mocks = vi.hoisted(() => ({
  detail: vi.fn(),
  push: vi.fn(),
  query: {} as Record<string, string>,
  replace: vi.fn(),
  search: vi.fn(),
  status: vi.fn()
}))

vi.mock('vue-router', async () => {
  const actual = await vi.importActual<typeof import('vue-router')>('vue-router')
  return {
    ...actual,
    useRoute: () => ({ query: mocks.query }),
    useRouter: () => ({ push: mocks.push, replace: mocks.replace })
  }
})

vi.mock('@/hooks/web/useI18n', () => ({
  useI18n: () => ({ t: (key: string) => key })
}))

vi.mock('@/components/ContentWrap', () => ({
  ContentWrap: {
    template: '<section><slot name="header"></slot><slot></slot></section>'
  }
}))

vi.mock('./components/TrafficQueryBar.vue', () => ({
  default: {
    template:
      '<section><slot name="primary"></slot><slot name="advanced"></slot><slot name="actions"></slot></section>'
  }
}))

vi.mock('./components/TrafficTimeRangePicker.vue', () => ({
  default: { props: ['modelValue'], template: '<div data-testid="time-range"></div>' }
}))

vi.mock('./components/TrafficAlertDetailDrawer.vue', () => ({
  default: {
    props: ['modelValue', 'detail', 'loading'],
    emits: ['viewFlow'],
    template:
      '<aside v-if="modelValue" data-testid="detail-drawer">{{ detail?.alert?.title || "loading" }}<button v-if="detail?.flowId" data-testid="view-flow" @click="$emit(\'viewFlow\')">查看流量</button></aside>'
  }
}))

vi.mock('@/api/traffic/alerts', () => ({
  getTrafficAlertDetail: mocks.detail,
  getTrafficSourceStatus: mocks.status,
  searchTrafficAlerts: mocks.search
}))

import Alerts from './Alerts.vue'
import { asyncRouterMap } from '@/router'
import { filterRoutesByPermissions, requiredPermissionsForPath } from '@/utils/routePermission'
import type { TrafficAlertListItem } from '@/api/traffic/types/alerts'

const alertRow: TrafficAlertListItem = {
  id: 42,
  occurredAt: '2026-07-18T10:30:45+08:00',
  sid: 2100498,
  severity: 'high',
  title: 'Example alert',
  summary: 'bounded summary',
  sourceIp: '192.0.2.10',
  sourcePort: 51515,
  destinationIp: '198.51.100.20',
  destinationPort: 443,
  protocol: 6,
  application: 'HTTP'
}

const pageResponse = (list: TrafficAlertListItem[] = [alertRow]) => ({
  code: 200,
  data: { total: list.length, list, page: 1, pageSize: 50 },
  message: ''
})

const statusResponse = (available = true) => ({
  code: 200,
  data: {
    available,
    reasonCode: available ? undefined : 'SCHEMA_INCOMPATIBLE',
    checkedAt: '2026-07-18T10:31:00+08:00'
  },
  message: ''
})

const deferred = <T>() => {
  let resolve!: (value: T) => void
  const promise = new Promise<T>((done) => {
    resolve = done
  })
  return { promise, resolve }
}

const TableStub = defineComponent({
  name: 'ElTable',
  props: { data: { type: Array, default: () => [] } },
  emits: ['row-click'],
  setup(props, { emit }) {
    return () =>
      h(
        'div',
        { 'data-testid': 'alert-rows' },
        (props.data as TrafficAlertListItem[]).map((row) =>
          h('button', { class: 'alert-row', onClick: () => emit('row-click', row) }, row.title)
        )
      )
  }
})

const PaginationStub = defineComponent({
  name: 'ElPagination',
  emits: ['current-change', 'size-change'],
  setup:
    (_, { emit }) =>
    () =>
      h('button', { 'data-testid': 'page-two', onClick: () => emit('current-change', 2) }, '2')
})

const mountAlerts = () =>
  mount(Alerts, {
    global: {
      stubs: {
        ElPagination: PaginationStub,
        ElTable: TableStub,
        ElTableColumn: true
      }
    }
  })

describe('TrafficAlerts', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    Object.defineProperty(document, 'hidden', { configurable: true, value: false })
    mocks.query = {}
    mocks.push.mockReset()
    mocks.replace.mockReset()
    mocks.search.mockReset().mockResolvedValue(pageResponse())
    mocks.status.mockReset().mockResolvedValue(statusResponse())
    mocks.detail.mockReset().mockResolvedValue({
      code: 200,
      data: {
        alert: alertRow,
        evidence: { status: 'FOUND', application: 'HTTP' }
      },
      message: ''
    })
  })

  afterEach(() => {
    vi.restoreAllMocks()
    vi.useRealTimers()
  })

  it('loads once with supported drill-down query and canonicalizes the URL', async () => {
    const setTimeoutSpy = vi.spyOn(window, 'setTimeout')
    const searchRequest = deferred<ReturnType<typeof pageResponse>>()
    const sourceStatus = deferred<ReturnType<typeof statusResponse>>()
    mocks.query = {
      beginTime: '2026-07-17 00:00:00',
      endTime: '2026-07-18 00:00:00',
      severity: 'high',
      sourceIp: '192.0.2.10'
    }
    mocks.search.mockReturnValueOnce(searchRequest.promise)
    mocks.status.mockReturnValueOnce(sourceStatus.promise)

    const wrapper = mountAlerts()
    await nextTick()

    expect(wrapper.find('[data-testid="alerts-initial-loading"]').exists()).toBe(true)
    expect(mocks.search).toHaveBeenCalledWith(
      expect.objectContaining({
        beginTime: '2026-07-17 00:00:00',
        endTime: '2026-07-18 00:00:00',
        page: 1,
        pageSize: 50,
        severity: 'high',
        sourceIp: '192.0.2.10'
      }),
      'default'
    )
    expect(mocks.replace).toHaveBeenCalledTimes(1)
    expect(mocks.replace).toHaveBeenCalledWith({ path: '/traffic/alerts' })

    searchRequest.resolve(pageResponse())
    sourceStatus.resolve(statusResponse())
    await flushPromises()

    expect(wrapper.find('[data-testid="alerts-initial-loading"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('Example alert')
    expect(setTimeoutSpy.mock.calls.filter(([, delay]) => delay === 60_000)).toHaveLength(1)
    wrapper.unmount()
  })

  it('resets page for a new query and loads the selected page', async () => {
    const wrapper = mountAlerts()
    await flushPromises()

    await wrapper.get('[data-testid="page-two"]').trigger('click')
    await flushPromises()
    expect(mocks.search).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2 }), 'default')

    await wrapper.get('[data-testid="alerts-search"]').trigger('click')
    await flushPromises()
    expect(mocks.search).toHaveBeenLastCalledWith(expect.objectContaining({ page: 1 }), 'default')

    await wrapper.get('[data-testid="alerts-reset"]').trigger('click')
    await flushPromises()
    expect(mocks.search).toHaveBeenLastCalledWith(
      expect.objectContaining({ page: 1, severity: undefined, sourceIp: undefined }),
      'default'
    )
    wrapper.unmount()
  })

  it('shows source degradation and loads row detail with backend local time', async () => {
    mocks.status.mockResolvedValue(statusResponse(false))
    const wrapper = mountAlerts()
    await flushPromises()

    expect(wrapper.get('[data-testid="traffic-unavailable"]').text()).toContain(
      'SCHEMA_INCOMPATIBLE'
    )
    await wrapper.get('.alert-row').trigger('click')
    await flushPromises()

    expect(mocks.detail).toHaveBeenCalledWith(42, '2026-07-18 10:30:45', 'default')
    expect(wrapper.get('[data-testid="detail-drawer"]').text()).toContain('Example alert')
    wrapper.unmount()
  })

  it('uses default feedback manually and silent feedback on the timer without hiding rows', async () => {
    const wrapper = mountAlerts()
    await flushPromises()

    await wrapper.get('[data-testid="alerts-refresh"]').trigger('click')
    await flushPromises()
    expect(mocks.search).toHaveBeenLastCalledWith(expect.any(Object), 'default')
    expect(mocks.status).toHaveBeenLastCalledWith('default')

    const silentSearch = deferred<ReturnType<typeof pageResponse>>()
    mocks.search.mockReturnValueOnce(silentSearch.promise)
    await vi.advanceTimersByTimeAsync(60_000)

    expect(mocks.search).toHaveBeenLastCalledWith(expect.any(Object), 'silent')
    expect(mocks.status).toHaveBeenLastCalledWith('silent')
    expect(wrapper.text()).toContain('Example alert')
    expect(wrapper.find('[data-testid="alerts-initial-loading"]').exists()).toBe(false)

    silentSearch.resolve(pageResponse([{ ...alertRow, title: 'Updated alert' }]))
    await flushPromises()
    expect(wrapper.text()).toContain('Updated alert')
    wrapper.unmount()
  })

  it('declares the real route permission so users without traffic read are filtered out', () => {
    const route = asyncRouterMap.find((item) => item.path === '/traffic')
    const alertsRoute = route?.children?.find((item) => item.name === 'TrafficAlerts')

    expect(alertsRoute?.meta?.requiredPermissions).toEqual(['traffic:read'])
    expect(alertsRoute?.meta?.noCache).toBe(false)
    expect(requiredPermissionsForPath(asyncRouterMap, '/traffic/alerts')).toEqual(['traffic:read'])
    expect(
      filterRoutesByPermissions(asyncRouterMap, []).some((item) => item.path === '/traffic')
    ).toBe(false)
  })

  it('drills into a bounded flow window only when detail has a flow id', async () => {
    mocks.detail.mockResolvedValue({
      code: 200,
      data: {
        alert: alertRow,
        flowId: 60705406544193,
        evidence: { status: 'FOUND', application: 'HTTP' }
      },
      message: ''
    })
    const wrapper = mountAlerts()
    await flushPromises()
    await wrapper.get('.alert-row').trigger('click')
    await flushPromises()
    await wrapper.get('[data-testid="view-flow"]').trigger('click')

    expect(mocks.push).toHaveBeenCalledWith({
      path: '/traffic/flows',
      query: {
        flowId: '60705406544193',
        beginTime: '2026-07-18 09:30:45',
        endTime: '2026-07-18 11:30:45'
      }
    })
    wrapper.unmount()
  })

  it('does not expose flow drill-down when detail has no flow id', async () => {
    const wrapper = mountAlerts()
    await flushPromises()
    await wrapper.get('.alert-row').trigger('click')
    await flushPromises()

    expect(wrapper.find('[data-testid="view-flow"]').exists()).toBe(false)
    wrapper.unmount()
  })
})
