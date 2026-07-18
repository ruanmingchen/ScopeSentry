import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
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

const assetVuePath = fileURLToPath(new URL('../src/views/Asset/Asset.vue', import.meta.url))
if (readFileSync(assetVuePath, 'utf8').includes('asset-navigation')) {
  const source = readFileSync(assetVuePath, 'utf8')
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
