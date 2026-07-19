<script setup lang="ts">
import { computed } from 'vue'
import {
  ElButton,
  ElDescriptions,
  ElDescriptionsItem,
  ElDrawer,
  ElEmpty,
  ElSkeleton,
  ElTag,
  ElTooltip
} from 'element-plus'

import type { TrafficAlertDetail, TrafficSeverity } from '@/api/traffic/types/alerts'
import { Icon } from '@/components/Icon'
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
  <ElDrawer
    v-model="visible"
    class="traffic-detail-drawer"
    title="告警详情"
    size="760px"
    destroy-on-close
    :show-close="false"
  >
    <template #header="{ close, titleId, titleClass }">
      <div class="traffic-detail-drawer__header-content">
        <h3 :id="titleId" :class="[titleClass, 'traffic-detail-drawer__title']">告警详情</h3>
        <ElTooltip content="关闭告警详情" placement="bottom">
          <button
            class="traffic-detail-drawer__icon-button"
            type="button"
            aria-label="关闭告警详情"
            @click="close"
          >
            <Icon icon="scope.action.close" :size="18" />
          </button>
        </ElTooltip>
      </div>
    </template>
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

<style scoped lang="less">
:global(.traffic-detail-drawer.el-drawer) {
  display: flex;
  flex-direction: column;
  max-width: calc(100vw - var(--tg-space-4));
  overflow: hidden;
  background: var(--tg-surface-raised);
  border-left: 1px solid var(--tg-border-default);
  border-radius: var(--tg-radius-panel) 0 0 var(--tg-radius-panel);
  box-shadow: var(--el-box-shadow-dark);
  transition: transform var(--tg-motion-overlay) ease;
}

:global(.traffic-detail-drawer .el-drawer__header) {
  flex: 0 0 var(--top-tool-height);
  min-height: var(--top-tool-height);
  padding: 0 var(--tg-space-4);
  margin: 0;
  border-bottom: 1px solid var(--tg-divider);
}

:global(.traffic-detail-drawer .el-drawer__body) {
  flex: 1 1 auto;
  min-height: 0;
  padding: var(--tg-space-4);
  overflow: auto;
}

.traffic-detail-drawer {
  &__header-content {
    display: flex;
    align-items: center;
    justify-content: space-between;
    width: 100%;
    height: 100%;
  }

  &__title {
    margin: 0;
    font-size: 16px;
    font-weight: 600;
    line-height: 24px;
    color: var(--tg-text-primary);
  }

  &__icon-button {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: var(--tg-control-height);
    height: var(--tg-control-height);
    padding: 0;
    color: var(--tg-text-secondary);
    cursor: pointer;
    background: transparent;
    border: 0;
    border-radius: var(--tg-radius-control);
    transition:
      color var(--tg-motion-fast) ease,
      background-color var(--tg-motion-fast) ease;

    &:hover {
      color: var(--tg-brand-primary);
      background: var(--tg-brand-subtle);
    }

    &:focus-visible {
      outline: 2px solid var(--tg-brand-primary);
      outline-offset: 1px;
    }
  }
}

@media (width <= 767px) {
  :global(.traffic-detail-drawer.el-drawer) {
    width: calc(100vw - var(--tg-space-2)) !important;
    max-width: calc(100vw - var(--tg-space-2));
  }
}
</style>
