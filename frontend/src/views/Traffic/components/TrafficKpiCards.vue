<script setup lang="ts">
import { computed } from 'vue'

import { useI18n } from '@/hooks/web/useI18n'
import type { TrafficOverview, TrafficWorkbenchKPI } from '@/api/traffic/types/analytics'

const props = defineProps<{
  overview: TrafficOverview | null
  workbench: TrafficWorkbenchKPI | null
}>()

const { t } = useI18n()
const hasWorkbenchTotal = computed(() => props.workbench?.todayAlertTotal !== undefined)
</script>

<template>
  <div class="traffic-kpi-grid">
    <template v-if="overview">
      <div class="traffic-kpi-card" data-testid="overview-kpis">
        <span>{{ t('traffic.dashboard.todayAlerts') }}</span>
        <strong>{{ overview.todayAlertCount }}</strong>
      </div>
      <div class="traffic-kpi-card">
        <span>{{ t('traffic.dashboard.activeSources') }}</span>
        <strong>{{ overview.activeSourceCount }}</strong>
      </div>
      <div class="traffic-kpi-card">
        <span>{{ t('traffic.dashboard.activeRules') }}</span>
        <strong>{{ overview.activeRuleCount }}</strong>
      </div>
    </template>
    <div v-if="hasWorkbenchTotal" class="traffic-kpi-card" data-testid="workbench-total">
      <span>{{ t('traffic.dashboard.todayAlertTotal') }}</span>
      <strong>{{ workbench?.todayAlertTotal }}</strong>
    </div>
  </div>
</template>

<style scoped lang="less">
.traffic-kpi-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
  gap: 12px;
}

.traffic-kpi-card {
  display: flex;
  flex-direction: column;
  gap: 8px;
  min-height: 84px;
  padding: 16px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 8px;
  background: var(--el-bg-color);
  color: var(--el-text-color-secondary);
}

.traffic-kpi-card strong {
  color: var(--el-text-color-primary);
  font-size: 28px;
  line-height: 1;
}
</style>
