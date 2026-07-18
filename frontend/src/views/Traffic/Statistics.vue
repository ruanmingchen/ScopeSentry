<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElAlert, ElButton } from 'element-plus'

import { ContentWrap } from '@/components/ContentWrap'
import { Echart } from '@/components/Echart'
import { useI18n } from '@/hooks/web/useI18n'
import { getTrafficStatistics } from '@/api/traffic/analytics'
import type {
  TrafficAnalyticsRequest,
  TrafficRankedMetric,
  TrafficStatisticsReport
} from '@/api/traffic/types/analytics'
import TrafficAnalyticsMetaPanel from './components/TrafficAnalyticsMeta.vue'
import TrafficTimeRangePicker from './components/TrafficTimeRangePicker.vue'
import {
  buildDailyStatisticsOption,
  buildMetricDistributionOption
} from './analytics/charts/options'
import { useSilentRefresh } from './composables/useSilentRefresh'
import type { RefreshMode } from './composables/useSilentRefresh'
import { normalizeTrafficTimeRange } from './utils/timeWindow'
import type { TrafficTimeRange } from './utils/timeWindow'

defineOptions({ name: 'TrafficStatistics' })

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
const report = ref<TrafficStatisticsReport | null>(null)
const reportError = ref(false)

const buildRequest = (): Readonly<TrafficAnalyticsRequest> =>
  Object.freeze({
    beginTime: timeRange.value[0],
    endTime: timeRange.value[1],
    limit: 10
  })

const load = async (mode: RefreshMode): Promise<void> => {
  const feedback: RequestFeedback = mode === 'silent' ? 'silent' : 'default'
  try {
    const response = await getTrafficStatistics(buildRequest(), feedback)
    report.value = response.data
    reportError.value = false
  } catch {
    reportError.value = true
  }
}

const { initialLoading, manualRefreshing, silentRefreshing, refresh } = useSilentRefresh({
  task: load
})

const dailyOption = computed(() => buildDailyStatisticsOption(report.value?.dailyStatistics || []))
const severityOption = computed(() =>
  buildMetricDistributionOption(
    report.value?.severityDistribution || [],
    t('traffic.statistics.severity')
  )
)
const threatOption = computed(() =>
  buildMetricDistributionOption(
    report.value?.threatDistribution || [],
    t('traffic.statistics.threat')
  )
)

const updateTimeRange = (value: TrafficTimeRange) => {
  timeRange.value = normalizeTrafficTimeRange(value)
}

const openRuleAlerts = (row: TrafficRankedMetric) => {
  void router.push({
    path: '/traffic/alerts',
    query: {
      beginTime: timeRange.value[0],
      endTime: timeRange.value[1],
      sid: row.key
    }
  })
}

const openSourceAlerts = (row: TrafficRankedMetric) => {
  void router.push({
    path: '/traffic/alerts',
    query: {
      beginTime: timeRange.value[0],
      endTime: timeRange.value[1],
      sourceIp: row.key
    }
  })
}
</script>

<template>
  <ContentWrap :title="t('traffic.statistics.title')">
    <template #header>
      <div class="traffic-statistics__header">
        <TrafficTimeRangePicker :model-value="timeRange" @update:model-value="updateTimeRange" />
        <span v-if="silentRefreshing" data-testid="statistics-silent">
          {{ t('traffic.analytics.silentRefreshing') }}
        </span>
        <ElButton data-testid="statistics-refresh" :loading="manualRefreshing" @click="refresh">
          {{ t('common.refresh') }}
        </ElButton>
      </div>
    </template>

    <div v-if="initialLoading" class="traffic-statistics__loading" data-testid="statistics-loading">
      {{ t('traffic.analytics.loading') }}
    </div>
    <div v-else-if="reportError && !report" class="traffic-statistics">
      <ElAlert
        data-testid="statistics-error"
        type="error"
        :closable="false"
        :title="t('traffic.statistics.loadFailed')"
      />
    </div>
    <div v-else class="traffic-statistics">
      <TrafficAnalyticsMetaPanel :meta="report" />
      <ElAlert
        v-if="reportError"
        data-testid="statistics-error"
        type="warning"
        :closable="false"
        :title="t('traffic.statistics.refreshFailed')"
      />

      <section class="traffic-statistics__panel" data-testid="daily-statistics">
        <header
          ><h3>{{ t('traffic.statistics.daily') }}</h3></header
        >
        <template v-if="report?.dailyStatistics.length">
          <div class="traffic-statistics__dates">
            <span v-for="row in report.dailyStatistics" :key="row.date">{{ row.date }}</span>
          </div>
          <Echart :options="dailyOption" height="300px" />
        </template>
        <p v-else data-testid="statistics-empty">{{ t('common.noData') }}</p>
      </section>

      <section class="traffic-statistics__grid">
        <article class="traffic-statistics__panel" data-testid="severity-distribution">
          <header
            ><h3>{{ t('traffic.statistics.severity') }}</h3></header
          >
          <Echart
            v-if="report?.severityDistribution.length"
            :options="severityOption"
            height="280px"
          />
          <p v-else data-testid="statistics-empty">{{ t('common.noData') }}</p>
        </article>
        <article class="traffic-statistics__panel" data-testid="threat-distribution">
          <header
            ><h3>{{ t('traffic.statistics.threat') }}</h3></header
          >
          <Echart v-if="report?.threatDistribution.length" :options="threatOption" height="280px" />
          <p v-else data-testid="statistics-empty">{{ t('common.noData') }}</p>
        </article>
      </section>

      <section class="traffic-statistics__grid">
        <article class="traffic-statistics__panel" data-testid="top-rules">
          <header>
            <h3>{{ t('traffic.statistics.topRules') }}</h3>
            <span v-if="report">Top {{ report.limit }}</span>
          </header>
          <ul v-if="report?.topRules.length" class="traffic-statistics__ranking">
            <li v-for="row in report.topRules" :key="row.key">
              <button :data-testid="`rule-${row.key}`" @click="openRuleAlerts(row)">
                <span
                  ><code>{{ row.key }}</code> {{ row.label }}</span
                >
                <strong>{{ row.count }} {{ t('traffic.statistics.events') }}</strong>
              </button>
            </li>
          </ul>
          <p v-else data-testid="statistics-empty">{{ t('common.noData') }}</p>
        </article>
        <article class="traffic-statistics__panel" data-testid="top-sources">
          <header>
            <h3>{{ t('traffic.statistics.topSources') }}</h3>
            <span v-if="report">Top {{ report.limit }}</span>
          </header>
          <ul v-if="report?.topSources.length" class="traffic-statistics__ranking">
            <li v-for="row in report.topSources" :key="row.key">
              <button :data-testid="`source-${row.key}`" @click="openSourceAlerts(row)">
                <span
                  ><code>{{ row.key }}</code> {{ row.label }}</span
                >
                <strong>{{ row.count }} {{ t('traffic.statistics.events') }}</strong>
              </button>
            </li>
          </ul>
          <p v-else data-testid="statistics-empty">{{ t('common.noData') }}</p>
        </article>
      </section>

      <section class="traffic-statistics__panel">
        <header
          ><h3>{{ t('traffic.statistics.metricDefinitions') }}</h3></header
        >
        <div class="traffic-statistics__definitions">
          <article
            v-for="definition in report?.metricDefinitions || []"
            :key="definition.metricCode"
            :data-testid="`metric-${definition.metricCode}`"
          >
            <code>{{ definition.metricCode }}</code>
            <strong>{{ definition.label }}</strong>
            <span>{{ definition.unit }}</span>
            <p>{{ definition.definition }}</p>
          </article>
        </div>
      </section>
    </div>
  </ContentWrap>
</template>

<style scoped lang="less">
.traffic-statistics {
  display: grid;
  gap: 16px;
}

.traffic-statistics__header {
  display: flex;
  flex: 1;
  align-items: center;
  justify-content: flex-end;
  gap: 12px;
  color: var(--el-text-color-secondary);
  font-size: 12px;
}

.traffic-statistics__loading {
  display: grid;
  min-height: 320px;
  place-items: center;
  color: var(--el-text-color-secondary);
}

.traffic-statistics__grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}

.traffic-statistics__panel {
  min-width: 0;
  padding: 16px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 8px;
  background: var(--el-bg-color);
}

.traffic-statistics__panel > header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
}

.traffic-statistics__panel h3 {
  margin: 0;
  font-size: 15px;
}

.traffic-statistics__panel > p {
  display: grid;
  min-height: 120px;
  margin: 0;
  place-items: center;
  color: var(--el-text-color-secondary);
}

.traffic-statistics__dates {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  color: var(--el-text-color-secondary);
  font-size: 12px;
}

.traffic-statistics__ranking {
  display: grid;
  gap: 6px;
  margin: 0;
  padding: 0;
  list-style: none;
}

.traffic-statistics__ranking button {
  display: flex;
  width: 100%;
  align-items: center;
  justify-content: space-between;
  padding: 10px 8px;
  border: 0;
  border-bottom: 1px solid var(--el-border-color-lighter);
  background: transparent;
  color: var(--el-text-color-primary);
  cursor: pointer;
  text-align: left;
}

.traffic-statistics__ranking button:hover {
  background: var(--el-fill-color-lighter);
}

.traffic-statistics__ranking code,
.traffic-statistics__definitions code {
  color: var(--el-color-primary);
}

.traffic-statistics__definitions {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
  gap: 12px;
}

.traffic-statistics__definitions article {
  display: grid;
  gap: 6px;
  padding: 12px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 6px;
}

.traffic-statistics__definitions p {
  margin: 0;
  color: var(--el-text-color-secondary);
}

@media (max-width: 900px) {
  .traffic-statistics__grid {
    grid-template-columns: 1fr;
  }

  .traffic-statistics__header {
    flex-wrap: wrap;
  }
}
</style>
