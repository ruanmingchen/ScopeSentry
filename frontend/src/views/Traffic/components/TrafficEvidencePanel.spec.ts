import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import TrafficEvidencePanel from './TrafficEvidencePanel.vue'
import type { TrafficEvidence } from '@/api/traffic/types/alerts'

const forbiddenClaims = ['攻击成功', '已封禁', '五元组', '反查进程']

describe('TrafficEvidencePanel', () => {
  it('renders bounded HTTP evidence and raw summary', () => {
    const evidence: TrafficEvidence = {
      status: 'FOUND',
      application: 'HTTP',
      http: {
        method: 'POST',
        host: 'example.test',
        uri: '/login',
        statusCode: '403',
        requestHeaders: 'Content-Type: application/json',
        requestBody: '{"username":"alice"}',
        responseHeaders: 'Server: example',
        responseBody: 'denied',
        username: 'alice'
      },
      rawSummary: 'transaction 7 matched alert 42'
    }

    const wrapper = mount(TrafficEvidencePanel, { props: { evidence } })
    const text = wrapper.text()

    for (const value of [
      '已关联应用层证据',
      'HTTP',
      'POST',
      'example.test',
      '/login',
      '403',
      'Content-Type: application/json',
      '{"username":"alice"}',
      'Server: example',
      'denied',
      'alice',
      'transaction 7 matched alert 42'
    ]) {
      expect(text).toContain(value)
    }
    for (const claim of forbiddenClaims) expect(text).not.toContain(claim)
  })

  it('renders DNS evidence including answers', () => {
    const evidence: TrafficEvidence = {
      status: 'FOUND_AND_MERGED',
      application: 'DNS',
      dns: {
        queryDomain: 'example.test',
        queryType: 'A',
        responseCode: 'NOERROR',
        answers: ['192.0.2.20', '192.0.2.21']
      }
    }

    const text = mount(TrafficEvidencePanel, { props: { evidence } }).text()
    for (const value of [
      '已关联并合并 DNS 证据',
      'example.test',
      'A',
      'NOERROR',
      '192.0.2.20',
      '192.0.2.21'
    ]) {
      expect(text).toContain(value)
    }
  })

  it('shows placeholders for missing bounded fields', () => {
    const evidence: TrafficEvidence = { status: 'NO_TX_ID', http: {} }
    const wrapper = mount(TrafficEvidencePanel, { props: { evidence } })

    expect(wrapper.get('[data-testid="evidence-application"]').text()).toBe('-')
    expect(wrapper.get('[data-testid="http-method"]').text()).toBe('-')
    expect(wrapper.text()).toContain('告警未提供事务编号')
  })
})
