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
  ElTag
} from 'element-plus'

import type { TrafficFlowDetail } from '@/api/traffic/types/flows'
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
  <ElDrawer v-model="visible" title="流量详情" size="760px" destroy-on-close>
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
.traffic-flow-detail {
  display: grid;
  gap: 18px;
}

.traffic-transaction-card {
  display: grid;
  gap: 12px;
  padding: 14px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 8px;
}

.traffic-transaction-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.traffic-load-more-row {
  display: flex;
  justify-content: center;
}
</style>
