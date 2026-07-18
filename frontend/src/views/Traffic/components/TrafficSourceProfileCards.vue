<script setup lang="ts">
import { ElButton, ElTag } from 'element-plus'

import { useI18n } from '@/hooks/web/useI18n'
import type { TrafficSourceProfile } from '@/api/traffic/types/analytics'

defineProps<{
  rows: TrafficSourceProfile[]
}>()

const emit = defineEmits<{
  viewAlerts: [row: TrafficSourceProfile]
}>()

const { t } = useI18n()
</script>

<template>
  <div class="traffic-source-cards">
    <article v-for="row in rows" :key="row.sourceIp" class="traffic-source-card">
      <header>
        <strong>{{ row.sourceIp }}</strong>
        <ElTag size="small" :type="row.networkZone === 'internal' ? 'success' : 'info'">
          {{ row.networkZone }}
        </ElTag>
      </header>
      <dl>
        <div>
          <dt>{{ t('traffic.sources.location') }}</dt>
          <dd>{{ row.location }}</dd>
        </div>
        <div>
          <dt>{{ t('traffic.sources.alertCount') }}</dt>
          <dd>{{ row.alertCount }}</dd>
        </div>
        <div>
          <dt>{{ t('traffic.sources.topThreat') }}</dt>
          <dd>{{ row.topThreat || '-' }}</dd>
        </div>
        <div>
          <dt>{{ t('traffic.sources.asset') }}</dt>
          <dd v-if="row.assetMatched">
            <span>{{ t('traffic.sources.assetMatched') }}</span>
            <code v-if="row.assetRef">{{ row.assetRef }}</code>
          </dd>
          <dd v-else>{{ t('traffic.sources.assetUnmatched') }}</dd>
        </div>
      </dl>
      <footer>
        <ElButton
          :data-testid="`profile-alert-${row.sourceIp}`"
          link
          type="primary"
          @click="emit('viewAlerts', row)"
        >
          {{ t('traffic.sources.viewAlerts') }}
        </ElButton>
      </footer>
    </article>
  </div>
</template>

<style scoped lang="less">
.traffic-source-cards {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 12px;
}

.traffic-source-card {
  padding: 16px;
  background: var(--el-bg-color);
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 8px;
}

.traffic-source-card header,
.traffic-source-card footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.traffic-source-card dl {
  display: grid;
  gap: 8px;
  margin: 14px 0;
}

.traffic-source-card dl div {
  display: flex;
  justify-content: space-between;
  gap: 12px;
}

.traffic-source-card dt {
  color: var(--el-text-color-secondary);
}

.traffic-source-card dd {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 4px;
  margin: 0;
  text-align: right;
}

.traffic-source-card code {
  overflow-wrap: anywhere;
  color: var(--el-color-primary);
}
</style>
