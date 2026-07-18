<script setup lang="ts">
import { ElTag } from 'element-plus'

import { useI18n } from '@/hooks/web/useI18n'
import type { TrafficAnalyticsMeta } from '@/api/traffic/types/analytics'

defineProps<{
  meta: TrafficAnalyticsMeta | null
}>()

const { t } = useI18n()
</script>

<template>
  <div v-if="meta" class="traffic-analytics-meta" data-testid="analytics-meta">
    <span>{{ t('traffic.analytics.window') }}: {{ meta.beginTime }} - {{ meta.endTime }}</span>
    <span>{{ t('traffic.analytics.dataAsOf') }}: {{ meta.dataAsOf }}</span>
    <span>{{ t('traffic.analytics.source') }}: {{ meta.source }}</span>
    <span v-if="meta.degradedItems.length" class="traffic-analytics-meta__degraded">
      {{ t('traffic.analytics.degraded') }}:
      <ElTag v-for="item in meta.degradedItems" :key="item" size="small" type="warning">
        {{ item }}
      </ElTag>
    </span>
  </div>
</template>

<style scoped lang="less">
.traffic-analytics-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 16px;
  padding: 10px 12px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 6px;
  background: var(--el-fill-color-lighter);
  color: var(--el-text-color-secondary);
  font-size: 12px;
}

.traffic-analytics-meta__degraded {
  display: inline-flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}
</style>
