import { defineComponent, h } from 'vue'
import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import TrafficFlowDetailDrawer from './TrafficFlowDetailDrawer.vue'
import type { TrafficFlowDetail } from '@/api/traffic/types/flows'

const DrawerStub = defineComponent({
  name: 'ElDrawer',
  props: { modelValue: Boolean },
  emits: ['update:modelValue'],
  setup:
    (_, { slots }) =>
    () =>
      h('section', slots.default?.())
})

const detail: TrafficFlowDetail = {
  flow: {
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
  },
  transactionPage: {
    txTotal: 3,
    txPage: 1,
    txPageSize: 2,
    txHasMore: true,
    transactions: [
      {
        id: 123481,
        transactionId: 1,
        occurredAt: '2026-07-18T20:00:02+08:00',
        application: 'HTTP',
        trafficLogType: 8,
        evidence: {
          status: 'FOUND',
          application: 'HTTP',
          http: { method: 'GET', host: 'example.test', uri: '/' }
        }
      },
      {
        id: 123482,
        transactionId: 2,
        occurredAt: '2026-07-18T20:00:03+08:00',
        application: 'DNS',
        trafficLogType: 6,
        evidence: {
          status: 'FOUND_AND_MERGED',
          application: 'DNS',
          dns: { queryDomain: 'dns.example.test', answers: ['192.0.2.20'] }
        }
      },
      {
        id: 123483,
        transactionId: 3,
        occurredAt: '2026-07-18T20:00:04+08:00',
        application: 'TYPE-46',
        trafficLogType: 46,
        evidence: { status: 'FOUND', application: 'TYPE-46', rawSummary: 'bounded summary' }
      }
    ]
  }
}

const mountDrawer = (value: TrafficFlowDetail = detail, loadingMore = false) =>
  mount(TrafficFlowDetailDrawer, {
    props: { modelValue: true, detail: value, loading: false, loadingMore },
    global: { stubs: { ElDrawer: DrawerStub } }
  })

describe('TrafficFlowDetailDrawer', () => {
  it('renders flow counters and HTTP, DNS and generic transaction evidence', () => {
    const text = mountDrawer().text()

    for (const value of [
      '60705406544193',
      '10.0.0.130:34488',
      '91.189.91.81:80',
      'TCP',
      'HTTP',
      '24',
      '4096',
      '1024',
      '3072',
      '1250',
      '事务 1',
      '事务 2',
      '事务 3',
      'example.test',
      'dns.example.test',
      '192.0.2.20',
      'bounded summary'
    ]) {
      expect(text).toContain(value)
    }
    for (const forbidden of ['设备厂商', '设备 IP', 'PCAP', 'ruleId']) {
      expect(text).not.toContain(forbidden)
    }
  })

  it('shows an explicit empty transaction state', () => {
    const empty: TrafficFlowDetail = {
      ...detail,
      transactionPage: {
        txTotal: 0,
        txPage: 1,
        txPageSize: 100,
        txHasMore: false,
        transactions: []
      }
    }

    expect(mountDrawer(empty).text()).toContain('当前流未找到应用层事务')
  })

  it('emits load more once and reflects its loading state', async () => {
    const loadingWrapper = mountDrawer(detail, true)
    expect(
      loadingWrapper.get('[data-testid="load-more-transactions"]').attributes('data-loading')
    ).toBe('true')

    const wrapper = mountDrawer(detail, false)
    await wrapper.get('[data-testid="load-more-transactions"]').trigger('click')
    expect(wrapper.emitted('loadMore')).toHaveLength(1)
  })

  it('emits a close update from drawer v-model', async () => {
    const wrapper = mountDrawer()

    wrapper.getComponent(DrawerStub).vm.$emit('update:modelValue', false)
    await wrapper.vm.$nextTick()

    expect(wrapper.emitted('update:modelValue')).toEqual([[false]])
  })
})
