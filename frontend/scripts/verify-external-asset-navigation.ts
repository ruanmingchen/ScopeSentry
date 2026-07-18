import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import features from '../src/config/features'
import en from '../src/locales/en'
import zhCN from '../src/locales/zh-CN'
import {
  ASSET_TABS_BY_SECTION,
  DEFAULT_ASSET_NAVIGATION,
  TASK_RESULT_DESTINATIONS,
  mergeAssetNavigationQuery,
  resolveAssetNavigation
} from '../src/views/Asset/assetNavigation'

assert.deepEqual(resolveAssetNavigation(undefined, undefined), DEFAULT_ASSET_NAVIGATION)
assert.deepEqual(resolveAssetNavigation('web-risk', undefined), {
  section: 'web-risk',
  tab: 'vulnerability'
})
assert.deepEqual(resolveAssetNavigation(undefined, 'url-assets'), {
  section: 'external-assets',
  tab: 'url-assets'
})
assert.deepEqual(resolveAssetNavigation('web-risk', 'page-monitoring'), {
  section: 'web-risk',
  tab: 'page-monitoring'
})
assert.deepEqual(resolveAssetNavigation('external-assets', 'vulnerability'), {
  section: 'external-assets',
  tab: 'overview'
})
assert.deepEqual(resolveAssetNavigation(['web-risk'], 'vulnerability'), DEFAULT_ASSET_NAVIGATION)
assert.deepEqual(resolveAssetNavigation('bad', 'bad'), DEFAULT_ASSET_NAVIGATION)

assert.equal(
  Object.values(ASSET_TABS_BY_SECTION).flat().length,
  13,
  'exactly 13 business tabs must be declared'
)
assert.equal(
  new Set(Object.values(ASSET_TABS_BY_SECTION).flat()).size,
  13,
  'tab keys must be globally unique'
)
assert.deepEqual(TASK_RESULT_DESTINATIONS.externalAssets, {
  section: 'external-assets',
  tab: 'overview'
})
assert.deepEqual(TASK_RESULT_DESTINATIONS.webRisk, {
  section: 'web-risk',
  tab: 'vulnerability'
})

assert.deepEqual(
  mergeAssetNavigationQuery(
    { task: 'task & one', source: 'sso', filter: ['a', 'b'], nullable: null },
    TASK_RESULT_DESTINATIONS.webRisk
  ),
  {
    task: 'task & one',
    source: 'sso',
    filter: ['a', 'b'],
    nullable: null,
    section: 'web-risk',
    tab: 'vulnerability'
  }
)

assert.equal(features.assetMapEntry, false)
assert.equal(zhCN.router.externalAssetWebRisk, '外部资产与网站风险')
assert.equal(en.router.externalAssetWebRisk, 'External Assets & Web Risk')
assert.equal(zhCN.task.externalAssetResults, '外部资产结果')
assert.equal(zhCN.task.webRiskResults, '网站风险结果')
assert.equal(en.task.externalAssetResults, 'External Asset Results')
assert.equal(en.task.webRiskResults, 'Web Risk Results')

const navigationLocaleKeys = [
  'externalAssets',
  'webRisk',
  'overview',
  'ipServices',
  'rootDomains',
  'subdomains',
  'urlAssets',
  'applications',
  'miniPrograms',
  'vulnerability',
  'sensitiveInformation',
  'directories',
  'subdomainTakeover',
  'pageMonitoring',
  'crawlerData',
  'detectionData',
  'sectionTablistLabel',
  'resultTablistLabel',
  'mapEntry'
] as const
for (const key of navigationLocaleKeys) {
  assert.ok(zhCN.assetNavigation[key], `missing zh-CN assetNavigation.${key}`)
  assert.ok(en.assetNavigation[key], `missing en assetNavigation.${key}`)
}

const taskVuePath = fileURLToPath(new URL('../src/views/Task/Task.vue', import.meta.url))
const taskSource = readFileSync(taskVuePath, 'utf8')
assert.match(taskSource, /TASK_RESULT_DESTINATIONS/)
assert.match(taskSource, /task\.externalAssetResults/)
assert.match(taskSource, /task\.webRiskResults/)
assert.doesNotMatch(taskSource, /\/asset-information\/index\?task=\$\{/)

const appViewPath = fileURLToPath(new URL('../src/layout/components/AppView.vue', import.meta.url))
const appViewSource = readFileSync(appViewPath, 'utf8')
assert.match(appViewSource, /:key="getRouteViewKey\(route\)"/)
assert.match(
  appViewSource,
  /route\.name === 'Asset-Information'\s*\? route\.path\s*:\s*route\.fullPath/,
  'asset query changes must preserve the mounted route component'
)

const assetVuePath = fileURLToPath(new URL('../src/views/Asset/Asset.vue', import.meta.url))
if (readFileSync(assetVuePath, 'utf8').includes('asset-navigation')) {
  const source = readFileSync(assetVuePath, 'utf8')
  const paneTags = source.match(/<ElTabPane\b[\s\S]*?>/g) || []
  assert.equal(paneTags.length, 15, 'exactly two section panes and 13 result panes must exist')
  for (const paneTag of paneTags) {
    assert.match(paneTag, /:lazy="true"/, 'every asset section and result pane must be lazy')
  }
  assert.doesNotMatch(source, /:lazy="false"/, 'eager asset panes are forbidden')
  const components = [
    'AssetInfo2',
    'IP',
    'RootDomain',
    'Subdomain',
    'URL',
    'APP',
    'MP',
    'vul',
    'SensitiveInformation',
    'DirScan',
    'SubdomainTakeover',
    'PageMonitoring',
    'Crawler'
  ]
  for (const component of components) {
    const matches = source.match(new RegExp(`<${component}(?:\\s|>)`, 'g')) || []
    assert.equal(matches.length, 1, `${component} must be rendered exactly once`)
    assert.doesNotMatch(
      source,
      new RegExp(`<${component}[^>]*\\bv-if=`),
      `${component} must not use v-if`
    )
  }
  assert.doesNotMatch(source, /<component\s|:is=/, 'dynamic components are forbidden')
  assert.match(source, /router\.replace\(/, 'tab changes must use router.replace')
  assert.match(
    source,
    /window\.dispatchEvent\(new Event\('resize'\)\)/,
    'tab changes must trigger the existing layout recalculation path'
  )
}

console.log('external asset navigation contract: PASS')
