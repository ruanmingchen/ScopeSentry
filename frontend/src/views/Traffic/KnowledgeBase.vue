<script setup lang="ts">
import { reactive, ref } from 'vue'
import { ElAlert, ElButton, ElTag } from 'element-plus'

import { ContentWrap } from '@/components/ContentWrap'
import { useI18n } from '@/hooks/web/useI18n'
import { getTrafficKnowledgePackages, getTrafficTempRules } from '@/api/traffic/control'
import type { TrafficKnowledgePackage, TrafficTempRule } from '@/api/traffic/types/control'
import { useSilentRefresh } from './composables/useSilentRefresh'
import type { RefreshMode } from './composables/useSilentRefresh'

defineOptions({ name: 'TrafficKnowledgeBase' })

type KnowledgeTab = 'packages' | 'tempRules'

const { t } = useI18n()
const activeTab = ref<KnowledgeTab>('packages')
const packages = ref<TrafficKnowledgePackage[]>([])
const tempRules = ref<TrafficTempRule[]>([])
const errors = reactive<Record<KnowledgeTab, boolean>>({
  packages: false,
  tempRules: false
})

const load = async (mode: RefreshMode): Promise<void> => {
  const feedback: RequestFeedback = mode === 'silent' ? 'silent' : 'default'
  const tab = activeTab.value
  try {
    if (tab === 'packages') {
      packages.value = (await getTrafficKnowledgePackages(feedback)).data
    } else {
      tempRules.value = (await getTrafficTempRules(feedback)).data
    }
    errors[tab] = false
  } catch {
    errors[tab] = true
  }
}

const { initialLoading, manualRefreshing, silentRefreshing, refresh } = useSilentRefresh({
  task: load
})

const selectTab = async (tab: KnowledgeTab) => {
  if (activeTab.value === tab) return
  activeTab.value = tab
  await refresh()
}
</script>

<template>
  <ContentWrap :title="t('traffic.knowledge.title')">
    <template #header>
      <div class="traffic-knowledge__header">
        <span v-if="silentRefreshing" data-testid="knowledge-silent">
          {{ t('traffic.analytics.silentRefreshing') }}
        </span>
        <ElButton data-testid="knowledge-refresh" :loading="manualRefreshing" @click="refresh">
          {{ t('common.refresh') }}
        </ElButton>
      </div>
    </template>

    <nav class="traffic-knowledge__tabs" aria-label="Traffic knowledge views">
      <button
        data-testid="tab-packages"
        :aria-current="activeTab === 'packages' ? 'page' : undefined"
        @click="selectTab('packages')"
      >
        {{ t('traffic.knowledge.packages') }}
      </button>
      <button
        data-testid="tab-temp-rules"
        :aria-current="activeTab === 'tempRules' ? 'page' : undefined"
        @click="selectTab('tempRules')"
      >
        {{ t('traffic.knowledge.tempRules') }}
      </button>
    </nav>

    <div v-if="initialLoading" class="traffic-knowledge__loading" data-testid="knowledge-loading">
      {{ t('traffic.knowledge.loading') }}
    </div>

    <section v-else-if="activeTab === 'packages'" class="traffic-knowledge__panel">
      <ElAlert
        v-if="errors.packages"
        data-testid="package-error"
        type="warning"
        :closable="false"
        :title="t('traffic.knowledge.packageLoadFailed')"
      />
      <div v-if="packages.length" class="traffic-knowledge__table-wrap">
        <table class="traffic-knowledge__table">
          <thead>
            <tr>
              <th>{{ t('traffic.knowledge.filename') }}</th>
              <th>{{ t('traffic.knowledge.type') }}</th>
              <th>{{ t('traffic.knowledge.ruleCount') }}</th>
              <th>{{ t('common.state') }}</th>
              <th>{{ t('traffic.knowledge.updatedAt') }}</th>
              <th>{{ t('traffic.control.writable') }}</th>
              <th>{{ t('traffic.knowledge.description') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in packages" :key="item.id">
              <td>{{ item.filename }}</td>
              <td
                >{{ item.typeLabel }} <code>{{ item.type }}</code></td
              >
              <td>{{ item.ruleCount }}</td>
              <td>
                <ElTag :type="item.enabled ? 'success' : 'info'">
                  {{ item.status }} ·
                  {{ item.enabled ? t('common.enabled') : t('common.disabled') }}
                </ElTag>
              </td>
              <td>{{ item.updatedAt }}</td>
              <td>
                {{
                  item.writable ? t('traffic.knowledge.writable') : t('traffic.knowledge.readOnly')
                }}
              </td>
              <td>{{ item.description || '-' }}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <p v-else-if="!errors.packages" data-testid="knowledge-empty">
        {{ t('common.noData') }}
      </p>
    </section>

    <section v-else class="traffic-knowledge__panel">
      <ElAlert
        v-if="errors.tempRules"
        data-testid="temp-rule-error"
        type="warning"
        :closable="false"
        :title="t('traffic.knowledge.tempRuleLoadFailed')"
      />
      <div v-if="tempRules.length" class="traffic-knowledge__table-wrap">
        <table class="traffic-knowledge__table">
          <thead>
            <tr>
              <th>ID</th>
              <th>{{ t('traffic.knowledge.info') }}</th>
              <th>{{ t('traffic.knowledge.protocol') }}</th>
              <th>{{ t('traffic.knowledge.port') }}</th>
              <th>{{ t('traffic.knowledge.remark') }}</th>
              <th>{{ t('common.state') }}</th>
              <th>{{ t('traffic.knowledge.updatedAt') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in tempRules" :key="item.id">
              <td>{{ item.id }}</td>
              <td>{{ item.info }}</td>
              <td>{{ item.protocol }}</td>
              <td>{{ item.port || '-' }}</td>
              <td>{{ item.remark || '-' }}</td>
              <td>
                <div class="traffic-knowledge__states">
                  <ElTag :type="item.enabled ? 'success' : 'info'">
                    {{ item.enabled ? t('common.enabled') : t('common.disabled') }}
                  </ElTag>
                  <ElTag v-if="item.deleted" type="danger">
                    {{ t('traffic.knowledge.deleted') }}
                  </ElTag>
                </div>
              </td>
              <td>{{ item.updatedAt }}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <p v-else-if="!errors.tempRules" data-testid="knowledge-empty">
        {{ t('common.noData') }}
      </p>
    </section>
  </ContentWrap>
</template>

<style scoped lang="less">
.traffic-knowledge__header {
  display: flex;
  font-size: 12px;
  color: var(--el-text-color-secondary);
  flex: 1;
  align-items: center;
  justify-content: flex-end;
  gap: 12px;
}

.traffic-knowledge__tabs {
  display: flex;
  gap: 6px;
  margin-bottom: 16px;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.traffic-knowledge__tabs button {
  padding: 10px 16px;
  color: var(--el-text-color-secondary);
  cursor: pointer;
  background: transparent;
  border: 0;
  border-bottom: 2px solid transparent;
}

.traffic-knowledge__tabs button[aria-current='page'] {
  color: var(--el-color-primary);
  border-bottom-color: var(--el-color-primary);
}

.traffic-knowledge__loading {
  display: grid;
  min-height: 300px;
  place-items: center;
  color: var(--el-text-color-secondary);
}

.traffic-knowledge__panel {
  display: grid;
  gap: 14px;
}

.traffic-knowledge__table-wrap {
  overflow-x: auto;
}

.traffic-knowledge__table {
  width: 100%;
  text-align: left;
  border-collapse: collapse;
}

.traffic-knowledge__table th,
.traffic-knowledge__table td {
  padding: 10px 12px;
  white-space: nowrap;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.traffic-knowledge__table th {
  font-weight: 500;
  color: var(--el-text-color-secondary);
  background: var(--el-fill-color-lighter);
}

.traffic-knowledge__states {
  display: flex;
  gap: 6px;
}

@media (width <= 900px) {
  .traffic-knowledge__header,
  .traffic-knowledge__tabs {
    flex-wrap: wrap;
  }
}
</style>
