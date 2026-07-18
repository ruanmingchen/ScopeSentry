import type { LocationQuery, LocationQueryRaw } from 'vue-router'

export const ASSET_TABS_BY_SECTION = {
  'external-assets': [
    'overview',
    'ip-services',
    'root-domains',
    'subdomains',
    'url-assets',
    'applications',
    'mini-programs'
  ],
  'web-risk': [
    'vulnerability',
    'sensitive-information',
    'directories',
    'subdomain-takeover',
    'page-monitoring',
    'crawler-data'
  ]
} as const

export type AssetSection = keyof typeof ASSET_TABS_BY_SECTION
export type ExternalAssetTab = (typeof ASSET_TABS_BY_SECTION)['external-assets'][number]
export type WebRiskTab = (typeof ASSET_TABS_BY_SECTION)['web-risk'][number]
export type AssetTab = ExternalAssetTab | WebRiskTab
export type AssetNavigationSelection =
  | { section: 'external-assets'; tab: ExternalAssetTab }
  | { section: 'web-risk'; tab: WebRiskTab }

export const DEFAULT_TAB_BY_SECTION = {
  'external-assets': 'overview',
  'web-risk': 'vulnerability'
} as const satisfies Record<AssetSection, AssetTab>

export const DEFAULT_ASSET_NAVIGATION: AssetNavigationSelection = {
  section: 'external-assets',
  tab: 'overview'
}

export const TASK_RESULT_DESTINATIONS = {
  externalAssets: DEFAULT_ASSET_NAVIGATION,
  webRisk: {
    section: 'web-risk',
    tab: 'vulnerability'
  }
} as const satisfies Record<string, AssetNavigationSelection>

const sections = Object.keys(ASSET_TABS_BY_SECTION) as AssetSection[]
const tabSection = Object.fromEntries(
  sections.flatMap((section) => ASSET_TABS_BY_SECTION[section].map((tab) => [tab, section]))
) as Record<AssetTab, AssetSection>

const scalarQueryValue = (value: unknown): string | undefined =>
  typeof value === 'string' && value.length > 0 ? value : undefined

const isAssetSection = (value: string): value is AssetSection =>
  sections.includes(value as AssetSection)

const isAssetTab = (value: string): value is AssetTab => value in tabSection

const selectionFor = (section: AssetSection, tab: AssetTab): AssetNavigationSelection =>
  ({ section, tab }) as AssetNavigationSelection

export const resolveAssetNavigation = (
  rawSection: unknown,
  rawTab: unknown
): AssetNavigationSelection => {
  if (Array.isArray(rawSection) || Array.isArray(rawTab)) {
    return { ...DEFAULT_ASSET_NAVIGATION }
  }

  const section = scalarQueryValue(rawSection)
  const tab = scalarQueryValue(rawTab)

  if (!section && !tab) return { ...DEFAULT_ASSET_NAVIGATION }

  if (!section && tab && isAssetTab(tab)) {
    return selectionFor(tabSection[tab], tab)
  }

  if (section && isAssetSection(section)) {
    if (!tab) return selectionFor(section, DEFAULT_TAB_BY_SECTION[section])
    if (isAssetTab(tab) && tabSection[tab] === section) return selectionFor(section, tab)
  }

  return { ...DEFAULT_ASSET_NAVIGATION }
}

export const mergeAssetNavigationQuery = (
  query: LocationQuery,
  selection: AssetNavigationSelection
): LocationQueryRaw => ({
  ...query,
  section: selection.section,
  tab: selection.tab
})
