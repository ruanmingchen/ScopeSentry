<script setup lang="ts">
import { reactive, ref } from 'vue'
import { ElAlert, ElButton, ElTag } from 'element-plus'

import { ContentWrap } from '@/components/ContentWrap'
import { useI18n } from '@/hooks/web/useI18n'
import { searchTrafficWhitelists } from '@/api/traffic/whitelist'
import type {
  TrafficWhitelistRecord,
  WhitelistCategory,
  WhitelistTargetType
} from '@/api/traffic/types/whitelist'
import { useSilentRefresh } from './composables/useSilentRefresh'
import type { RefreshMode } from './composables/useSilentRefresh'

defineOptions({ name: 'TrafficWhitelists' })

const { t } = useI18n()
const category = ref<WhitelistCategory>('TARGET_INTELLIGENCE')
const rows = ref<TrafficWhitelistRecord[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const loadError = ref(false)
const filters = reactive<{ keyword: string; targetType: WhitelistTargetType | '' }>({
  keyword: '',
  targetType: ''
})

const load = async (mode: RefreshMode): Promise<void> => {
  const feedback: RequestFeedback = mode === 'silent' ? 'silent' : 'default'
  try {
    const response = await searchTrafficWhitelists(
      {
        page: page.value,
        pageSize: pageSize.value,
        category: category.value,
        keyword: filters.keyword.trim(),
        targetType: filters.targetType
      },
      feedback
    )
    rows.value = response.data.rows
    total.value = response.data.total
    page.value = response.data.page
    pageSize.value = response.data.pageSize
    loadError.value = false
  } catch {
    loadError.value = true
  }
}

const { initialLoading, manualRefreshing, silentRefreshing, refresh } = useSilentRefresh({
  task: load
})

const selectCategory = async (value: WhitelistCategory) => {
  if (category.value === value) return
  category.value = value
  page.value = 1
  filters.targetType = value === 'TARGET_INTELLIGENCE' ? filters.targetType : 'IP'
  await refresh()
}

const search = async () => {
  page.value = 1
  await refresh()
}

const nextPage = async () => {
  if (page.value * pageSize.value >= total.value) return
  page.value += 1
  await refresh()
}

const previousPage = async () => {
  if (page.value <= 1) return
  page.value -= 1
  await refresh()
}
</script>

<template>
  <ContentWrap :title="t('traffic.whitelists.title')">
    <template #header>
      <div class="traffic-whitelists__header">
        <span v-if="silentRefreshing" data-testid="whitelist-silent">
          {{ t('traffic.analytics.silentRefreshing') }}
        </span>
        <ElButton data-testid="whitelist-refresh" :loading="manualRefreshing" @click="refresh">
          {{ t('common.refresh') }}
        </ElButton>
      </div>
    </template>

    <nav class="traffic-whitelists__tabs" aria-label="Traffic whitelist categories">
      <button
        data-testid="tab-intelligence"
        :aria-current="category === 'TARGET_INTELLIGENCE' ? 'page' : undefined"
        @click="selectCategory('TARGET_INTELLIGENCE')"
      >
        {{ t('traffic.whitelists.targetIntelligence') }}
      </button>
      <button
        data-testid="tab-internal"
        :aria-current="category === 'INTERNAL_ASSET_IP' ? 'page' : undefined"
        @click="selectCategory('INTERNAL_ASSET_IP')"
      >
        {{ t('traffic.whitelists.internalAssetIp') }}
      </button>
      <button
        data-testid="tab-range"
        :aria-current="category === 'MONITORED_IP_RANGE' ? 'page' : undefined"
        @click="selectCategory('MONITORED_IP_RANGE')"
      >
        {{ t('traffic.whitelists.monitoredIpRange') }}
      </button>
    </nav>

    <div class="traffic-whitelists__filters">
      <input
        v-model="filters.keyword"
        data-testid="whitelist-keyword"
        :placeholder="t('traffic.whitelists.keyword')"
      />
      <select v-model="filters.targetType" data-testid="whitelist-target-type">
        <option value="">{{ t('common.all') }}</option>
        <option value="IP">IP</option>
        <option v-if="category === 'TARGET_INTELLIGENCE'" value="DOMAIN">DOMAIN</option>
        <option v-if="category === 'TARGET_INTELLIGENCE'" value="URL">URL</option>
        <option value="UNKNOWN">UNKNOWN</option>
      </select>
      <ElButton data-testid="whitelist-search" type="primary" @click="search">
        {{ t('common.query') }}
      </ElButton>
    </div>

    <div v-if="initialLoading" class="traffic-whitelists__loading" data-testid="whitelist-loading">
      {{ t('traffic.whitelists.loading') }}
    </div>
    <section v-else class="traffic-whitelists__panel">
      <ElAlert
        v-if="loadError"
        data-testid="whitelist-error"
        type="warning"
        :closable="false"
        :title="t('traffic.whitelists.loadFailed')"
      />
      <div v-if="rows.length" class="traffic-whitelists__table-wrap">
        <table class="traffic-whitelists__table">
          <thead>
            <tr>
              <th>{{ t('traffic.whitelists.target') }}</th>
              <th>{{ t('traffic.whitelists.category') }}</th>
              <th>{{ t('traffic.whitelists.direction') }}</th>
              <th>{{ t('traffic.whitelists.targetType') }}</th>
              <th>{{ t('traffic.whitelists.domainWildcard') }}</th>
              <th>{{ t('traffic.whitelists.remark') }}</th>
              <th>{{ t('traffic.whitelists.createdBy') }}</th>
              <th>{{ t('traffic.whitelists.createdAt') }}</th>
              <th>{{ t('traffic.whitelists.updatedAt') }}</th>
              <th>{{ t('traffic.control.writable') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in rows" :key="row.id">
              <td>{{ row.target }}</td>
              <td>{{ row.category }}</td>
              <td>{{ row.direction }}</td>
              <td>{{ row.targetType }}</td>
              <td>{{ row.domainWildcard ? t('common.true') : t('common.false') }}</td>
              <td>{{ row.remark || '-' }}</td>
              <td>{{ row.createdBy || '-' }}</td>
              <td>{{ row.createdAt }}</td>
              <td>{{ row.updatedAt }}</td>
              <td>
                <ElTag :type="row.editable ? 'success' : 'info'">
                  {{
                    row.editable
                      ? t('traffic.whitelists.editable')
                      : t('traffic.whitelists.readOnly')
                  }}
                </ElTag>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <p v-else-if="!loadError" data-testid="whitelist-empty">{{ t('common.noData') }}</p>
      <footer class="traffic-whitelists__pagination">
        <span>{{ total }} · {{ page }} / {{ Math.max(1, Math.ceil(total / pageSize)) }}</span>
        <ElButton data-testid="whitelist-previous" :disabled="page <= 1" @click="previousPage">
          {{ t('common.prevLabel') }}
        </ElButton>
        <ElButton
          data-testid="whitelist-next"
          :disabled="page * pageSize >= total"
          @click="nextPage"
        >
          {{ t('common.nextLabel') }}
        </ElButton>
      </footer>
    </section>
  </ContentWrap>
</template>

<style scoped lang="less">
.traffic-whitelists__header {
  display: flex;
  font-size: 12px;
  color: var(--el-text-color-secondary);
  flex: 1;
  align-items: center;
  justify-content: flex-end;
  gap: 12px;
}

.traffic-whitelists__tabs {
  display: flex;
  gap: 6px;
  margin-bottom: 16px;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.traffic-whitelists__tabs button {
  padding: 10px 16px;
  color: var(--el-text-color-secondary);
  cursor: pointer;
  background: transparent;
  border: 0;
  border-bottom: 2px solid transparent;
}

.traffic-whitelists__tabs button[aria-current='page'] {
  color: var(--el-color-primary);
  border-bottom-color: var(--el-color-primary);
}

.traffic-whitelists__filters {
  display: grid;
  grid-template-columns: minmax(240px, 1fr) 180px auto;
  gap: 10px;
  margin-bottom: 16px;
}

.traffic-whitelists__filters input,
.traffic-whitelists__filters select {
  min-height: 34px;
  padding: 0 10px;
  color: var(--el-text-color-primary);
  background: var(--el-bg-color);
  border: 1px solid var(--el-border-color);
  border-radius: 4px;
}

.traffic-whitelists__loading {
  display: grid;
  min-height: 300px;
  place-items: center;
  color: var(--el-text-color-secondary);
}

.traffic-whitelists__panel {
  display: grid;
  gap: 14px;
}

.traffic-whitelists__table-wrap {
  overflow-x: auto;
}

.traffic-whitelists__table {
  width: 100%;
  text-align: left;
  border-collapse: collapse;
}

.traffic-whitelists__table th,
.traffic-whitelists__table td {
  padding: 10px 12px;
  white-space: nowrap;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.traffic-whitelists__table th {
  font-weight: 500;
  color: var(--el-text-color-secondary);
  background: var(--el-fill-color-lighter);
}

.traffic-whitelists__pagination {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
}

@media (width <= 900px) {
  .traffic-whitelists__header,
  .traffic-whitelists__tabs {
    flex-wrap: wrap;
  }

  .traffic-whitelists__filters {
    grid-template-columns: 1fr;
  }
}
</style>
