import { defineComponent, h } from 'vue'
import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import TrafficAlertDetailDrawer from './TrafficAlertDetailDrawer.vue'
import type { TrafficAlertDetail } from '@/api/traffic/types/alerts'

const DrawerStub = defineComponent({
  name: 'ElDrawer',
  props: { modelValue: Boolean },
  emits: ['update:modelValue'],
  setup:
    (_, { slots }) =>
    () =>
      h('section', { 'data-testid': 'drawer' }, slots.default?.())
})

const detail: TrafficAlertDetail = {
  alert: {
    id: 42,
    occurredAt: '2026-07-18T10:30:45+08:00',
    sid: 2100498,
    severity: 'high',
    title: 'Example web alert',
    summary: 'A bounded alert summary',
    threatType: 'web_attack',
    sourceIp: '192.0.2.10',
    sourcePort: 51515,
    destinationIp: '198.51.100.20',
    destinationPort: 443,
    protocol: 6,
    application: 'HTTP'
  },
  flowId: 88,
  transactionId: 7,
  ruleContent: 'alert http any any -> any any (sid:2100498;)',
  payload: 'GET / HTTP/1.1',
  flow: {
    flowId: 88,
    occurredAt: '2026-07-18T10:30:45+08:00',
    packetCount: 12,
    byteCount: 2048,
    upBytes: 512,
    downBytes: 1536,
    duration: 900,
    protocol: 'TCP',
    application: 'HTTP'
  },
  evidence: {
    status: 'FOUND',
    application: 'HTTP',
    http: { method: 'GET', host: 'example.test', uri: '/' }
  }
}

describe('TrafficAlertDetailDrawer', () => {
  it('renders current backend detail fields without unsupported claims', () => {
    const wrapper = mount(TrafficAlertDetailDrawer, {
      props: { modelValue: true, detail, loading: false },
      global: { stubs: { ElDrawer: DrawerStub } }
    })
    const text = wrapper.text()

    for (const value of [
      '42',
      'Example web alert',
      'A bounded alert summary',
      '192.0.2.10:51515',
      '198.51.100.20:443',
      '2100498',
      '88',
      '2048',
      'alert http any any -> any any (sid:2100498;)',
      'GET / HTTP/1.1',
      'example.test'
    ]) {
      expect(text).toContain(value)
    }
    for (const claim of ['攻击成功', '已封禁', '五元组', '反查进程']) {
      expect(text).not.toContain(claim)
    }
  })

  it('emits a close update from the drawer v-model', async () => {
    const wrapper = mount(TrafficAlertDetailDrawer, {
      props: { modelValue: true, detail: null, loading: true },
      global: { stubs: { ElDrawer: DrawerStub } }
    })

    wrapper.getComponent(DrawerStub).vm.$emit('update:modelValue', false)
    await wrapper.vm.$nextTick()

    expect(wrapper.emitted('update:modelValue')).toEqual([[false]])
  })

  it('emits viewFlow only when the detail has a flow id', async () => {
    const wrapper = mount(TrafficAlertDetailDrawer, {
      props: { modelValue: true, detail, loading: false },
      global: { stubs: { ElDrawer: DrawerStub } }
    })

    await wrapper.get('[data-testid="view-flow"]').trigger('click')
    expect(wrapper.emitted('viewFlow')).toHaveLength(1)

    await wrapper.setProps({ detail: { ...detail, flowId: undefined } })
    expect(wrapper.find('[data-testid="view-flow"]').exists()).toBe(false)
  })
})
