<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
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
  ElTableColumn,
  ElTag
} from 'element-plus'

import { ContentWrap } from '@/components/ContentWrap'
import { useI18n } from '@/hooks/web/useI18n'
import {
  getTrafficAlertDetail,
  getTrafficSourceStatus,
  searchTrafficAlerts
} from '@/api/traffic/alerts'
import type {
  TrafficAlertDetail,
  TrafficAlertListItem,
  TrafficAlertSearchRequest,
  TrafficSeverity,
  TrafficSourceStatus
} from '@/api/traffic/types/alerts'
import TrafficAlertDetailDrawer from './components/TrafficAlertDetailDrawer.vue'
import TrafficQueryBar from './components/TrafficQueryBar.vue'
import TrafficTimeRangePicker from './components/TrafficTimeRangePicker.vue'
import { useSilentRefresh } from './composables/useSilentRefresh'
import type { RefreshMode } from './composables/useSilentRefresh'
import { formatEndpoint, formatEvidenceValue } from './utils/evidence'
import { normalizeTrafficTimeRange } from './utils/timeWindow'
import type { TrafficTimeRange } from './utils/timeWindow'

defineOptions({ name: 'TrafficAlerts' })

interface AlertFilters {
  timeRange: TrafficTimeRange
  severity: TrafficSeverity | ''
  sourceIp: string
  destinationIp: string
  sid: string
  keyword: string
}

const supportedQueryKeys = [
  'beginTime',
  'endTime',
  'severity',
  'sourceIp',
  'destinationIp',
  'sid',
  'keyword'
] as const
const severities: TrafficSeverity[] = ['critical', 'high', 'medium', 'low']
const { t } = useI18n()
const route = useRoute()
const router = useRouter()

const stringQuery = (key: string): string => {
  const value = route.query[key]
  return Array.isArray(value) ? value[0] || '' : value || ''
}

const initialSeverity = stringQuery('severity')
const initialSid = Number(stringQuery('sid'))
const filters = reactive<AlertFilters>({
  timeRange: normalizeTrafficTimeRange([stringQuery('beginTime'), stringQuery('endTime')]),
  severity: severities.includes(initialSeverity as TrafficSeverity)
    ? (initialSeverity as TrafficSeverity)
    : '',
  sourceIp: stringQuery('sourceIp'),
  destinationIp: stringQuery('destinationIp'),
  sid: Number.isSafeInteger(initialSid) && initialSid > 0 ? String(initialSid) : '',
  keyword: stringQuery('keyword')
})

if (supportedQueryKeys.some((key) => route.query[key] !== undefined)) {
  void router.replace({ path: '/traffic/alerts' })
}

const rows = ref<TrafficAlertListItem[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(50)
const sourceStatus = ref<TrafficSourceStatus | null>(null)
const alertError = ref(false)
const statusError = ref(false)
const detailVisible = ref(false)
const detailLoading = ref(false)
const detail = ref<TrafficAlertDetail | null>(null)

const buildSearchRequest = (): TrafficAlertSearchRequest => ({
  page: page.value,
  pageSize: pageSize.value,
  beginTime: filters.timeRange[0],
  endTime: filters.timeRange[1],
  sourceIp: filters.sourceIp.trim() || undefined,
  destinationIp: filters.destinationIp.trim() || undefined,
  severity: filters.severity || undefined,
  sid: parseSid(filters.sid),
  keyword: filters.keyword.trim() || undefined
})

const load = async (mode: RefreshMode): Promise<void> => {
  const feedback: RequestFeedback = mode === 'silent' ? 'silent' : 'default'
  const [alertsResult, statusResult] = await Promise.allSettled([
    searchTrafficAlerts(buildSearchRequest(), feedback),
    getTrafficSourceStatus(feedback)
  ])

  if (alertsResult.status === 'fulfilled') {
    rows.value = alertsResult.value.data.list
    total.value = alertsResult.value.data.total
    alertError.value = false
  } else {
    alertError.value = true
  }

  if (statusResult.status === 'fulfilled') {
    sourceStatus.value = statusResult.value.data
    statusError.value = false
  } else {
    statusError.value = true
  }
}

const { initialLoading, manualRefreshing, silentRefreshing, refresh } = useSilentRefresh({
  task: load
})

const statusText = computed(() => {
  if (statusError.value) return t('traffic.alerts.statusUnknown')
  if (!sourceStatus.value) return t('traffic.alerts.statusChecking')
  return sourceStatus.value.available
    ? t('traffic.alerts.statusAvailable')
    : t('traffic.alerts.statusUnavailable')
})

const statusType = computed<'success' | 'danger' | 'info'>(() => {
  if (statusError.value || !sourceStatus.value) return 'info'
  return sourceStatus.value.available ? 'success' : 'danger'
})

const submitSearch = async () => {
  page.value = 1
  await refresh()
}

const resetSearch = async () => {
  const defaultRange = normalizeTrafficTimeRange([])
  filters.timeRange = defaultRange
  filters.severity = ''
  filters.sourceIp = ''
  filters.destinationIp = ''
  filters.sid = ''
  filters.keyword = ''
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

const openDetail = async (row: TrafficAlertListItem) => {
  detailVisible.value = true
  detailLoading.value = true
  detail.value = null
  try {
    const response = await getTrafficAlertDetail(
      row.id,
      toDetailOccurredAt(row.occurredAt),
      'default'
    )
    detail.value = response.data
  } finally {
    detailLoading.value = false
  }
}

const openFlow = () => {
  if (!detail.value?.flowId) return
  const center = parseDetailTime(detail.value.alert.occurredAt)
  if (!center) return
  const [beginTime, endTime] = normalizeTrafficTimeRange([
    formatLocalTime(new Date(center.getTime() - 60 * 60 * 1000)),
    formatLocalTime(new Date(center.getTime() + 60 * 60 * 1000))
  ])
  void router.push({
    path: '/traffic/flows',
    query: {
      flowId: String(detail.value.flowId),
      beginTime,
      endTime
    }
  })
}

function parseSid(value: string): number | undefined {
  if (!value.trim()) return undefined
  const parsed = Number(value)
  return Number.isSafeInteger(parsed) && parsed > 0 ? parsed : undefined
}

function toDetailOccurredAt(value: string): string {
  const match = /^(\d{4}-\d{2}-\d{2})T(\d{2}:\d{2}:\d{2})/.exec(value)
  return match ? `${match[1]} ${match[2]}` : value
}

function parseDetailTime(value: string): Date | null {
  const match = /^(\d{4})-(\d{2})-(\d{2})[T ](\d{2}):(\d{2}):(\d{2})/.exec(value)
  if (!match) return null
  const [, year, month, day, hour, minute, second] = match.map(Number)
  return new Date(year, month - 1, day, hour, minute, second)
}

function formatLocalTime(value: Date): string {
  const pad = (part: number) => String(part).padStart(2, '0')
  return `${value.getFullYear()}-${pad(value.getMonth() + 1)}-${pad(value.getDate())} ${pad(
    value.getHours()
  )}:${pad(value.getMinutes())}:${pad(value.getSeconds())}`
}
</script>

<template>
  <ContentWrap :title="t('traffic.alerts.title')">
    <template #header>
      <div class="traffic-alert-header">
        <ElTag :type="statusType">{{ statusText }}</ElTag>
        <span v-if="sourceStatus?.checkedAt" class="traffic-checked-at">
          {{ t('traffic.alerts.checkedAt') }}: {{ sourceStatus.checkedAt }}
        </span>
        <span v-if="silentRefreshing" class="traffic-silent-state">{{
          t('traffic.alerts.silentRefreshing')
        }}</span>
        <ElButton data-testid="alerts-refresh" :loading="manualRefreshing" @click="refresh">
          {{ t('common.refresh') }}
        </ElButton>
      </div>
    </template>

    <div
      v-if="sourceStatus && !sourceStatus.available"
      class="traffic-status-message traffic-status-message--danger"
      data-testid="traffic-unavailable"
    >
      {{ t('traffic.alerts.sourceUnavailable') }}:
      {{ formatEvidenceValue(sourceStatus.reasonCode) }}
    </div>
    <ElAlert
      v-else-if="statusError"
      class="traffic-status-message"
      type="warning"
      :closable="false"
      :title="t('traffic.alerts.statusLoadFailed')"
    />
    <ElAlert
      v-if="alertError"
      class="traffic-status-message"
      type="warning"
      :closable="false"
      :title="t('traffic.alerts.alertLoadFailed')"
    />

    <TrafficQueryBar :model="filters" :hint="t('traffic.alerts.queryHint')" :advanced-open="true">
      <template #primary>
        <ElFormItem :label="t('traffic.alerts.timeRange')">
          <TrafficTimeRangePicker v-model="filters.timeRange" />
        </ElFormItem>
        <ElFormItem :label="t('traffic.alerts.severity')">
          <ElSelect v-model="filters.severity" clearable>
            <ElOption
              v-for="severity in severities"
              :key="severity"
              :label="severity"
              :value="severity"
            />
          </ElSelect>
        </ElFormItem>
        <ElFormItem :label="t('traffic.alerts.sourceIp')">
          <ElInput v-model="filters.sourceIp" clearable />
        </ElFormItem>
        <ElFormItem :label="t('traffic.alerts.destinationIp')">
          <ElInput v-model="filters.destinationIp" clearable />
        </ElFormItem>
      </template>
      <template #advanced>
        <ElFormItem label="SID">
          <ElInput v-model="filters.sid" clearable />
        </ElFormItem>
        <ElFormItem :label="t('traffic.alerts.keyword')">
          <ElInput v-model="filters.keyword" clearable />
        </ElFormItem>
      </template>
      <template #actions>
        <ElButton data-testid="alerts-search" type="primary" @click="submitSearch">
          {{ t('common.query') }}
        </ElButton>
        <ElButton data-testid="alerts-reset" @click="resetSearch">
          {{ t('common.reset') }}
        </ElButton>
      </template>
    </TrafficQueryBar>

    <div v-if="initialLoading" data-testid="alerts-initial-loading" class="traffic-initial-loading">
      {{ t('traffic.alerts.loading') }}
    </div>
    <ElTable v-else :data="rows" stripe @row-click="openDetail">
      <ElTableColumn prop="occurredAt" :label="t('traffic.alerts.occurredAt')" min-width="180" />
      <ElTableColumn prop="severity" :label="t('traffic.alerts.severity')" width="100" />
      <ElTableColumn prop="title" :label="t('traffic.alerts.alertTitle')" min-width="180" />
      <ElTableColumn :label="t('traffic.alerts.source')" min-width="170">
        <template #default="{ row }">
          {{ formatEndpoint(row.sourceIp, row.sourcePort) }}
        </template>
      </ElTableColumn>
      <ElTableColumn :label="t('traffic.alerts.destination')" min-width="170">
        <template #default="{ row }">
          {{ formatEndpoint(row.destinationIp, row.destinationPort) }}
        </template>
      </ElTableColumn>
      <ElTableColumn :label="t('traffic.alerts.protocolApplication')" min-width="150">
        <template #default="{ row }">
          {{ formatEvidenceValue(row.protocol) }} / {{ formatEvidenceValue(row.application) }}
        </template>
      </ElTableColumn>
      <ElTableColumn prop="sid" label="SID" min-width="110" />
      <ElTableColumn prop="summary" :label="t('traffic.alerts.summary')" min-width="220" />
      <ElTableColumn :label="t('common.view')" width="90">
        <template #default="{ row }">
          <ElButton link type="primary" @click.stop="openDetail(row)">{{
            t('common.view')
          }}</ElButton>
        </template>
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

  <TrafficAlertDetailDrawer
    v-model="detailVisible"
    :detail="detail"
    :loading="detailLoading"
    @view-flow="openFlow"
  />
</template>

<style scoped lang="less">
.traffic-alert-header {
  display: flex;
  flex: 1;
  align-items: center;
  justify-content: flex-end;
  gap: 10px;
}

.traffic-checked-at,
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
