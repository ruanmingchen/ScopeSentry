<script setup lang="ts">
import { reactive, ref } from 'vue'
import { ElAlert, ElButton, ElTag } from 'element-plus'
import { useRoute, useRouter } from 'vue-router'

import { ContentWrap } from '@/components/ContentWrap'
import { useI18n } from '@/hooks/web/useI18n'
import {
  searchActiveTrafficBlocks,
  searchTrafficBlockHistory,
  searchTrafficBlocks
} from '@/api/traffic/response'
import type { TrafficBlockRecord, TrafficBlockSearchRequest } from '@/api/traffic/types/response'
import { useSilentRefresh } from './composables/useSilentRefresh'
import type { RefreshMode } from './composables/useSilentRefresh'

defineOptions({ name: 'TrafficBlocks' })

type BlockTab = 'all' | 'active' | 'history'

const normalizeIpv4 = (value: string): string | null => {
  const parts = value.trim().split('.')
  if (parts.length !== 4 || parts.some((part) => !/^\d{1,3}$/.test(part))) return null
  const octets = parts.map(Number)
  if (octets.some((part) => part > 255)) return null
  return octets.join('.')
}

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const activeTab = ref<BlockTab>('active')
const rows = ref<TrafficBlockRecord[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const loadError = ref(false)
const routeIp = typeof route.query.ip === 'string' ? normalizeIpv4(route.query.ip) : null
const filters = reactive({ ip: routeIp || '' })
const ipError = ref(false)

if (Object.keys(route.query).length) void router.replace({ path: '/traffic/blocks' })

const buildQuery = (): TrafficBlockSearchRequest => ({
  page: page.value,
  pageSize: pageSize.value,
  ip: filters.ip
})

const load = async (mode: RefreshMode): Promise<void> => {
  const feedback: RequestFeedback = mode === 'silent' ? 'silent' : 'default'
  const search =
    activeTab.value === 'all'
      ? searchTrafficBlocks
      : activeTab.value === 'active'
        ? searchActiveTrafficBlocks
        : searchTrafficBlockHistory
  try {
    const response = await search(buildQuery(), feedback)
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

const selectTab = async (tab: BlockTab) => {
  if (activeTab.value === tab) return
  activeTab.value = tab
  page.value = 1
  await refresh()
}

const search = async () => {
  const value = filters.ip.trim()
  const normalized = value ? normalizeIpv4(value) : ''
  ipError.value = normalized === null
  if (ipError.value) return
  filters.ip = normalized || ''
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
  <ContentWrap :title="t('traffic.blocks.title')">
    <template #header>
      <div class="traffic-blocks__header">
        <span v-if="silentRefreshing" data-testid="blocks-silent">
          {{ t('traffic.analytics.silentRefreshing') }}
        </span>
        <ElButton data-testid="blocks-refresh" :loading="manualRefreshing" @click="refresh">
          {{ t('common.refresh') }}
        </ElButton>
      </div>
    </template>

    <nav class="traffic-blocks__tabs" aria-label="Traffic response views">
      <button
        data-testid="tab-active-blocks"
        :aria-current="activeTab === 'active' ? 'page' : undefined"
        @click="selectTab('active')"
      >
        {{ t('traffic.blocks.active') }}
      </button>
      <button
        data-testid="tab-block-history"
        :aria-current="activeTab === 'history' ? 'page' : undefined"
        @click="selectTab('history')"
      >
        {{ t('traffic.blocks.history') }}
      </button>
      <button
        data-testid="tab-all-blocks"
        :aria-current="activeTab === 'all' ? 'page' : undefined"
        @click="selectTab('all')"
      >
        {{ t('common.all') }}
      </button>
    </nav>

    <div class="traffic-blocks__filters">
      <div>
        <input
          v-model="filters.ip"
          data-testid="block-ip"
          :aria-invalid="ipError"
          :placeholder="t('traffic.blocks.ipPlaceholder')"
          @input="ipError = false"
        />
        <p v-if="ipError" data-testid="block-ip-error">{{ t('traffic.blocks.invalidIp') }}</p>
      </div>
      <ElButton data-testid="block-search" type="primary" @click="search">
        {{ t('common.query') }}
      </ElButton>
    </div>

    <div v-if="initialLoading" class="traffic-blocks__loading" data-testid="blocks-loading">
      {{ t('traffic.blocks.loading') }}
    </div>
    <section v-else class="traffic-blocks__panel">
      <ElAlert
        v-if="loadError"
        data-testid="blocks-error"
        type="warning"
        :closable="false"
        :title="t('traffic.blocks.loadFailed')"
      />
      <div v-if="rows.length" class="traffic-blocks__table-wrap">
        <table class="traffic-blocks__table">
          <thead>
            <tr>
              <th>IP</th>
              <th>{{ t('common.state') }}</th>
              <th>{{ t('traffic.blocks.executionState') }}</th>
              <th>{{ t('traffic.blocks.reason') }}</th>
              <th>{{ t('traffic.blocks.operator') }}</th>
              <th>SID</th>
              <th>{{ t('traffic.blocks.startedAt') }}</th>
              <th>{{ t('traffic.blocks.endedAt') }}</th>
              <th>Alert ID</th>
              <th>{{ t('traffic.blocks.policyName') }}</th>
              <th>{{ t('traffic.blocks.sourceLocation') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in rows" :key="row.id">
              <td>{{ row.ip }}</td>
              <td>
                <ElTag :type="row.active ? 'warning' : 'info'">
                  {{ row.active ? t('traffic.blocks.active') : t('traffic.blocks.inactive') }}
                </ElTag>
              </td>
              <td>{{ row.executionState }}</td>
              <td>{{ row.reason || '-' }}</td>
              <td>{{ row.operator || '-' }}</td>
              <td>{{ row.sid }}</td>
              <td>{{ row.startedAt }}</td>
              <td>{{ row.endedAt || '-' }}</td>
              <td>{{ row.alertId || '-' }}</td>
              <td>{{ row.policyName || '-' }}</td>
              <td>{{ row.sourceLocation || '-' }}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <p v-else-if="!loadError" data-testid="blocks-empty">{{ t('common.noData') }}</p>
      <footer class="traffic-blocks__pagination">
        <span>{{ total }} · {{ page }} / {{ Math.max(1, Math.ceil(total / pageSize)) }}</span>
        <ElButton data-testid="block-previous" :disabled="page <= 1" @click="previousPage">
          {{ t('common.prevLabel') }}
        </ElButton>
        <ElButton data-testid="block-next" :disabled="page * pageSize >= total" @click="nextPage">
          {{ t('common.nextLabel') }}
        </ElButton>
      </footer>
    </section>
  </ContentWrap>
</template>

<style scoped lang="less">
.traffic-blocks__header {
  display: flex;
  flex: 1;
  align-items: center;
  justify-content: flex-end;
  gap: 12px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.traffic-blocks__tabs {
  display: flex;
  gap: 6px;
  margin-bottom: 16px;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.traffic-blocks__tabs button {
  padding: 10px 16px;
  color: var(--el-text-color-secondary);
  cursor: pointer;
  background: transparent;
  border: 0;
  border-bottom: 2px solid transparent;
}

.traffic-blocks__tabs button[aria-current='page'] {
  color: var(--el-color-primary);
  border-bottom-color: var(--el-color-primary);
}

.traffic-blocks__filters {
  display: grid;
  grid-template-columns: minmax(240px, 1fr) auto;
  gap: 10px;
  margin-bottom: 16px;
}

.traffic-blocks__filters input {
  width: 100%;
  min-height: 34px;
  padding: 0 10px;
  color: var(--el-text-color-primary);
  background: var(--el-bg-color);
  border: 1px solid var(--el-border-color);
  border-radius: 4px;
  box-sizing: border-box;
}

.traffic-blocks__filters p {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--el-color-danger);
}

.traffic-blocks__loading {
  display: grid;
  min-height: 300px;
  place-items: center;
  color: var(--el-text-color-secondary);
}

.traffic-blocks__panel {
  display: grid;
  gap: 14px;
}

.traffic-blocks__table-wrap {
  overflow-x: auto;
}

.traffic-blocks__table {
  width: 100%;
  text-align: left;
  border-collapse: collapse;
}

.traffic-blocks__table th,
.traffic-blocks__table td {
  padding: 10px 12px;
  white-space: nowrap;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.traffic-blocks__table th {
  font-weight: 500;
  color: var(--el-text-color-secondary);
  background: var(--el-fill-color-lighter);
}

.traffic-blocks__pagination {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
}

@media (width <= 900px) {
  .traffic-blocks__header,
  .traffic-blocks__tabs {
    flex-wrap: wrap;
  }

  .traffic-blocks__filters {
    grid-template-columns: 1fr;
  }
}
</style>
