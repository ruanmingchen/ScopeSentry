import { defineComponent, h, nextTick } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const mocks = vi.hoisted(() => ({
  detail: vi.fn(),
  query: {} as Record<string, string>,
  replace: vi.fn(),
  search: vi.fn()
}))

vi.mock('vue-router', async () => {
  const actual = await vi.importActual<typeof import('vue-router')>('vue-router')
  return {
    ...actual,
    useRoute: () => ({ query: mocks.query }),
    useRouter: () => ({ replace: mocks.replace })
  }
})

vi.mock('@/hooks/web/useI18n', () => ({
  useI18n: () => ({ t: (key: string) => key })
}))

vi.mock('@/components/ContentWrap', () => ({
  ContentWrap: { template: '<section><slot name="header"></slot><slot></slot></section>' }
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

vi.mock('./components/TrafficFlowDetailDrawer.vue', () => ({
  default: {
    props: ['modelValue', 'detail', 'loading', 'loadingMore'],
    emits: ['loadMore', 'update:modelValue'],
    template:
      '<aside v-if="modelValue" data-testid="flow-drawer">{{ detail?.flow?.flowId || "loading" }}|{{ detail?.transactionPage?.txPage || 0 }}|{{ detail?.transactionPage?.transactions?.length || 0 }}<button data-testid="drawer-load-more" @click="$emit(\'loadMore\')">more</button></aside>'
  }
}))

vi.mock('@/api/traffic/flows', () => ({
  getTrafficFlowDetail: mocks.detail,
  searchTrafficFlows: mocks.search
}))

import Flows from './Flows.vue'
import { asyncRouterMap } from '@/router'
import type {
  TrafficFlowDetail,
  TrafficFlowListItem,
  TrafficTransactionItem
} from '@/api/traffic/types/flows'

const flow: TrafficFlowListItem = {
  id: 100,
  flowId: 60705406544193,
  occurredAt: '2026-07-18T20:00:02+08:00',
  sourceIp: '10.0.0.130',
  sourcePort: 34488,
  destinationIp: '91.189.91.81',
  destinationPort: 80,
  transportProtocol: 'TCP',
  applicationProtocol: 'HTTP',
  packetCount: 24,
  byteCount: 4096,
  upBytes: 1024,
  downBytes: 3072,
  duration: 1250
}

const transaction = (id: number): TrafficTransactionItem => ({
  id,
  transactionId: id,
  occurredAt: `2026-07-18T20:00:0${id}+08:00`,
  application: 'HTTP',
  trafficLogType: 8,
  evidence: { status: 'FOUND', application: 'HTTP' }
})

const detailPage = (
  txPage = 1,
  transactions = [transaction(1), transaction(2)],
  txHasMore = true
): TrafficFlowDetail => ({
  flow,
  transactionPage: {
    txTotal: 3,
    txPage,
    txPageSize: 100,
    txHasMore,
    transactions
  }
})

const pageResponse = (list: TrafficFlowListItem[] = [flow]) => ({
  code: 200,
  data: { total: list.length, list, page: 1, pageSize: 50 },
  message: ''
})

const detailResponse = (data: TrafficFlowDetail = detailPage()) => ({
  code: 200,
  data,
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
        (props.data as TrafficFlowListItem[]).map((row) =>
          h(
            'button',
            { class: 'flow-row', onClick: () => emit('row-click', row) },
            String(row.flowId)
          )
        )
      )
  }
})

const PaginationStub = defineComponent({
  name: 'ElPagination',
  emits: ['current-change'],
  setup:
    (_, { emit }) =>
    () =>
      h('button', { 'data-testid': 'page-two', onClick: () => emit('current-change', 2) }, '2')
})

const mountFlows = () =>
  mount(Flows, {
    global: {
      stubs: {
        ElPagination: PaginationStub,
        ElTable: TableStub,
        ElTableColumn: true
      }
    }
  })

describe('TrafficFlows', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    Object.defineProperty(document, 'hidden', { configurable: true, value: false })
    mocks.query = {}
    mocks.replace.mockReset()
    mocks.search.mockReset().mockResolvedValue(pageResponse())
    mocks.detail.mockReset().mockResolvedValue(detailResponse())
  })

  afterEach(() => {
    vi.restoreAllMocks()
    vi.useRealTimers()
  })

  it('hydrates supported query once and schedules one list refresh', async () => {
    const setTimeoutSpy = vi.spyOn(window, 'setTimeout')
    const pending = deferred<ReturnType<typeof pageResponse>>()
    mocks.query = {
      beginTime: '2026-07-17 00:00:00',
      endTime: '2026-07-18 00:00:00',
      flowId: '60705406544193',
      transportProtocol: 'TCP',
      applicationProtocol: 'HTTP'
    }
    mocks.search.mockReturnValueOnce(pending.promise)

    const wrapper = mountFlows()
    await nextTick()
    expect(wrapper.find('[data-testid="flows-initial-loading"]').exists()).toBe(true)
    expect(mocks.search).toHaveBeenCalledWith(
      expect.objectContaining({
        beginTime: '2026-07-17 00:00:00',
        endTime: '2026-07-18 00:00:00',
        flowId: '60705406544193',
        transportProtocol: 'TCP',
        applicationProtocol: 'HTTP',
        page: 1,
        pageSize: 50
      }),
      'default'
    )
    expect(mocks.replace).toHaveBeenCalledWith({ path: '/traffic/flows' })

    pending.resolve(pageResponse())
    await flushPromises()
    expect(wrapper.text()).toContain('60705406544193')
    expect(setTimeoutSpy.mock.calls.filter(([, delay]) => delay === 60_000)).toHaveLength(1)
    wrapper.unmount()
  })

  it('resets page for search and reset while supporting pagination', async () => {
    const wrapper = mountFlows()
    await flushPromises()

    await wrapper.get('[data-testid="page-two"]').trigger('click')
    await flushPromises()
    expect(mocks.search).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2 }), 'default')

    await wrapper.get('[data-testid="flows-search"]').trigger('click')
    await flushPromises()
    expect(mocks.search).toHaveBeenLastCalledWith(expect.objectContaining({ page: 1 }), 'default')

    await wrapper.get('[data-testid="flows-reset"]').trigger('click')
    await flushPromises()
    expect(mocks.search).toHaveBeenLastCalledWith(
      expect.objectContaining({
        page: 1,
        flowId: undefined,
        sourceIp: undefined,
        transportProtocol: undefined
      }),
      'default'
    )
    wrapper.unmount()
  })

  it('loads detail and merges the next database page with duplicate protection', async () => {
    const wrapper = mountFlows()
    await flushPromises()
    await wrapper.get('.flow-row').trigger('click')
    await flushPromises()

    expect(mocks.detail).toHaveBeenCalledWith(
      60705406544193,
      { flowTime: '2026-07-18 20:00:02', txPage: 1, txPageSize: 100 },
      'default'
    )
    expect(wrapper.get('[data-testid="flow-drawer"]').text()).toContain('60705406544193|1|2')

    const next = deferred<ReturnType<typeof detailResponse>>()
    mocks.detail.mockReturnValueOnce(next.promise)
    await wrapper.get('[data-testid="drawer-load-more"]').trigger('click')
    await wrapper.get('[data-testid="drawer-load-more"]').trigger('click')
    expect(mocks.detail).toHaveBeenCalledTimes(2)
    expect(mocks.detail).toHaveBeenLastCalledWith(
      60705406544193,
      { flowTime: '2026-07-18 20:00:02', txPage: 2, txPageSize: 100 },
      'default'
    )

    next.resolve(detailResponse(detailPage(2, [transaction(2), transaction(3)], false)))
    await flushPromises()
    expect(wrapper.get('[data-testid="flow-drawer"]').text()).toContain('60705406544193|2|3')
    wrapper.unmount()
  })

  it('keeps the open drawer and old list visible during silent list refresh', async () => {
    const wrapper = mountFlows()
    await flushPromises()
    await wrapper.get('.flow-row').trigger('click')
    await flushPromises()

    const silent = deferred<ReturnType<typeof pageResponse>>()
    mocks.search.mockReturnValueOnce(silent.promise)
    await vi.advanceTimersByTimeAsync(60_000)

    expect(mocks.search).toHaveBeenLastCalledWith(expect.any(Object), 'silent')
    expect(wrapper.text()).toContain('60705406544193')
    expect(wrapper.find('[data-testid="flow-drawer"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="flows-initial-loading"]').exists()).toBe(false)

    silent.resolve(pageResponse())
    await flushPromises()
    wrapper.unmount()
  })

  it.each([404, 503])('shows an explicit detail error for HTTP %s', async (status) => {
    mocks.detail.mockRejectedValue({ response: { status } })
    const wrapper = mountFlows()
    await flushPromises()
    await wrapper.get('.flow-row').trigger('click')
    await flushPromises()

    expect(wrapper.get('[data-testid="flow-detail-error"]').attributes('data-status')).toBe(
      String(status)
    )
    wrapper.unmount()
  })

  it('declares the flow route as a cached traffic read page', () => {
    const trafficRoute = asyncRouterMap.find((item) => item.path === '/traffic')
    const flowRoute = trafficRoute?.children?.find((item) => item.name === 'TrafficFlows')

    expect(flowRoute?.meta?.requiredPermissions).toEqual(['traffic:read'])
    expect(flowRoute?.meta?.noCache).toBe(false)
  })
})
