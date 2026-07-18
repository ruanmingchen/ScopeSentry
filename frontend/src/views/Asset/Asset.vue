<script setup lang="ts">
import { useI18n } from '@/hooks/web/useI18n'
import features from '@/config/features'
import { ElButton, ElTabPane, ElTabs, ElTag } from 'element-plus'
import { nextTick, onMounted, onUpdated, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getProjectAllApi } from '@/api/project'
import { getTaskNamesApi } from '@/api/task'
import AssetInfo2 from './components/AssetInfo2.vue'
import IP from './components/IP.vue'
import RootDomain from './components/RootDomain.vue'
import Subdomain from './components/Subdomain.vue'
import URL from './components/URL.vue'
import APP from './components/APP.vue'
import MP from './components/MP.vue'
import vul from './components/vul.vue'
import Crawler from './components/Crawler.vue'
import SensitiveInformation from './components/SensitiveInformation.vue'
import DirScan from './components/DirScan.vue'
import SubdomainTakeover from './components/SubdomainTakeover.vue'
import PageMonitoring from './components/PageMonitoring.vue'
import {
  mergeAssetNavigationQuery,
  resolveAssetNavigation,
  type AssetNavigationSelection,
  type AssetSection,
  type ExternalAssetTab,
  type WebRiskTab
} from './assetNavigation'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()

interface Project {
  value: string
  label: string
  children?: Project[]
}
const projectList = reactive<Project[]>([])
const getProjectList = async () => {
  const res = await getProjectAllApi()
  res.data.list.forEach((item: Project) => {
    projectList.push(item)
  })
}
getProjectList()

interface TaskNameData {
  id: string
  name: string
}
const taskList = reactive<TaskNameData[]>([])
const getTaskList = async () => {
  const res = await getTaskNamesApi()
  taskList.splice(0, taskList.length, ...(res.data || []))
}
getTaskList()

const activeSection = ref<AssetSection>('external-assets')
const externalAssetTab = ref<ExternalAssetTab>('overview')
const webRiskTab = ref<WebRiskTab>('vulnerability')

const applySelection = (selection: AssetNavigationSelection) => {
  activeSection.value = selection.section
  if (selection.section === 'external-assets') externalAssetTab.value = selection.tab
  else webRiskTab.value = selection.tab
}

const replaceSelection = (selection: AssetNavigationSelection) =>
  router.replace({
    path: route.path,
    query: mergeAssetNavigationQuery(route.query, selection)
  })

type TabsInstance = InstanceType<typeof ElTabs> & { $el: HTMLElement }

const sectionTabsRef = ref<TabsInstance>()
const externalTabsRef = ref<TabsInstance>()
const webRiskTabsRef = ref<TabsInstance>()

const setTablistLabel = (tabs: TabsInstance | undefined, label: string) => {
  const tablist = (tabs?.$el as HTMLElement | undefined)?.querySelector<HTMLElement>(
    '[role="tablist"]'
  )
  tablist?.setAttribute('aria-label', label)
}

const labelTablists = () => {
  setTablistLabel(sectionTabsRef.value, t('assetNavigation.sectionTablistLabel'))
  setTablistLabel(externalTabsRef.value, t('assetNavigation.resultTablistLabel'))
  setTablistLabel(webRiskTabsRef.value, t('assetNavigation.resultTablistLabel'))
}

const recalculateLayout = async () => {
  await nextTick()
  labelTablists()
  window.dispatchEvent(new Event('resize'))
}

watch(
  () => [route.query.section, route.query.tab],
  ([section, tab]) => {
    applySelection(resolveAssetNavigation(section, tab))
    void recalculateLayout()
  },
  { immediate: true }
)

const handleSectionChange = (section: string | number) => {
  const nextSection = section as AssetSection
  const selection: AssetNavigationSelection =
    nextSection === 'external-assets'
      ? { section: 'external-assets', tab: externalAssetTab.value }
      : { section: 'web-risk', tab: webRiskTab.value }
  void replaceSelection(selection)
  void recalculateLayout()
}

const handleExternalTabChange = (tab: string | number) => {
  void replaceSelection({ section: 'external-assets', tab: tab as ExternalAssetTab })
  void recalculateLayout()
}

const handleWebRiskTabChange = (tab: string | number) => {
  void replaceSelection({ section: 'web-risk', tab: tab as WebRiskTab })
  void recalculateLayout()
}

const goToMap = () => {
  window.location.href = '/map'
}

onMounted(() => void recalculateLayout())
onUpdated(labelTablists)
</script>

<template>
  <section class="asset-navigation">
    <div v-if="features.assetMapEntry" class="asset-navigation__toolbar">
      <ElButton type="primary" plain @click="goToMap">
        {{ t('assetNavigation.mapEntry') }}
      </ElButton>
    </div>

    <ElTabs
      ref="sectionTabsRef"
      v-model="activeSection"
      class="asset-navigation__sections"
      type="card"
      @tab-change="handleSectionChange"
    >
      <ElTabPane :label="t('assetNavigation.externalAssets')" name="external-assets" :lazy="false">
        <ElTabs
          ref="externalTabsRef"
          v-model="externalAssetTab"
          class="asset-navigation__results"
          @tab-change="handleExternalTabChange"
        >
          <ElTabPane :label="t('assetNavigation.overview')" name="overview" :lazy="false">
            <AssetInfo2 :projectList="projectList" :taskList="taskList" />
          </ElTabPane>
          <ElTabPane :label="t('assetNavigation.ipServices')" name="ip-services" :lazy="false">
            <IP :projectList="projectList" :taskList="taskList" />
          </ElTabPane>
          <ElTabPane :label="t('assetNavigation.rootDomains')" name="root-domains" :lazy="false">
            <RootDomain :projectList="projectList" :taskList="taskList" />
          </ElTabPane>
          <ElTabPane :label="t('assetNavigation.subdomains')" name="subdomains" :lazy="false">
            <Subdomain :projectList="projectList" :taskList="taskList" />
          </ElTabPane>
          <ElTabPane :label="t('assetNavigation.urlAssets')" name="url-assets" :lazy="false">
            <URL :projectList="projectList" :taskList="taskList" />
          </ElTabPane>
          <ElTabPane :label="t('assetNavigation.applications')" name="applications" :lazy="false">
            <APP :projectList="projectList" :taskList="taskList" />
          </ElTabPane>
          <ElTabPane :label="t('assetNavigation.miniPrograms')" name="mini-programs" :lazy="false">
            <MP :projectList="projectList" :taskList="taskList" />
          </ElTabPane>
        </ElTabs>
      </ElTabPane>

      <ElTabPane :label="t('assetNavigation.webRisk')" name="web-risk" :lazy="false">
        <ElTabs
          ref="webRiskTabsRef"
          v-model="webRiskTab"
          class="asset-navigation__results"
          @tab-change="handleWebRiskTabChange"
        >
          <ElTabPane :label="t('assetNavigation.vulnerability')" name="vulnerability" :lazy="false">
            <vul :projectList="projectList" :taskList="taskList" />
          </ElTabPane>
          <ElTabPane
            :label="t('assetNavigation.sensitiveInformation')"
            name="sensitive-information"
            :lazy="false"
          >
            <SensitiveInformation :projectList="projectList" :taskList="taskList" />
          </ElTabPane>
          <ElTabPane :label="t('assetNavigation.directories')" name="directories" :lazy="false">
            <DirScan :projectList="projectList" :taskList="taskList" />
          </ElTabPane>
          <ElTabPane
            :label="t('assetNavigation.subdomainTakeover')"
            name="subdomain-takeover"
            :lazy="false"
          >
            <SubdomainTakeover :projectList="projectList" :taskList="taskList" />
          </ElTabPane>
          <ElTabPane
            :label="t('assetNavigation.pageMonitoring')"
            name="page-monitoring"
            :lazy="false"
          >
            <PageMonitoring :projectList="projectList" :taskList="taskList" />
          </ElTabPane>
          <ElTabPane name="crawler-data" :lazy="false">
            <template #label>
              <span>{{ t('assetNavigation.crawlerData') }}</span>
              <ElTag class="asset-navigation__data-tag" size="small" type="info" effect="plain">
                {{ t('assetNavigation.detectionData') }}
              </ElTag>
            </template>
            <Crawler :projectList="projectList" :taskList="taskList" />
          </ElTabPane>
        </ElTabs>
      </ElTabPane>
    </ElTabs>
  </section>
</template>

<style scoped>
.asset-navigation {
  min-width: 0;
}

.asset-navigation__toolbar {
  display: flex;
  justify-content: flex-end;
  margin-bottom: 12px;
}

.asset-navigation__sections > :deep(.el-tabs__header) {
  margin-bottom: 12px;
}

.asset-navigation__sections > :deep(.el-tabs__header .el-tabs__item) {
  min-width: 132px;
  font-weight: 600;
  text-align: center;
}

.asset-navigation__results :deep(.el-tabs__header) {
  margin-bottom: 12px;
}

.asset-navigation__data-tag {
  margin-left: 6px;
}

.asset-navigation :deep(.el-tabs__item:focus-visible) {
  border-radius: 4px;
  outline: 2px solid var(--el-color-primary);
  outline-offset: -2px;
}

@media (width <= 1366px) {
  .asset-navigation__sections > :deep(.el-tabs__header .el-tabs__item) {
    min-width: 112px;
  }
}
</style>
