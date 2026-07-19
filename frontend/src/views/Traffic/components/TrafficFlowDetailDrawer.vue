<script setup lang="ts">
import { computed } from 'vue'
import {
  ElAlert,
  ElButton,
  ElDescriptions,
  ElDescriptionsItem,
  ElDrawer,
  ElEmpty,
  ElSkeleton,
  ElTag,
  ElTooltip
} from 'element-plus'

import type { TrafficFlowDetail } from '@/api/traffic/types/flows'
import { Icon } from '@/components/Icon'
import { formatEndpoint, formatEvidenceValue } from '../utils/evidence'
import TrafficEvidencePanel from './TrafficEvidencePanel.vue'

const props = defineProps<{
  modelValue: boolean
  detail: TrafficFlowDetail | null
  loading: boolean
  loadingMore: boolean
}>()

const emit = defineEmits<{
  (event: 'update:modelValue', value: boolean): void
  (event: 'loadMore'): void
}>()

const visible = computed({
  get: () => props.modelValue,
  set: (value: boolean) => emit('update:modelValue', value)
})

const transactionSummary = computed(() => {
  const transactionPage = props.detail?.transactionPage
  if (!transactionPage || transactionPage.txTotal === 0) return '当前流未找到应用层事务'
  if (transactionPage.txHasMore) {
    return `共 ${transactionPage.txTotal} 条事务，当前已展示 ${transactionPage.transactions.length} 条`
  }
  return `共 ${transactionPage.txTotal} 条事务，已展示 ${transactionPage.transactions.length} 条`
})
</script>

<template>
  <ElDrawer
    v-model="visible"
    class="traffic-detail-drawer"
    title="流量详情"
    size="760px"
    destroy-on-close
    :show-close="false"
  >
    <template #header="{ close, titleId, titleClass }">
      <div class="traffic-detail-drawer__header-content">
        <h3 :id="titleId" :class="[titleClass, 'traffic-detail-drawer__title']">流量详情</h3>
        <ElTooltip content="关闭流量详情" placement="bottom">
          <button
            class="traffic-detail-drawer__icon-button"
            type="button"
            aria-label="关闭流量详情"
            @click="close"
          >
            <Icon icon="scope.action.close" :size="18" />
          </button>
        </ElTooltip>
      </div>
    </template>
    <ElSkeleton :loading="loading" animated :rows="8">
      <div v-if="detail" class="traffic-flow-detail">
        <section class="traffic-detail-section">
          <h4 class="traffic-section-title">流量信息</h4>
          <ElDescriptions :column="2" border>
            <ElDescriptionsItem label="记录 ID">{{ detail.flow.id }}</ElDescriptionsItem>
            <ElDescriptionsItem label="流编号">{{ detail.flow.flowId }}</ElDescriptionsItem>
            <ElDescriptionsItem label="发生时间">{{ detail.flow.occurredAt }}</ElDescriptionsItem>
            <ElDescriptionsItem label="传输协议">{{
              formatEvidenceValue(detail.flow.transportProtocol)
            }}</ElDescriptionsItem>
            <ElDescriptionsItem label="来源">{{
              formatEndpoint(detail.flow.sourceIp, detail.flow.sourcePort)
            }}</ElDescriptionsItem>
            <ElDescriptionsItem label="目的">{{
              formatEndpoint(detail.flow.destinationIp, detail.flow.destinationPort)
            }}</ElDescriptionsItem>
            <ElDescriptionsItem label="应用协议">{{
              formatEvidenceValue(detail.flow.applicationProtocol)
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

        <ElAlert type="info" :closable="false" :title="transactionSummary" />

        <section class="traffic-detail-section">
          <h4 class="traffic-section-title">应用层事务</h4>
          <ElEmpty
            v-if="detail.transactionPage.transactions.length === 0"
            description="当前流未找到应用层事务"
          />
          <article
            v-for="transaction in detail.transactionPage.transactions"
            v-else
            :key="transaction.id"
            class="traffic-transaction-card"
          >
            <div class="traffic-transaction-header">
              <strong>事务 {{ transaction.transactionId }}</strong>
              <ElTag size="small">{{ formatEvidenceValue(transaction.application) }}</ElTag>
            </div>
            <ElDescriptions :column="2" border>
              <ElDescriptionsItem label="记录 ID">{{ transaction.id }}</ElDescriptionsItem>
              <ElDescriptionsItem label="发生时间">{{ transaction.occurredAt }}</ElDescriptionsItem>
              <ElDescriptionsItem label="事务编号">{{
                transaction.transactionId
              }}</ElDescriptionsItem>
              <ElDescriptionsItem label="日志类型">{{
                transaction.trafficLogType
              }}</ElDescriptionsItem>
            </ElDescriptions>
            <TrafficEvidencePanel :evidence="transaction.evidence" />
          </article>
        </section>

        <div v-if="detail.transactionPage.txHasMore" class="traffic-load-more-row">
          <ElButton
            data-testid="load-more-transactions"
            :data-loading="loadingMore"
            :loading="loadingMore"
            @click="emit('loadMore')"
          >
            加载更多事务
          </ElButton>
        </div>
      </div>
      <ElEmpty v-else-if="!loading" description="暂无流量详情" />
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

.traffic-flow-detail {
  display: grid;
  gap: var(--tg-space-4);
}

.traffic-transaction-card {
  display: grid;
  gap: var(--tg-space-3);
  padding: var(--tg-space-3);
  border: 1px solid var(--tg-border-default);
  border-radius: var(--tg-radius-panel);
}

.traffic-transaction-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tg-space-3);
}

.traffic-load-more-row {
  display: flex;
  justify-content: center;
}

@media (width <= 767px) {
  :global(.traffic-detail-drawer.el-drawer) {
    width: calc(100vw - var(--tg-space-2)) !important;
    max-width: calc(100vw - var(--tg-space-2));
  }
}
</style>
