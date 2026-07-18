<script setup lang="ts">
import { computed } from 'vue'
import {
  ElButton,
  ElDescriptions,
  ElDescriptionsItem,
  ElDrawer,
  ElEmpty,
  ElSkeleton,
  ElTag
} from 'element-plus'

import type { TrafficAlertDetail, TrafficSeverity } from '@/api/traffic/types/alerts'
import { formatEndpoint, formatEvidenceValue } from '../utils/evidence'
import TrafficEvidencePanel from './TrafficEvidencePanel.vue'

const props = defineProps<{
  modelValue: boolean
  detail: TrafficAlertDetail | null
  loading: boolean
}>()

const emit = defineEmits<{
  (event: 'update:modelValue', value: boolean): void
  (event: 'viewFlow'): void
}>()

const visible = computed({
  get: () => props.modelValue,
  set: (value: boolean) => emit('update:modelValue', value)
})

const severityType = (severity: TrafficSeverity): 'danger' | 'warning' | 'info' => {
  if (severity === 'critical' || severity === 'high') return 'danger'
  if (severity === 'medium') return 'warning'
  return 'info'
}
</script>

<template>
  <ElDrawer v-model="visible" title="告警详情" size="760px" destroy-on-close>
    <ElSkeleton :loading="loading" animated :rows="8">
      <div v-if="detail" class="traffic-alert-detail">
        <section class="traffic-detail-section">
          <h4 class="traffic-section-title">基本信息</h4>
          <ElDescriptions :column="2" border>
            <ElDescriptionsItem label="告警 ID">{{ detail.alert.id }}</ElDescriptionsItem>
            <ElDescriptionsItem label="发生时间">{{ detail.alert.occurredAt }}</ElDescriptionsItem>
            <ElDescriptionsItem label="告警名称">{{ detail.alert.title }}</ElDescriptionsItem>
            <ElDescriptionsItem label="等级">
              <ElTag :type="severityType(detail.alert.severity)">{{ detail.alert.severity }}</ElTag>
            </ElDescriptionsItem>
            <ElDescriptionsItem label="威胁类型">{{
              formatEvidenceValue(detail.alert.threatType)
            }}</ElDescriptionsItem>
            <ElDescriptionsItem label="SID">{{ detail.alert.sid }}</ElDescriptionsItem>
            <ElDescriptionsItem label="流编号">{{
              formatEvidenceValue(detail.flowId)
            }}</ElDescriptionsItem>
            <ElDescriptionsItem label="事务编号">{{
              formatEvidenceValue(detail.transactionId)
            }}</ElDescriptionsItem>
            <ElDescriptionsItem label="摘要" :span="2">{{
              detail.alert.summary
            }}</ElDescriptionsItem>
          </ElDescriptions>
        </section>

        <section class="traffic-detail-section">
          <h4 class="traffic-section-title">网络上下文</h4>
          <ElDescriptions :column="2" border>
            <ElDescriptionsItem label="来源">{{
              formatEndpoint(detail.alert.sourceIp, detail.alert.sourcePort)
            }}</ElDescriptionsItem>
            <ElDescriptionsItem label="目的">{{
              formatEndpoint(detail.alert.destinationIp, detail.alert.destinationPort)
            }}</ElDescriptionsItem>
            <ElDescriptionsItem label="IP 协议">{{
              formatEvidenceValue(detail.alert.protocol)
            }}</ElDescriptionsItem>
            <ElDescriptionsItem label="应用协议">{{
              formatEvidenceValue(detail.alert.application)
            }}</ElDescriptionsItem>
          </ElDescriptions>
        </section>

        <section v-if="detail.flow" class="traffic-detail-section">
          <h4 class="traffic-section-title">流量统计</h4>
          <ElDescriptions :column="2" border>
            <ElDescriptionsItem label="流编号">{{ detail.flow.flowId }}</ElDescriptionsItem>
            <ElDescriptionsItem label="发生时间">{{ detail.flow.occurredAt }}</ElDescriptionsItem>
            <ElDescriptionsItem label="协议">{{
              formatEvidenceValue(detail.flow.protocol)
            }}</ElDescriptionsItem>
            <ElDescriptionsItem label="应用">{{
              formatEvidenceValue(detail.flow.application)
            }}</ElDescriptionsItem>
            <ElDescriptionsItem label="报文数">{{
              formatEvidenceValue(detail.flow.packetCount)
            }}</ElDescriptionsItem>
            <ElDescriptionsItem label="总字节">{{
              formatEvidenceValue(detail.flow.byteCount)
            }}</ElDescriptionsItem>
            <ElDescriptionsItem label="上行字节">{{
              formatEvidenceValue(detail.flow.upBytes)
            }}</ElDescriptionsItem>
            <ElDescriptionsItem label="下行字节">{{
              formatEvidenceValue(detail.flow.downBytes)
            }}</ElDescriptionsItem>
            <ElDescriptionsItem label="持续时间">{{
              formatEvidenceValue(detail.flow.duration)
            }}</ElDescriptionsItem>
          </ElDescriptions>
        </section>

        <div v-if="detail.flowId" class="traffic-detail-actions">
          <ElButton data-testid="view-flow" type="primary" @click="emit('viewFlow')">
            查看流量
          </ElButton>
        </div>

        <section class="traffic-detail-section">
          <h4 class="traffic-section-title">证据</h4>
          <TrafficEvidencePanel :evidence="detail.evidence" />
        </section>

        <section class="traffic-detail-section">
          <h4 class="traffic-section-title">规则内容</h4>
          <pre>{{ formatEvidenceValue(detail.ruleContent) }}</pre>
        </section>

        <section class="traffic-detail-section">
          <h4 class="traffic-section-title">载荷</h4>
          <pre>{{ formatEvidenceValue(detail.payload) }}</pre>
        </section>
      </div>
      <ElEmpty v-else-if="!loading" description="暂无告警详情" />
    </ElSkeleton>
  </ElDrawer>
</template>
