<script setup lang="ts">
import { reactive, ref } from 'vue'
import { ElAlert, ElButton, ElTag } from 'element-plus'

import { ContentWrap } from '@/components/ContentWrap'
import { useI18n } from '@/hooks/web/useI18n'
import {
  getTrafficEngines,
  getTrafficProtocolList,
  getTrafficRule,
  searchTrafficRules
} from '@/api/traffic/control'
import type {
  TrafficEngine,
  TrafficProtocol,
  TrafficRule,
  TrafficRuleSearchRequest
} from '@/api/traffic/types/control'
import { useSilentRefresh } from './composables/useSilentRefresh'
import type { RefreshMode } from './composables/useSilentRefresh'

defineOptions({ name: 'TrafficEngineRules' })

type WorkspaceTab = 'engines' | 'protocols' | 'rules'

interface RuleFilters {
  keyword: string
  category: string
  riskLevel: string
  enabled: '' | 'true' | 'false'
}

const { t } = useI18n()
const activeTab = ref<WorkspaceTab>('engines')
const engines = ref<TrafficEngine[]>([])
const protocols = ref<TrafficProtocol[]>([])
const rules = ref<TrafficRule[]>([])
const ruleTotal = ref(0)
const rulePage = ref(1)
const rulePageSize = ref(20)
const detail = ref<TrafficRule | null>(null)
const detailLoading = ref(false)
const errors = reactive<Record<WorkspaceTab, boolean>>({
  engines: false,
  protocols: false,
  rules: false
})
const filters = reactive<RuleFilters>({
  keyword: '',
  category: '',
  riskLevel: '',
  enabled: ''
})

const buildRuleSearch = (): TrafficRuleSearchRequest => ({
  page: rulePage.value,
  pageSize: rulePageSize.value,
  keyword: filters.keyword.trim(),
  category: filters.category.trim(),
  riskLevel: filters.riskLevel.trim(),
  enabled: filters.enabled === '' ? undefined : filters.enabled === 'true'
})

const load = async (mode: RefreshMode): Promise<void> => {
  const feedback: RequestFeedback = mode === 'silent' ? 'silent' : 'default'
  const tab = activeTab.value
  try {
    if (tab === 'engines') {
      engines.value = (await getTrafficEngines(feedback)).data
    } else if (tab === 'protocols') {
      protocols.value = (await getTrafficProtocolList(feedback)).data
    } else {
      const response = await searchTrafficRules(buildRuleSearch(), feedback)
      rules.value = response.data.rows
      ruleTotal.value = response.data.total
      rulePage.value = response.data.page
      rulePageSize.value = response.data.pageSize
    }
    errors[tab] = false
  } catch {
    errors[tab] = true
  }
}

const { initialLoading, manualRefreshing, silentRefreshing, refresh } = useSilentRefresh({
  task: load
})

const selectTab = async (tab: WorkspaceTab) => {
  if (activeTab.value === tab) return
  activeTab.value = tab
  await refresh()
}

const searchRules = async () => {
  rulePage.value = 1
  await refresh()
}

const nextRulePage = async () => {
  if (rulePage.value * rulePageSize.value >= ruleTotal.value) return
  rulePage.value += 1
  await refresh()
}

const previousRulePage = async () => {
  if (rulePage.value <= 1) return
  rulePage.value -= 1
  await refresh()
}

const openRule = async (row: TrafficRule) => {
  detailLoading.value = true
  detail.value = null
  try {
    detail.value = (await getTrafficRule(row.sid, 'default')).data
  } finally {
    detailLoading.value = false
  }
}
</script>

<template>
  <ContentWrap :title="t('traffic.control.title')">
    <template #header>
      <div class="traffic-control__header">
        <span v-if="silentRefreshing" data-testid="control-silent">
          {{ t('traffic.analytics.silentRefreshing') }}
        </span>
        <ElButton data-testid="control-refresh" :loading="manualRefreshing" @click="refresh">
          {{ t('common.refresh') }}
        </ElButton>
      </div>
    </template>

    <nav class="traffic-control__tabs" aria-label="Traffic control views">
      <button
        data-testid="tab-engines"
        :aria-current="activeTab === 'engines' ? 'page' : undefined"
        @click="selectTab('engines')"
      >
        {{ t('traffic.control.engines') }}
      </button>
      <button
        data-testid="tab-protocols"
        :aria-current="activeTab === 'protocols' ? 'page' : undefined"
        @click="selectTab('protocols')"
      >
        {{ t('traffic.control.protocols') }}
      </button>
      <button
        data-testid="tab-rules"
        :aria-current="activeTab === 'rules' ? 'page' : undefined"
        @click="selectTab('rules')"
      >
        {{ t('traffic.control.rules') }}
      </button>
    </nav>

    <div v-if="initialLoading" class="traffic-control__loading" data-testid="control-loading">
      {{ t('traffic.control.loading') }}
    </div>

    <section v-else-if="activeTab === 'engines'" class="traffic-control__panel">
      <ElAlert
        v-if="errors.engines"
        data-testid="engine-error"
        type="warning"
        :closable="false"
        :title="t('traffic.control.engineLoadFailed')"
      />
      <div v-if="engines.length" class="traffic-control__cards">
        <article v-for="engine in engines" :key="engine.id">
          <header>
            <strong>{{ engine.label }}</strong>
            <ElTag :type="engine.enabled ? 'success' : 'info'">
              {{ engine.enabled ? t('common.enabled') : t('common.disabled') }}
            </ElTag>
          </header>
          <p>{{ engine.description || '-' }}</p>
          <dl>
            <div
              ><dt>ID</dt><dd>{{ engine.id }}</dd></div
            >
            <div
              ><dt>{{ t('traffic.control.binding') }}</dt
              ><dd>{{ engine.bindingSource }} / {{ engine.bindingKey }}</dd></div
            >
            <div v-if="engine.syncInfoType"
              ><dt>{{ t('traffic.control.syncType') }}</dt
              ><dd>{{ engine.syncInfoType }}</dd></div
            >
            <div
              ><dt>{{ t('traffic.control.writable') }}</dt
              ><dd>{{ engine.writable ? t('common.true') : t('common.false') }}</dd></div
            >
          </dl>
          <p v-if="!engine.writable && engine.readOnlyReason" class="traffic-control__reason">
            {{ engine.readOnlyReason }}
          </p>
        </article>
      </div>
      <p v-else-if="!errors.engines" data-testid="control-empty">{{ t('common.noData') }}</p>
    </section>

    <section v-else-if="activeTab === 'protocols'" class="traffic-control__panel">
      <ElAlert
        v-if="errors.protocols"
        data-testid="protocol-error"
        type="warning"
        :closable="false"
        :title="t('traffic.control.protocolLoadFailed')"
      />
      <div v-if="protocols.length" class="traffic-control__table-wrap">
        <table class="traffic-control__table">
          <thead>
            <tr>
              <th>{{ t('traffic.control.protocol') }}</th>
              <th>{{ t('traffic.control.layer') }}</th>
              <th>{{ t('traffic.control.description') }}</th>
              <th>{{ t('common.state') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="protocol in protocols" :key="protocol.id">
              <td
                >{{ protocol.displayName }} <code>{{ protocol.name }}</code></td
              >
              <td>{{ protocol.layer || '-' }}</td>
              <td>{{ protocol.description || '-' }}</td>
              <td>
                <ElTag :type="protocol.enabled ? 'success' : 'info'">
                  {{ protocol.enabled ? t('common.enabled') : t('common.disabled') }}
                </ElTag>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <p v-else-if="!errors.protocols" data-testid="control-empty">{{ t('common.noData') }}</p>
    </section>

    <section v-else class="traffic-control__panel">
      <ElAlert
        v-if="errors.rules"
        data-testid="rule-error"
        type="warning"
        :closable="false"
        :title="t('traffic.control.ruleLoadFailed')"
      />
      <div class="traffic-control__filters">
        <input
          v-model="filters.keyword"
          data-testid="rule-keyword"
          :placeholder="t('traffic.control.keyword')"
        />
        <input
          v-model="filters.category"
          data-testid="rule-category"
          :placeholder="t('traffic.control.category')"
        />
        <input
          v-model="filters.riskLevel"
          data-testid="rule-risk"
          :placeholder="t('traffic.control.riskLevel')"
        />
        <select v-model="filters.enabled" data-testid="rule-enabled">
          <option value="">{{ t('common.all') }}</option>
          <option value="true">{{ t('common.enabled') }}</option>
          <option value="false">{{ t('common.disabled') }}</option>
        </select>
        <ElButton data-testid="rule-search" type="primary" @click="searchRules">
          {{ t('common.query') }}
        </ElButton>
      </div>

      <div v-if="rules.length" class="traffic-control__table-wrap">
        <table class="traffic-control__table">
          <thead>
            <tr>
              <th>SID / GID</th>
              <th>{{ t('common.name') }}</th>
              <th>{{ t('traffic.control.category') }}</th>
              <th>{{ t('traffic.control.riskLevel') }}</th>
              <th>{{ t('traffic.control.hitCount') }}</th>
              <th>{{ t('common.state') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in rules" :key="row.sid">
              <td>
                <button :data-testid="`rule-${row.sid}`" @click="openRule(row)">
                  {{ row.sid }} / {{ row.gid }}
                </button>
              </td>
              <td>{{ row.name }}</td>
              <td>{{ row.category || '-' }}</td>
              <td>{{ row.riskLevel || '-' }}</td>
              <td>{{ row.hitCount }}</td>
              <td>{{ row.enabled ? t('common.enabled') : t('common.disabled') }}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <p v-else-if="!errors.rules" data-testid="control-empty">{{ t('common.noData') }}</p>
      <footer class="traffic-control__pagination">
        <span
          >{{ ruleTotal }} · {{ rulePage }} /
          {{ Math.max(1, Math.ceil(ruleTotal / rulePageSize)) }}</span
        >
        <ElButton data-testid="rule-previous" :disabled="rulePage <= 1" @click="previousRulePage">
          {{ t('common.prevLabel') }}
        </ElButton>
        <ElButton
          data-testid="rule-next"
          :disabled="rulePage * rulePageSize >= ruleTotal"
          @click="nextRulePage"
        >
          {{ t('common.nextLabel') }}
        </ElButton>
      </footer>
    </section>
  </ContentWrap>

  <aside v-if="detailLoading || detail" class="traffic-control__detail" data-testid="rule-detail">
    <template v-if="detail">
      <header
        ><strong>{{ detail.name }}</strong
        ><button @click="detail = null">×</button></header
      >
      <dl>
        <div
          ><dt>SID / GID</dt><dd>{{ detail.sid }} / {{ detail.gid }}</dd></div
        >
        <div
          ><dt>{{ t('traffic.control.source') }}</dt
          ><dd>{{ detail.source || '-' }}</dd></div
        >
        <div
          ><dt>{{ t('traffic.control.detail') }}</dt
          ><dd>
            <pre>{{ detail.detail }}</pre>
          </dd></div
        >
      </dl>
    </template>
    <span v-else>{{ t('traffic.control.loading') }}</span>
  </aside>
</template>

<style scoped lang="less">
.traffic-control__header {
  display: flex;
  flex: 1;
  align-items: center;
  justify-content: flex-end;
  gap: 12px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.traffic-control__tabs {
  display: flex;
  gap: 6px;
  margin-bottom: 16px;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.traffic-control__tabs button {
  padding: 10px 16px;
  color: var(--el-text-color-secondary);
  cursor: pointer;
  background: transparent;
  border: 0;
  border-bottom: 2px solid transparent;
}

.traffic-control__tabs button[aria-current='page'] {
  color: var(--el-color-primary);
  border-bottom-color: var(--el-color-primary);
}

.traffic-control__loading {
  display: grid;
  min-height: 300px;
  place-items: center;
  color: var(--el-text-color-secondary);
}

.traffic-control__panel {
  display: grid;
  gap: 14px;
}

.traffic-control__cards {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 12px;
}

.traffic-control__cards > article {
  padding: 16px;
  background: var(--el-bg-color);
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 8px;
}

.traffic-control__cards header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.traffic-control__cards dl,
.traffic-control__detail dl {
  display: grid;
  gap: 8px;
}

.traffic-control__cards dl div,
.traffic-control__detail dl div {
  display: grid;
  grid-template-columns: minmax(100px, 0.35fr) 1fr;
  gap: 12px;
}

.traffic-control__cards dt,
.traffic-control__detail dt {
  color: var(--el-text-color-secondary);
}

.traffic-control__cards dd,
.traffic-control__detail dd {
  min-width: 0;
  margin: 0;
}

.traffic-control__reason {
  padding: 8px;
  color: var(--el-color-warning-dark-2);
  background: var(--el-color-warning-light-9);
  border-radius: 4px;
}

.traffic-control__filters {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr)) auto;
  gap: 10px;
}

.traffic-control__filters input,
.traffic-control__filters select {
  min-height: 34px;
  padding: 0 10px;
  color: var(--el-text-color-primary);
  background: var(--el-bg-color);
  border: 1px solid var(--el-border-color);
  border-radius: 4px;
}

.traffic-control__table-wrap {
  overflow-x: auto;
}

.traffic-control__table {
  width: 100%;
  text-align: left;
  border-collapse: collapse;
}

.traffic-control__table th,
.traffic-control__table td {
  padding: 10px 12px;
  white-space: nowrap;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.traffic-control__table th {
  font-weight: 500;
  color: var(--el-text-color-secondary);
  background: var(--el-fill-color-lighter);
}

.traffic-control__table button {
  padding: 0;
  color: var(--el-color-primary);
  cursor: pointer;
  background: transparent;
  border: 0;
}

.traffic-control__pagination {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
}

.traffic-control__detail {
  position: fixed;
  top: 0;
  right: 0;
  z-index: 3000;
  width: min(560px, 92vw);
  height: 100vh;
  padding: 20px;
  overflow: auto;
  background: var(--el-bg-color);
  box-shadow: var(--el-box-shadow-dark);
}

.traffic-control__detail header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.traffic-control__detail header button {
  font-size: 24px;
  cursor: pointer;
  background: transparent;
  border: 0;
}

.traffic-control__detail pre {
  overflow-wrap: anywhere;
  white-space: pre-wrap;
}

@media (width <= 900px) {
  .traffic-control__filters {
    grid-template-columns: 1fr;
  }

  .traffic-control__header,
  .traffic-control__tabs {
    flex-wrap: wrap;
  }
}
</style>
