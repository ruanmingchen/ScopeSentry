<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  ElAlert,
  ElButton,
  ElFormItem,
  ElInput,
  ElOption,
  ElPagination,
  ElSelect,
  ElTable,
  ElTableColumn
} from 'element-plus'

import { ContentWrap } from '@/components/ContentWrap'
import { useI18n } from '@/hooks/web/useI18n'
import { getTrafficFlowDetail, searchTrafficFlows } from '@/api/traffic/flows'
import type {
  TrafficApplicationProtocol,
  TrafficFlowDetail,
  TrafficFlowListItem,
  TrafficFlowSearchRequest,
  TrafficTransportProtocol
} from '@/api/traffic/types/flows'
import TrafficFlowDetailDrawer from './components/TrafficFlowDetailDrawer.vue'
import TrafficQueryBar from './components/TrafficQueryBar.vue'
import TrafficTimeRangePicker from './components/TrafficTimeRangePicker.vue'
import { useSilentRefresh } from './composables/useSilentRefresh'
import type { RefreshMode } from './composables/useSilentRefresh'
import { formatEndpoint, formatEvidenceValue } from './utils/evidence'
import { normalizeTrafficTimeRange } from './utils/timeWindow'
import type { TrafficTimeRange } from './utils/timeWindow'
import { mergeTransactionPages } from './utils/transactions'

defineOptions({ name: 'TrafficFlows' })

interface FlowFilters {
  timeRange: TrafficTimeRange
  flowId: string
  sourceIp: string
  destinationIp: string
  transportProtocol: TrafficTransportProtocol | ''
  applicationProtocol: TrafficApplicationProtocol | ''
}

const supportedQueryKeys = [
  'beginTime',
  'endTime',
  'flowId',
  'sourceIp',
  'destinationIp',
  'transportProtocol',
  'applicationProtocol'
] as const
const transportProtocols: TrafficTransportProtocol[] = ['TCP', 'UDP', 'ICMP']
const applicationProtocols: TrafficApplicationProtocol[] = [
  'DNS',
  'HTTP',
  'TLS',
  'SMTP',
  'FTP',
  'STUN',
  'SSH'
]
const { t } = useI18n()
const route = useRoute()
const router = useRouter()

const stringQuery = (key: string): string => {
  const value = route.query[key]
  return Array.isArray(value) ? value[0] || '' : value || ''
}

const queryTransport = stringQuery('transportProtocol').toUpperCase()
const queryApplication = stringQuery('applicationProtocol').toUpperCase()
const filters = reactive<FlowFilters>({
  timeRange: normalizeTrafficTimeRange([stringQuery('beginTime'), stringQuery('endTime')]),
  flowId: validFlowId(stringQuery('flowId')),
  sourceIp: stringQuery('sourceIp'),
  destinationIp: stringQuery('destinationIp'),
  transportProtocol: transportProtocols.includes(queryTransport as TrafficTransportProtocol)
    ? (queryTransport as TrafficTransportProtocol)
    : '',
  applicationProtocol: applicationProtocols.includes(queryApplication as TrafficApplicationProtocol)
    ? (queryApplication as TrafficApplicationProtocol)
    : ''
})

if (supportedQueryKeys.some((key) => route.query[key] !== undefined)) {
  void router.replace({ path: '/traffic/flows' })
}

const rows = ref<TrafficFlowListItem[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(50)
const listError = ref(false)
const detailVisible = ref(false)
const detailLoading = ref(false)
const loadingMore = ref(false)
const detail = ref<TrafficFlowDetail | null>(null)
const detailErrorStatus = ref(0)
const currentFlowTime = ref('')

const buildSearchRequest = (): TrafficFlowSearchRequest => ({
  page: page.value,
  pageSize: pageSize.value,
  beginTime: filters.timeRange[0],
  endTime: filters.timeRange[1],
  flowId: filters.flowId.trim() || undefined,
  sourceIp: filters.sourceIp.trim() || undefined,
  destinationIp: filters.destinationIp.trim() || undefined,
  transportProtocol: filters.transportProtocol || undefined,
  applicationProtocol: filters.applicationProtocol || undefined
})

const load = async (mode: RefreshMode): Promise<void> => {
  const feedback: RequestFeedback = mode === 'silent' ? 'silent' : 'default'
  try {
    const response = await searchTrafficFlows(buildSearchRequest(), feedback)
    rows.value = response.data.list
    total.value = response.data.total
    listError.value = false
  } catch {
    listError.value = true
  }
}

const { initialLoading, manualRefreshing, silentRefreshing, refresh } = useSilentRefresh({
  task: load
})

const submitSearch = async () => {
  page.value = 1
  await refresh()
}

const resetSearch = async () => {
  filters.timeRange = normalizeTrafficTimeRange([])
  filters.flowId = ''
  filters.sourceIp = ''
  filters.destinationIp = ''
  filters.transportProtocol = ''
  filters.applicationProtocol = ''
  page.value = 1
  await refresh()
}

const changePage = async (value: number) => {
  page.value = value
  await refresh()
}

const changePageSize = async (value: number) => {
  pageSize.value = value
  page.value = 1
  await refresh()
}

const openDetail = async (row: TrafficFlowListItem) => {
  detailVisible.value = true
  detailLoading.value = true
  detailErrorStatus.value = 0
  detail.value = null
  currentFlowTime.value = toDetailTime(row.occurredAt)
  try {
    const response = await getTrafficFlowDetail(
      row.flowId,
      { flowTime: currentFlowTime.value, txPage: 1, txPageSize: 100 },
      'default'
    )
    detail.value = response.data
  } catch (error) {
    detailErrorStatus.value = responseStatus(error)
  } finally {
    detailLoading.value = false
  }
}

const loadMoreTransactions = async () => {
  if (loadingMore.value || !detail.value || !detail.value.transactionPage.txHasMore) return
  loadingMore.value = true
  detailErrorStatus.value = 0
  const current = detail.value
  try {
    const response = await getTrafficFlowDetail(
      current.flow.flowId,
      {
        flowTime: currentFlowTime.value,
        txPage: current.transactionPage.txPage + 1,
        txPageSize: current.transactionPage.txPageSize
      },
      'default'
    )
    detail.value = {
      flow: response.data.flow,
      transactionPage: mergeTransactionPages(current.transactionPage, response.data.transactionPage)
    }
  } catch (error) {
    detailErrorStatus.value = responseStatus(error)
  } finally {
    loadingMore.value = false
  }
}

function validFlowId(value: string): string {
  if (!value.trim()) return ''
  const parsed = Number(value)
  return Number.isSafeInteger(parsed) && parsed > 0 ? value.trim() : ''
}

function toDetailTime(value: string): string {
  const match = /^(\d{4}-\d{2}-\d{2})T(\d{2}:\d{2}:\d{2})/.exec(value)
  return match ? `${match[1]} ${match[2]}` : value
}

function responseStatus(error: unknown): number {
  const status = (error as { response?: { status?: unknown } })?.response?.status
  return typeof status === 'number' ? status : 0
}
</script>

<template>
  <ContentWrap :title="t('traffic.flows.title')">
    <template #header>
      <div class="traffic-flow-header">
        <span v-if="silentRefreshing" class="traffic-silent-state">{{
          t('traffic.flows.silentRefreshing')
        }}</span>
        <ElButton data-testid="flows-refresh" :loading="manualRefreshing" @click="refresh">
          {{ t('common.refresh') }}
        </ElButton>
      </div>
    </template>

    <ElAlert
      v-if="listError"
      class="traffic-status-message"
      type="warning"
      :closable="false"
      :title="t('traffic.flows.listLoadFailed')"
    />
    <div
      v-if="detailErrorStatus"
      class="traffic-status-message traffic-status-message--danger"
      data-testid="flow-detail-error"
      :data-status="detailErrorStatus"
    >
      {{
        detailErrorStatus === 404
          ? t('traffic.flows.detailNotFound')
          : t('traffic.flows.detailUnavailable')
      }}
    </div>

    <TrafficQueryBar :model="filters" :hint="t('traffic.flows.queryHint')" :advanced-open="true">
      <template #primary>
        <ElFormItem :label="t('traffic.flows.timeRange')">
          <TrafficTimeRangePicker v-model="filters.timeRange" />
        </ElFormItem>
        <ElFormItem :label="t('traffic.flows.flowId')">
          <ElInput v-model="filters.flowId" clearable />
        </ElFormItem>
        <ElFormItem :label="t('traffic.flows.transport')">
          <ElSelect v-model="filters.transportProtocol" clearable>
            <ElOption
              v-for="protocol in transportProtocols"
              :key="protocol"
              :label="protocol"
              :value="protocol"
            />
          </ElSelect>
        </ElFormItem>
        <ElFormItem :label="t('traffic.flows.application')">
          <ElSelect v-model="filters.applicationProtocol" clearable>
            <ElOption
              v-for="protocol in applicationProtocols"
              :key="protocol"
              :label="protocol"
              :value="protocol"
            />
          </ElSelect>
        </ElFormItem>
      </template>
      <template #advanced>
        <ElFormItem :label="t('traffic.flows.sourceIp')">
          <ElInput v-model="filters.sourceIp" clearable />
        </ElFormItem>
        <ElFormItem :label="t('traffic.flows.destinationIp')">
          <ElInput v-model="filters.destinationIp" clearable />
        </ElFormItem>
      </template>
      <template #actions>
        <ElButton data-testid="flows-search" type="primary" @click="submitSearch">
          {{ t('common.query') }}
        </ElButton>
        <ElButton data-testid="flows-reset" @click="resetSearch">
          {{ t('common.reset') }}
        </ElButton>
      </template>
    </TrafficQueryBar>

    <div v-if="initialLoading" data-testid="flows-initial-loading" class="traffic-initial-loading">
      {{ t('traffic.flows.loading') }}
    </div>
    <ElTable v-else :data="rows" stripe @row-click="openDetail">
      <ElTableColumn prop="occurredAt" :label="t('traffic.flows.occurredAt')" min-width="180" />
      <ElTableColumn prop="flowId" :label="t('traffic.flows.flowId')" min-width="160" />
      <ElTableColumn :label="t('traffic.flows.source')" min-width="170">
        <template #default="{ row }">{{ formatEndpoint(row.sourceIp, row.sourcePort) }}</template>
      </ElTableColumn>
      <ElTableColumn :label="t('traffic.flows.destination')" min-width="170">
        <template #default="{ row }">{{
          formatEndpoint(row.destinationIp, row.destinationPort)
        }}</template>
      </ElTableColumn>
      <ElTableColumn prop="transportProtocol" :label="t('traffic.flows.transport')" width="110" />
      <ElTableColumn
        prop="applicationProtocol"
        :label="t('traffic.flows.application')"
        width="120"
      />
      <ElTableColumn prop="packetCount" :label="t('traffic.flows.packetCount')" width="100" />
      <ElTableColumn prop="byteCount" :label="t('traffic.flows.byteCount')" width="110" />
      <ElTableColumn :label="t('traffic.flows.duration')" width="110">
        <template #default="{ row }">{{ formatEvidenceValue(row.duration) }}</template>
      </ElTableColumn>
    </ElTable>

    <ElPagination
      v-model:current-page="page"
      v-model:page-size="pageSize"
      class="traffic-pagination"
      :page-sizes="[20, 50, 100, 200]"
      layout="total, sizes, prev, pager, next, jumper"
      :total="total"
      @current-change="changePage"
      @size-change="changePageSize"
    />
  </ContentWrap>

  <TrafficFlowDetailDrawer
    v-model="detailVisible"
    :detail="detail"
    :loading="detailLoading"
    :loading-more="loadingMore"
    @load-more="loadMoreTransactions"
  />
</template>

<style scoped lang="less">
.traffic-flow-header {
  display: flex;
  flex: 1;
  align-items: center;
  justify-content: flex-end;
  gap: 10px;
}

.traffic-silent-state {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.traffic-status-message {
  margin-bottom: 12px;
}

.traffic-status-message--danger {
  padding: 10px 14px;
  color: var(--el-color-danger);
  background: var(--el-color-danger-light-9);
  border: 1px solid var(--el-color-danger-light-5);
  border-radius: 6px;
}

.traffic-initial-loading {
  display: grid;
  min-height: 260px;
  place-items: center;
  color: var(--el-text-color-secondary);
}

.traffic-pagination {
  justify-content: flex-end;
  margin-top: 16px;
}
</style>
