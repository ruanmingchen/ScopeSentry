<script setup lang="ts">
import { computed } from 'vue'
import { ElAlert, ElDescriptions, ElDescriptionsItem } from 'element-plus'

import type { TrafficEvidence } from '@/api/traffic/types/alerts'
import { formatEvidenceStatus, formatEvidenceValue } from '../utils/evidence'

const props = defineProps<{
  evidence: TrafficEvidence
}>()

const statusText = computed(() => formatEvidenceStatus(props.evidence.status))
const dnsAnswers = computed(() =>
  props.evidence.dns?.answers?.length ? props.evidence.dns.answers.join('\n') : '-'
)
</script>

<template>
  <div class="traffic-evidence-panel">
    <ElAlert data-testid="evidence-status" type="info" :closable="false" :title="statusText" />

    <ElDescriptions class="traffic-evidence-summary" :column="2" border>
      <ElDescriptionsItem label="应用协议">
        <span data-testid="evidence-application">{{
          formatEvidenceValue(evidence.application)
        }}</span>
      </ElDescriptionsItem>
      <ElDescriptionsItem label="证据状态">{{ statusText }}</ElDescriptionsItem>
    </ElDescriptions>

    <section v-if="evidence.http" class="traffic-detail-section" data-testid="http-evidence">
      <h4 class="traffic-section-title">HTTP 证据</h4>
      <ElDescriptions :column="2" border>
        <ElDescriptionsItem label="请求方法">
          <span data-testid="http-method">{{ formatEvidenceValue(evidence.http.method) }}</span>
        </ElDescriptionsItem>
        <ElDescriptionsItem label="主机">{{
          formatEvidenceValue(evidence.http.host)
        }}</ElDescriptionsItem>
        <ElDescriptionsItem label="URI">{{
          formatEvidenceValue(evidence.http.uri)
        }}</ElDescriptionsItem>
        <ElDescriptionsItem label="响应状态">{{
          formatEvidenceValue(evidence.http.statusCode)
        }}</ElDescriptionsItem>
        <ElDescriptionsItem label="用户名">{{
          formatEvidenceValue(evidence.http.username)
        }}</ElDescriptionsItem>
      </ElDescriptions>
      <div class="traffic-evidence-grid">
        <div>
          <div class="traffic-evidence-label">请求头</div>
          <pre>{{ formatEvidenceValue(evidence.http.requestHeaders) }}</pre>
        </div>
        <div>
          <div class="traffic-evidence-label">请求体</div>
          <pre>{{ formatEvidenceValue(evidence.http.requestBody) }}</pre>
        </div>
        <div>
          <div class="traffic-evidence-label">响应头</div>
          <pre>{{ formatEvidenceValue(evidence.http.responseHeaders) }}</pre>
        </div>
        <div>
          <div class="traffic-evidence-label">响应体</div>
          <pre>{{ formatEvidenceValue(evidence.http.responseBody) }}</pre>
        </div>
      </div>
    </section>

    <section v-if="evidence.dns" class="traffic-detail-section" data-testid="dns-evidence">
      <h4 class="traffic-section-title">DNS 证据</h4>
      <ElDescriptions :column="2" border>
        <ElDescriptionsItem label="查询域名">{{
          formatEvidenceValue(evidence.dns.queryDomain)
        }}</ElDescriptionsItem>
        <ElDescriptionsItem label="查询类型">{{
          formatEvidenceValue(evidence.dns.queryType)
        }}</ElDescriptionsItem>
        <ElDescriptionsItem label="响应码">{{
          formatEvidenceValue(evidence.dns.responseCode)
        }}</ElDescriptionsItem>
      </ElDescriptions>
      <div class="traffic-evidence-label">应答记录</div>
      <pre>{{ dnsAnswers }}</pre>
    </section>

    <section v-if="evidence.rawSummary" class="traffic-detail-section">
      <h4 class="traffic-section-title">原始摘要</h4>
      <pre>{{ evidence.rawSummary }}</pre>
    </section>
  </div>
</template>
