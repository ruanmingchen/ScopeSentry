<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElAlert, ElButton, ElTag } from 'element-plus'

import { ContentWrap } from '@/components/ContentWrap'
import { Echart } from '@/components/Echart'
import { useI18n } from '@/hooks/web/useI18n'
import { getTrafficLoginAnalysis, getTrafficSourceProfiles } from '@/api/traffic/analytics'
import type {
  TrafficAnalyticsMeta,
  TrafficAnalyticsRequest,
  TrafficLoginAnalysis,
  TrafficSourceProfile,
  TrafficSourceProfiles
} from '@/api/traffic/types/analytics'
import TrafficAnalyticsMetaPanel from './components/TrafficAnalyticsMeta.vue'
import TrafficSourceProfileCards from './components/TrafficSourceProfileCards.vue'
import TrafficTimeRangePicker from './components/TrafficTimeRangePicker.vue'
import { buildLoginStatusOption } from './analytics/charts/options'
import { useSilentRefresh } from './composables/useSilentRefresh'
import type { RefreshMode } from './composables/useSilentRefresh'
import { normalizeTrafficTimeRange } from './utils/timeWindow'
import type { TrafficTimeRange } from './utils/timeWindow'

defineOptions({ name: 'TrafficSourceProfiles' })

interface SourceFilters {
  sourceIp: string
  location: string
  networkZone: '' | 'internal' | 'external' | 'unknown'
  assetMatched: '' | 'matched' | 'unmatched'
}

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const stringQuery = (key: string): string => {
  const value = route.query[key]
  return Array.isArray(value) ? value[0] || '' : value || ''
}
const timeRange = ref<TrafficTimeRange>(
  normalizeTrafficTimeRange([stringQuery('beginTime'), stringQuery('endTime')])
)
const profiles = ref<TrafficSourceProfiles | null>(null)
const login = ref<TrafficLoginAnalysis | null>(null)
const profilesError = ref(false)
const loginError = ref(false)
const filters = reactive<SourceFilters>({
  sourceIp: '',
  location: '',
  networkZone: '',
  assetMatched: ''
})

const buildRequest = (): Readonly<TrafficAnalyticsRequest> =>
  Object.freeze({
    beginTime: timeRange.value[0],
    endTime: timeRange.value[1],
    limit: 20
  })

const load = async (mode: RefreshMode): Promise<void> => {
  const feedback: RequestFeedback = mode === 'silent' ? 'silent' : 'default'
  const request = buildRequest()
  const [profilesResult, loginResult] = await Promise.allSettled([
    getTrafficSourceProfiles(request, feedback),
    getTrafficLoginAnalysis(request, feedback)
  ])

  if (profilesResult.status === 'fulfilled') {
    profiles.value = profilesResult.value.data
    profilesError.value = false
  } else {
    profilesError.value = true
  }

  if (loginResult.status === 'fulfilled') {
    login.value = loginResult.value.data
    loginError.value = false
  } else {
    loginError.value = true
  }
}

const { initialLoading, manualRefreshing, silentRefreshing, refresh } = useSilentRefresh({
  task: load
})

const meta = computed<TrafficAnalyticsMeta | null>(() => {
  const values = [profiles.value, login.value].filter(
    (value): value is TrafficSourceProfiles | TrafficLoginAnalysis => !!value
  )
  if (!values.length) return null
  const primary = values[0]
  return {
    beginTime: primary.beginTime,
    endTime: primary.endTime,
    dataAsOf:
      values
        .map((value) => value.dataAsOf)
        .sort()
        .at(-1) || primary.dataAsOf,
    source: [...new Set(values.map((value) => value.source))].join(', '),
    degradedItems: [...new Set(values.flatMap((value) => value.degradedItems))]
  }
})

const filteredRows = computed(() => {
  const sourceIp = filters.sourceIp.trim().toLowerCase()
  const location = filters.location.trim().toLowerCase()
  return (profiles.value?.rows || []).filter((row) => {
    if (sourceIp && !row.sourceIp.toLowerCase().includes(sourceIp)) return false
    if (location && !row.location.toLowerCase().includes(location)) return false
    if (filters.networkZone && row.networkZone !== filters.networkZone) return false
    if (filters.assetMatched === 'matched' && !row.assetMatched) return false
    if (filters.assetMatched === 'unmatched' && row.assetMatched) return false
    return true
  })
})

const loginStatusOption = computed(() =>
  login.value ? buildLoginStatusOption(login.value) : buildLoginStatusOption(emptyLogin())
)

const updateTimeRange = (value: TrafficTimeRange) => {
  timeRange.value = normalizeTrafficTimeRange(value)
}

const openAlerts = (row: TrafficSourceProfile) => {
  void router.push({
    path: '/traffic/alerts',
    query: {
      beginTime: timeRange.value[0],
      endTime: timeRange.value[1],
      sourceIp: row.sourceIp
    }
  })
}

function emptyLogin(): TrafficLoginAnalysis {
  return {
    beginTime: timeRange.value[0],
    endTime: timeRange.value[1],
    dataAsOf: '',
    source: '',
    degradedItems: [],
    totalAttempts: 0,
    successCount: 0,
    failureCount: 0,
    unknownCount: 0,
    attempts: [],
    protocols: []
  }
}
</script>

<template>
  <ContentWrap :title="t('traffic.sources.title')">
    <template #header>
      <div class="traffic-sources__header">
        <TrafficTimeRangePicker :model-value="timeRange" @update:model-value="updateTimeRange" />
        <span v-if="silentRefreshing" data-testid="sources-silent">
          {{ t('traffic.analytics.silentRefreshing') }}
        </span>
        <ElButton data-testid="sources-refresh" :loading="manualRefreshing" @click="refresh">
          {{ t('common.refresh') }}
        </ElButton>
      </div>
    </template>

    <div v-if="initialLoading" class="traffic-sources__loading" data-testid="sources-loading">
      {{ t('traffic.analytics.loading') }}
    </div>
    <div v-else class="traffic-sources">
      <TrafficAnalyticsMetaPanel :meta="meta" />

      <ElAlert
        v-if="profilesError"
        data-testid="profiles-error"
        type="warning"
        :closable="false"
        :title="t('traffic.sources.profilesFailed')"
      />
      <section class="traffic-sources__panel">
        <header class="traffic-sources__section-header">
          <div>
            <h3>{{ t('traffic.sources.profiles') }}</h3>
            <span v-if="profiles?.isTopN">Top {{ profiles.limit }}</span>
            <span v-if="profiles?.total !== undefined" data-testid="source-total">
              {{ t('traffic.sources.total') }}: {{ profiles.total }}
            </span>
          </div>
        </header>
        <div class="traffic-sources__filters">
          <input
            v-model="filters.sourceIp"
            data-testid="source-filter-ip"
            :placeholder="t('traffic.analytics.sourceIp')"
          />
          <input
            v-model="filters.location"
            data-testid="source-filter-location"
            :placeholder="t('traffic.sources.location')"
          />
          <select v-model="filters.networkZone" data-testid="source-filter-zone">
            <option value="">{{ t('common.all') }}</option>
            <option value="internal">internal</option>
            <option value="external">external</option>
            <option value="unknown">unknown</option>
          </select>
          <select v-model="filters.assetMatched" data-testid="source-filter-asset">
            <option value="">{{ t('common.all') }}</option>
            <option value="matched">{{ t('traffic.sources.assetMatched') }}</option>
            <option value="unmatched">{{ t('traffic.sources.assetUnmatched') }}</option>
          </select>
        </div>
        <TrafficSourceProfileCards
          v-if="filteredRows.length"
          :rows="filteredRows"
          @view-alerts="openAlerts"
        />
        <p v-else data-testid="profile-empty">{{ t('common.noData') }}</p>
      </section>

      <section class="traffic-sources__login-grid">
        <article class="traffic-sources__panel">
          <h3>{{ t('traffic.sources.loginStatus') }}</h3>
          <ElAlert
            v-if="loginError"
            data-testid="login-error"
            type="warning"
            :closable="false"
            :title="t('traffic.sources.loginFailed')"
          />
          <template v-else-if="login">
            <div class="traffic-sources__protocols">
              <ElTag
                v-for="protocol in login.protocols"
                :key="protocol.protocol"
                :data-testid="`protocol-${protocol.protocol}`"
                :data-supported="protocol.supported"
                :type="protocol.supported ? 'success' : 'info'"
              >
                {{ protocol.protocol }} ·
                {{
                  protocol.supported
                    ? t('traffic.sources.supported')
                    : t('traffic.sources.unsupported')
                }}
              </ElTag>
            </div>
            <Echart :options="loginStatusOption" height="260px" />
          </template>
          <p v-else>{{ t('common.noData') }}</p>
        </article>

        <article class="traffic-sources__panel">
          <h3>{{ t('traffic.sources.httpAttempts') }}</h3>
          <div v-if="login?.attempts.length" class="traffic-sources__table-wrap">
            <table class="traffic-sources__table">
              <thead>
                <tr>
                  <th>{{ t('traffic.analytics.occurredAt') }}</th>
                  <th>{{ t('traffic.sources.username') }}</th>
                  <th>{{ t('traffic.sources.protocol') }}</th>
                  <th>{{ t('traffic.sources.authenticationStatus') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="attempt in login.attempts" :key="attempt.transactionId">
                  <td>{{ attempt.occurredAt }}</td>
                  <td>{{ attempt.username }}</td>
                  <td>{{ attempt.protocol }}</td>
                  <td>{{ attempt.authenticationStatus }}</td>
                </tr>
              </tbody>
            </table>
          </div>
          <p v-else>{{ t('common.noData') }}</p>
        </article>
      </section>
    </div>
  </ContentWrap>
</template>

<style scoped lang="less">
.traffic-sources {
  display: grid;
  gap: 16px;
}

.traffic-sources__header {
  display: flex;
  flex: 1;
  align-items: center;
  justify-content: flex-end;
  gap: 12px;
  color: var(--el-text-color-secondary);
  font-size: 12px;
}

.traffic-sources__loading {
  display: grid;
  min-height: 320px;
  place-items: center;
  color: var(--el-text-color-secondary);
}

.traffic-sources__panel {
  min-width: 0;
  padding: 16px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 8px;
  background: var(--el-bg-color);
}

.traffic-sources__panel h3 {
  margin: 0 0 12px;
  font-size: 15px;
}

.traffic-sources__section-header > div {
  display: flex;
  align-items: baseline;
  gap: 12px;
}

.traffic-sources__filters {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
  margin: 12px 0 16px;
}

.traffic-sources__filters input,
.traffic-sources__filters select {
  min-height: 34px;
  padding: 0 10px;
  border: 1px solid var(--el-border-color);
  border-radius: 4px;
  background: var(--el-bg-color);
  color: var(--el-text-color-primary);
}

.traffic-sources__login-grid {
  display: grid;
  grid-template-columns: minmax(0, 0.8fr) minmax(0, 1.2fr);
  gap: 16px;
}

.traffic-sources__protocols {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.traffic-sources__table-wrap {
  overflow-x: auto;
}

.traffic-sources__table {
  width: 100%;
  border-collapse: collapse;
  text-align: left;
}

.traffic-sources__table th,
.traffic-sources__table td {
  padding: 10px 12px;
  border-bottom: 1px solid var(--el-border-color-lighter);
  white-space: nowrap;
}

.traffic-sources__table th {
  background: var(--el-fill-color-lighter);
  color: var(--el-text-color-secondary);
  font-weight: 500;
}

@media (max-width: 900px) {
  .traffic-sources__filters,
  .traffic-sources__login-grid {
    grid-template-columns: 1fr;
  }

  .traffic-sources__header {
    flex-wrap: wrap;
  }
}
</style>
