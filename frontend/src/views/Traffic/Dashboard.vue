<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElAlert, ElButton } from 'element-plus'

import { ContentWrap } from '@/components/ContentWrap'
import { Echart } from '@/components/Echart'
import { useI18n } from '@/hooks/web/useI18n'
import {
  getTrafficLatestDisposition,
  getTrafficOverview,
  getTrafficWorkbenchKPI
} from '@/api/traffic/analytics'
import type {
  TrafficAnalyticsMeta,
  TrafficAnalyticsRequest,
  TrafficLatestAlert,
  TrafficLatestDisposition,
  TrafficOverview,
  TrafficWorkbenchKPI
} from '@/api/traffic/types/analytics'
import TrafficAnalyticsMetaPanel from './components/TrafficAnalyticsMeta.vue'
import TrafficKpiCards from './components/TrafficKpiCards.vue'
import TrafficTimeRangePicker from './components/TrafficTimeRangePicker.vue'
import { useSilentRefresh } from './composables/useSilentRefresh'
import type { RefreshMode } from './composables/useSilentRefresh'
import { buildAlertTrendOption, buildSourceTopOption } from './analytics/charts/options'
import { normalizeTrafficTimeRange } from './utils/timeWindow'
import type { TrafficTimeRange } from './utils/timeWindow'

defineOptions({ name: 'TrafficDashboard' })

const { t } = useI18n()
const router = useRouter()
const timeRange = ref<TrafficTimeRange>(normalizeTrafficTimeRange([]))
const overview = ref<TrafficOverview | null>(null)
const workbench = ref<TrafficWorkbenchKPI | null>(null)
const latestDisposition = ref<TrafficLatestDisposition | null>(null)
const overviewError = ref(false)
const workbenchError = ref(false)
const dispositionError = ref(false)

const buildRequest = (): Readonly<TrafficAnalyticsRequest> =>
  Object.freeze({
    beginTime: timeRange.value[0],
    endTime: timeRange.value[1],
    limit: 10
  })

const load = async (mode: RefreshMode): Promise<void> => {
  const feedback: RequestFeedback = mode === 'silent' ? 'silent' : 'default'
  const request = buildRequest()
  const [overviewResult, workbenchResult, dispositionResult] = await Promise.allSettled([
    getTrafficOverview(request, feedback),
    getTrafficWorkbenchKPI(request, feedback),
    getTrafficLatestDisposition(request, feedback)
  ])

  if (overviewResult.status === 'fulfilled') {
    overview.value = overviewResult.value.data
    overviewError.value = false
  } else {
    overviewError.value = true
  }

  if (workbenchResult.status === 'fulfilled') {
    workbench.value = workbenchResult.value.data
    workbenchError.value = false
  } else {
    workbenchError.value = true
  }

  if (dispositionResult.status === 'fulfilled') {
    latestDisposition.value = dispositionResult.value.data
    dispositionError.value = false
  } else {
    dispositionError.value = true
  }
}

const { initialLoading, manualRefreshing, silentRefreshing, refresh } = useSilentRefresh({
  task: load
})

const meta = computed<TrafficAnalyticsMeta | null>(() => {
  const values = [overview.value, workbench.value, latestDisposition.value].filter(
    (value): value is TrafficOverview | TrafficWorkbenchKPI | TrafficLatestDisposition => !!value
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

const alertTrendOption = computed(() => buildAlertTrendOption(overview.value?.trend || []))
const sourceTopOption = computed(() => buildSourceTopOption(overview.value?.topSources || []))

const updateTimeRange = (value: TrafficTimeRange) => {
  timeRange.value = normalizeTrafficTimeRange(value)
}

const openLatestAlert = (alert: TrafficLatestAlert) => {
  void router.push({
    path: '/traffic/alerts',
    query: {
      beginTime: timeRange.value[0],
      endTime: timeRange.value[1],
      severity: alert.severity,
      sourceIp: alert.sourceIp,
      sid: String(alert.sid)
    }
  })
}

const openWindow = (path: string) => {
  void router.push({
    path,
    query: { beginTime: timeRange.value[0], endTime: timeRange.value[1] }
  })
}
</script>

<template>
  <ContentWrap :title="t('traffic.dashboard.title')">
    <template #header>
      <div class="traffic-dashboard__header">
        <TrafficTimeRangePicker :model-value="timeRange" @update:model-value="updateTimeRange" />
        <span v-if="silentRefreshing" data-testid="dashboard-silent">
          {{ t('traffic.analytics.silentRefreshing') }}
        </span>
        <ElButton data-testid="dashboard-refresh" :loading="manualRefreshing" @click="refresh">
          {{ t('common.refresh') }}
        </ElButton>
      </div>
    </template>

    <div v-if="initialLoading" class="traffic-dashboard__loading" data-testid="dashboard-loading">
      {{ t('traffic.analytics.loading') }}
    </div>
    <div v-else class="traffic-dashboard">
      <TrafficAnalyticsMetaPanel :meta="meta" />
      <TrafficKpiCards :overview="overview" :workbench="workbench" />

      <ElAlert
        v-if="overviewError"
        data-testid="overview-error"
        type="warning"
        :closable="false"
        :title="t('traffic.dashboard.overviewFailed')"
      />
      <section class="traffic-dashboard__grid">
        <article class="traffic-panel">
          <header>
            <h3>{{ t('traffic.dashboard.alertTrend') }}</h3>
            <ElButton link type="primary" @click="openWindow('/traffic/statistics')">
              {{ t('common.view') }}
            </ElButton>
          </header>
          <Echart v-if="overview?.trend.length" :options="alertTrendOption" height="280px" />
          <p v-else data-testid="panel-empty">{{ t('common.noData') }}</p>
        </article>
        <article class="traffic-panel">
          <header>
            <h3>{{ t('traffic.dashboard.topSources') }}</h3>
            <ElButton link type="primary" @click="openWindow('/traffic/source-profiles')">
              {{ t('common.view') }}
            </ElButton>
          </header>
          <Echart v-if="overview?.topSources.length" :options="sourceTopOption" height="280px" />
          <p v-else data-testid="panel-empty">{{ t('common.noData') }}</p>
        </article>
      </section>

      <section class="traffic-panel">
        <header
          ><h3>{{ t('traffic.dashboard.latestAlerts') }}</h3></header
        >
        <div v-if="overview?.latestAlerts.length" class="traffic-dashboard__table-wrap">
          <table class="traffic-dashboard__table">
            <thead>
              <tr>
                <th>{{ t('traffic.analytics.occurredAt') }}</th>
                <th>{{ t('traffic.analytics.severity') }}</th>
                <th>{{ t('traffic.analytics.threatType') }}</th>
                <th>{{ t('traffic.analytics.sourceIp') }}</th>
                <th>{{ t('traffic.analytics.destinationIp') }}</th>
                <th>{{ t('common.view') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in overview.latestAlerts" :key="row.id">
                <td>{{ row.occurredAt }}</td>
                <td>{{ row.severity }}</td>
                <td>{{ row.threatType }}</td>
                <td>{{ row.sourceIp }}</td>
                <td>{{ row.destinationIp }}:{{ row.destinationPort }}</td>
                <td>
                  <ElButton
                    :data-testid="`latest-alert-${row.id}`"
                    link
                    type="primary"
                    @click="openLatestAlert(row)"
                  >
                    {{ t('common.view') }}
                  </ElButton>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <p v-else data-testid="panel-empty">{{ t('common.noData') }}</p>
      </section>

      <section class="traffic-dashboard__grid">
        <article class="traffic-panel">
          <header
            ><h3>{{ t('traffic.dashboard.workbenchTrend') }}</h3></header
          >
          <ElAlert
            v-if="workbenchError"
            type="warning"
            :closable="false"
            :title="t('traffic.dashboard.workbenchFailed')"
          />
          <ul v-else-if="workbench?.dailyTrend.length" class="traffic-dashboard__list">
            <li v-for="point in workbench.dailyTrend" :key="point.date">
              <span>{{ point.date }}</span
              ><strong>{{ point.count }}</strong>
            </li>
          </ul>
          <p v-else data-testid="panel-empty">{{ t('common.noData') }}</p>
        </article>
        <article class="traffic-panel">
          <header
            ><h3>{{ t('traffic.dashboard.latestDisposition') }}</h3></header
          >
          <ElAlert
            v-if="dispositionError"
            type="warning"
            :closable="false"
            :title="t('traffic.dashboard.dispositionFailed')"
          />
          <ul v-else-if="latestDisposition?.rows.length" class="traffic-dashboard__list">
            <li v-for="row in latestDisposition.rows" :key="row.id">
              <span>{{ row.sourceIp }}</span
              ><strong>{{ row.status }}</strong>
            </li>
          </ul>
          <p v-else data-testid="panel-empty">{{ t('common.noData') }}</p>
        </article>
      </section>
    </div>
  </ContentWrap>
</template>

<style scoped lang="less">
.traffic-dashboard {
  display: grid;
  gap: 16px;
}

.traffic-dashboard__header {
  display: flex;
  flex: 1;
  align-items: center;
  justify-content: flex-end;
  gap: 12px;
  color: var(--el-text-color-secondary);
  font-size: 12px;
}

.traffic-dashboard__loading {
  display: grid;
  min-height: 320px;
  place-items: center;
  color: var(--el-text-color-secondary);
}

.traffic-dashboard__grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}

.traffic-panel {
  min-width: 0;
  padding: 16px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 8px;
  background: var(--el-bg-color);
}

.traffic-panel header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
}

.traffic-panel h3 {
  margin: 0;
  font-size: 15px;
}

.traffic-panel > p {
  display: grid;
  min-height: 120px;
  margin: 0;
  place-items: center;
  color: var(--el-text-color-secondary);
}

.traffic-dashboard__list {
  display: grid;
  gap: 8px;
  margin: 0;
  padding: 0;
  list-style: none;
}

.traffic-dashboard__list li {
  display: flex;
  justify-content: space-between;
  padding: 8px 0;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.traffic-dashboard__table-wrap {
  overflow-x: auto;
}

.traffic-dashboard__table {
  width: 100%;
  border-collapse: collapse;
  text-align: left;
}

.traffic-dashboard__table th,
.traffic-dashboard__table td {
  padding: 10px 12px;
  border-bottom: 1px solid var(--el-border-color-lighter);
  white-space: nowrap;
}

.traffic-dashboard__table th {
  background: var(--el-fill-color-lighter);
  color: var(--el-text-color-secondary);
  font-weight: 500;
}

@media (max-width: 900px) {
  .traffic-dashboard__grid {
    grid-template-columns: 1fr;
  }

  .traffic-dashboard__header {
    flex-wrap: wrap;
  }
}
</style>
