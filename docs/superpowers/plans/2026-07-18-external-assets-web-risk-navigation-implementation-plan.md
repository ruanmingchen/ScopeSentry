# 外部资产与网站风险导航整合 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 在不改变任何后端、扫描协议和现有结果组件业务行为的前提下，把 `/asset-information/index` 整合为“外部资产 / 网站风险”两级导航，并为扫描任务提供两个明确、可恢复的结果落点。

**Architecture:** 保留单一路由和现有 13 个业务组件实例，在 `Asset.vue` 中使用一个醒目的一级业务 `ElTabs` 和每组一个轻量线型二级 `ElTabs`；所有业务 `ElTabPane` 均非懒加载且不使用条件渲染。把 URL 解析、合法值映射和查询参数合并提取为纯 TypeScript 合约，页面只负责把路由状态映射到 Tab、以 `router.replace` 回写选择，并在 `nextTick` 后分发纯布局 `resize` 事件。

**Tech Stack:** Vue 3.3、TypeScript 5.3、Vue Router 4.2、Element Plus 2.4、Vue I18n 9、Vite 5、`esno`、Node.js 18+

## Global Constraints

- 只修改 Vue 前端信息架构和交互；不得修改 Go 路由/Handler/Service/Repository、MongoDB、Redis `NodeTask:*`/`TaskInfo:*`、扫描节点或插件协议。
- 保持 `/asset-information/index` 路径、`Asset-Information` 路由名、旧 `?task=` 链接、`/asset-information` SSO 白名单目标和重定向兼容。
- 保持 13 个现有业务组件的 props、API、筛选、详情、导出、任务创建和初始化查询行为不变。
- 13 个业务组件必须各挂载一次；禁止业务组件上的 `v-if`、动态 `<component :is>`、`lazy=true` 或其他切换时销毁/重建机制。
- 一级使用醒目的业务分组 Tab，二级使用默认线型 Tab；不得形成两层 `border-card`。
- Tab 切换只允许修改前端状态、URL 和布局；不得调用 `getList`、扫描接口或任何 POST/PUT/PATCH/DELETE 请求。
- `section`/`tab` 是可选前端查询参数；切换时必须通过 `router.replace` 保留 `task` 和全部其他查询参数。
- Map 仅由编译期开关 `features.assetMapEntry` 控制，默认 `false`；它不是权限控制，`/map` 服务端可达性不在本期范围。
- 扫描模板和 `/plugin-management/index` 入口保持可见；插件不成为业务 Tab。
- 不读取、恢复或修改已被用户否定并删除的 `docs/架构改造实施计划.md`。
- 工作区已有用户改动不得纳入、回滚或覆盖；每次提交只能 `git add` 本任务明确列出的文件，禁止 `git add .`。
- 禁止批量删除；本计划不需要删除任何文件。

---

## 1. 当前代码事实与设计对齐

### 1.1 已确认依据

- 产品与交互基线：`docs/superpowers/specs/2026-07-18-external-assets-web-risk-navigation-design.md`。
- Figma 审查板：`https://www.figma.com/design/X6vw8HHoEVUBeB0jK5oT8L?node-id=3-2`。
- Figma 节点 `4:8` 明确列出四个门槛：任务结果精准落点、隐藏表格布局重算、两级视觉层次、文案与可访问性；与已确认设计一致。

### 1.2 真实代码证据

- `frontend/src/router/index.ts:80-97` 定义 `/asset-information/index`、路由名 `Asset-Information` 和当前标题 `router.assetinfo`；路径和路由名不能改。
- `frontend/src/views/Asset/Asset.vue:1-96` 当前在一个 `type="border-card"` 的 `ElTabs` 中平铺 13 个业务组件和 Map。
- `frontend/src/views/Asset/Asset.vue:27-45` 父页各调用一次 `getProjectAllApi` 与 `getTaskNamesApi`，并把同一 `projectList`/`taskList` 传给子组件；必须原样保留这一父级预加载边界。
- `frontend/src/views/Asset/search/Csearch.vue:36,308-320` 在组件初始化时读取 `route.query.task` 并把它加入筛选标签；旧 `?task=` 兼容依赖业务组件在首次挂载时仍能看到该参数。
- `frontend/src/views/Task/Task.vue:133-220,230-232` 当前表格操作列使用单一“结果”按钮并字符串拼接 `/asset-information/index?task=${id}`。
- `frontend/src/config/features.ts:1-13` 已有集中编译期 UI 开关模式，适合新增 `assetMapEntry: false`。
- `frontend/src/router/index.ts:128-137` 的扫描模板和 `frontend/src/router/index.ts:224-242` 的插件管理是独立路由，本期不改、不隐藏。
- 12 个业务组件已有 `window.resize -> setMaxHeight()`：`APP.vue:53-61`、`Crawler.vue:297-306`、`DirScan.vue:338-347`、`IP.vue:58-70`、`MP.vue:53-61`、`PageMonitoring.vue:320-329`、`RootDomain.vue:53-61`、`SensitiveInformation.vue:423-432`、`Subdomain.vue:58-66`、`SubdomainTakeover.vue:59-68`、`URL.vue:354-369`、`vul.vue:404-413`。
- 上述组件中只有 `IP.vue:63-65` 当前移除 resize 监听；稳定挂载可以避免其余组件因反复销毁而继续累积监听器。
- `AssetInfo2.vue` 没有同类 `setMaxHeight`，但其 `Table` 最终使用 Element Plus `ElTable`；分发原生 resize 也可触发现有表格内部尺寸观察机制，不需要调用数据刷新方法。
- 前端当前没有 Vitest/Jest 测试运行器，但已有 `esno`；新增一个纯 TypeScript 断言脚本即可覆盖导航状态机，不需要增加依赖或改 lockfile。

### 1.3 文件变更地图

| 文件 | 动作 | 单一职责 |
|---|---|---|
| `frontend/src/views/Asset/assetNavigation.ts` | 新建 | 固定合法 section/tab、默认值、任务落点、路由解析和查询合并 |
| `frontend/scripts/verify-external-asset-navigation.ts` | 新建 | 用 Node 断言验证状态机、查询保留和 SFC 稳定挂载结构 |
| `frontend/package.json` | 修改 scripts | 暴露 `verify:asset-navigation` 可重复命令，不新增依赖 |
| `frontend/src/views/Asset/Asset.vue` | 重写当前单层 Tab 容器 | 两级 Tab、URL 同步、稳定挂载、布局重算、可访问名称、Map 页头入口 |
| `frontend/src/views/Task/Task.vue` | 修改操作列与跳转函数 | 把单一结果按钮改为两个明确落点的下拉菜单 |
| `frontend/src/router/index.ts` | 修改 `:91` 标题键 | 菜单显示“外部资产与网站风险”，路由路径/名称不变 |
| `frontend/src/config/features.ts` | 修改 features 对象 | 新增默认关闭的 `assetMapEntry` |
| `frontend/src/locales/zh-CN.ts` | 修改 router/task 并新增导航文案组 | 中文菜单、Tab、结果入口、可访问名称和 Map 文案 |
| `frontend/src/locales/en.ts` | 修改 router/task 并新增导航文案组 | 对应英文菜单、Tab、结果入口、可访问名称和 Map 文案 |

以下真实业务组件只验证、不修改：`AssetInfo2.vue`、`IP.vue`、`RootDomain.vue`、`Subdomain.vue`、`URL.vue`、`APP.vue`、`MP.vue`、`vul.vue`、`SensitiveInformation.vue`、`DirScan.vue`、`SubdomainTakeover.vue`、`PageMonitoring.vue`、`Crawler.vue`，以及 `search/Csearch.vue`。

---

## 2. Tab/URL 状态机

### 2.1 固定合法值与组件映射

翻译文字只作 label，绝不作为状态值。

| `section` | `tab` | 中文 Label | 稳定挂载组件 |
|---|---|---|---|
| `external-assets` | `overview` | 资产总览 | `AssetInfo2` |
| `external-assets` | `ip-services` | IP 与服务 | `IP` |
| `external-assets` | `root-domains` | 根域名 | `RootDomain` |
| `external-assets` | `subdomains` | 子域名 | `Subdomain` |
| `external-assets` | `url-assets` | URL 资产 | `URL` |
| `external-assets` | `applications` | 应用 | `APP` |
| `external-assets` | `mini-programs` | 小程序 | `MP` |
| `web-risk` | `vulnerability` | 漏洞 | `vul` |
| `web-risk` | `sensitive-information` | 敏感信息 | `SensitiveInformation` |
| `web-risk` | `directories` | 目录与敏感路径 | `DirScan` |
| `web-risk` | `subdomain-takeover` | 子域名接管 | `SubdomainTakeover` |
| `web-risk` | `page-monitoring` | 页面监测 | `PageMonitoring` |
| `web-risk` | `crawler-data` | 爬虫数据（检测数据） | `Crawler` |

### 2.2 默认值与转换规则

- 全局默认：`external-assets / overview`。
- 分组默认：`external-assets -> overview`，`web-risk -> vulnerability`。
- 完整合法 pair：恢复该 pair。
- 只有合法 `section`：进入该 section 的分组默认 Tab。
- 只有合法且全局唯一的 `tab`：由固定映射恢复所属 section；这是“参数可选”的确定性行为，不依赖任务类型猜测。
- `section` 非法、`tab` 非法、数组值（重复 query key）或 section/tab 不匹配：统一回退全局默认，页面不得空白。
- 路由读取只更新 UI 和每组最后选择；不主动清理旧 URL。用户发生 Tab 交互时才把规范的 pair 写入 URL，从而让旧 `?task=` 链接保持原样可用。
- 一级切换：取目标分组在当前页面实例内最后选择的二级 Tab，然后写入完整 pair。
- 二级切换：更新该分组最后选择并写入完整 pair。
- 用户 Tab 切换统一 `router.replace({ path: route.path, query: { ...route.query, section, tab } })`；不得使用 `push`，不得删除 `task` 或其他 key。
- 浏览器前进/后退进入该路由、复制链接或刷新时，由 `watch(route.query.section/tab, { immediate: true })` 恢复状态。

### 2.3 状态转换验收表

| 输入/事件 | 输出状态 | URL 行为 |
|---|---|---|
| `/asset-information/index` | `external-assets/overview` | 保持无新参数，直到用户切换 |
| `?task=T1` | `external-assets/overview`，13 个组件都拿到 `task=T1` | 保留旧链接形态 |
| `?section=web-risk` | `web-risk/vulnerability` | 读取时不强制补齐；首次交互写完整 pair |
| `?tab=url-assets` | `external-assets/url-assets` | 读取时不强制补齐；首次交互写完整 pair |
| `?section=web-risk&tab=page-monitoring` | `web-risk/page-monitoring` | 原样恢复 |
| `?section=external-assets&tab=vulnerability` | `external-assets/overview` | 非法不匹配安全回退 |
| `?section=bad&tab=bad` | `external-assets/overview` | 非法安全回退 |
| 当前风险 Tab 为 `page-monitoring`，切到外部资产后再返回 | `web-risk/page-monitoring` | 每次 replace 为当前完整 pair |
| 任意切换且原 query 为 `task=T1&source=sso` | 选择变化 | `task`、`source` 原值保留 |

---

### Task 1: 建立可测试的导航状态合约

**Files:**
- Create: `frontend/src/views/Asset/assetNavigation.ts`
- Create: `frontend/scripts/verify-external-asset-navigation.ts`
- Modify: `frontend/package.json:scripts`

**Interfaces:**
- Produces: `AssetSection`、`AssetTab`、`AssetNavigationSelection`。
- Produces: `ASSET_TABS_BY_SECTION`、`DEFAULT_TAB_BY_SECTION`、`DEFAULT_ASSET_NAVIGATION`、`TASK_RESULT_DESTINATIONS`。
- Produces: `resolveAssetNavigation(section: unknown, tab: unknown): AssetNavigationSelection`。
- Produces: `mergeAssetNavigationQuery(query: LocationQuery, selection: AssetNavigationSelection): LocationQueryRaw`。
- Consumed later by: `Asset.vue` 和 `Task.vue`；不得在两个 SFC 中复制字符串常量。

- [ ] **Step 1: 先写会失败的导航契约断言脚本**

创建 `frontend/scripts/verify-external-asset-navigation.ts`；此时被导入模块尚不存在，命令应先失败：

```ts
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

const assetVuePath = fileURLToPath(
  new URL('../src/views/Asset/Asset.vue', import.meta.url)
)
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
```

- [ ] **Step 2: 运行脚本并确认它因缺少合约模块失败**

Run:

```powershell
cd frontend
npx esno scripts/verify-external-asset-navigation.ts
```

Expected: FAIL，错误明确指出无法解析 `src/views/Asset/assetNavigation`；不是语法或 Node 版本错误。

- [ ] **Step 3: 实现纯状态合约**

创建 `frontend/src/views/Asset/assetNavigation.ts`：

```ts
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
export type ExternalAssetTab =
  (typeof ASSET_TABS_BY_SECTION)['external-assets'][number]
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
  sections.flatMap((section) =>
    ASSET_TABS_BY_SECTION[section].map((tab) => [tab, section])
  )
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
```

- [ ] **Step 4: 增加命令并确认纯合约通过**

在 `frontend/package.json` 的 `scripts` 增加：

```json
"verify:asset-navigation": "esno ./scripts/verify-external-asset-navigation.ts"
```

Run:

```powershell
cd frontend
npm run verify:asset-navigation
npm run ts:check
```

Expected: 第一条输出 `external asset navigation contract: PASS`；`ts:check` 退出码 0。此时旧 `Asset.vue` 尚未含 `asset-navigation` class，脚本只验证纯状态合约。

- [ ] **Step 5: 提交状态合约**

```powershell
git add frontend/src/views/Asset/assetNavigation.ts frontend/scripts/verify-external-asset-navigation.ts frontend/package.json
git diff --cached --name-only
git commit -m "test: define external asset navigation contract"
```

Expected: 暂存列表恰好为上述 3 个文件；不包含 `package-lock.json`、业务组件、后端或用户已有改动。

**Acceptance:** 13 个 tab key 唯一；合法/缺省/非法/不匹配/数组输入行为确定；任务双落点固定；查询合并保留字符串、数组和 null 值。

**Risk and rollback:** 若后续页面实现发现命名冲突，只能在本任务内同步修改常量、断言和本文映射，不能在 SFC 中添加别名兼容层。回滚本提交不会触及业务组件或后端。

---

### Task 2: 增加菜单、文案、Map 开关和任务结果双落点

**Files:**
- Modify: `frontend/src/config/features.ts:6-10`
- Modify: `frontend/src/locales/zh-CN.ts:254-284,316-405,427-455`
- Modify: `frontend/src/locales/en.ts:255-285,317-407,429-457`
- Modify: `frontend/src/router/index.ts:80-97`
- Modify: `frontend/src/views/Task/Task.vue:1-25,133-220,230-232`

**Interfaces:**
- Consumes: `TASK_RESULT_DESTINATIONS` 和 `AssetNavigationSelection` from `assetNavigation.ts`。
- Produces: `features.assetMapEntry: boolean`，默认 `false`。
- Produces: `router.externalAssetWebRisk`、`assetNavigation.*`、`task.externalAssetResults`、`task.webRiskResults` 翻译键。
- Preserves: `/asset-information/index`、`Asset-Information`、`/plugin-management/index`、`ScanTemplate`。

- [ ] **Step 1: 先扩充契约脚本，令缺少文案和开关时失败**

在验证脚本导入 `features`、中英文 locale，并追加：

```ts
import features from '../src/config/features'
import en from '../src/locales/en'
import zhCN from '../src/locales/zh-CN'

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
```

Run: `cd frontend; npm run verify:asset-navigation`

Expected: FAIL on `assetMapEntry` or the first missing translation key。

- [ ] **Step 2: 增加 Map 编译期开关和完整双语文案**

在 `features` 对象增加并保持最终默认值：

```ts
// 外部资产页 Map 入口。仅控制 UI，修改后需重新构建，不是权限开关。
assetMapEntry: false
```

中英文分别新增：

```ts
// zh-CN.ts
router: {
  externalAssetWebRisk: '外部资产与网站风险'
}
task: {
  externalAssetResults: '外部资产结果',
  webRiskResults: '网站风险结果'
}
assetNavigation: {
  externalAssets: '外部资产',
  webRisk: '网站风险',
  overview: '资产总览',
  ipServices: 'IP 与服务',
  rootDomains: '根域名',
  subdomains: '子域名',
  urlAssets: 'URL 资产',
  applications: '应用',
  miniPrograms: '小程序',
  vulnerability: '漏洞',
  sensitiveInformation: '敏感信息',
  directories: '目录与敏感路径',
  subdomainTakeover: '子域名接管',
  pageMonitoring: '页面监测',
  crawlerData: '爬虫数据',
  detectionData: '检测数据',
  sectionTablistLabel: '业务分组',
  resultTablistLabel: '结果类型',
  mapEntry: '资产地图'
}
```

```ts
// en.ts
router: {
  externalAssetWebRisk: 'External Assets & Web Risk'
}
task: {
  externalAssetResults: 'External Asset Results',
  webRiskResults: 'Web Risk Results'
}
assetNavigation: {
  externalAssets: 'External Assets',
  webRisk: 'Web Risk',
  overview: 'Asset Overview',
  ipServices: 'IP & Services',
  rootDomains: 'Root Domains',
  subdomains: 'Subdomains',
  urlAssets: 'URL Assets',
  applications: 'Applications',
  miniPrograms: 'Mini Programs',
  vulnerability: 'Vulnerabilities',
  sensitiveInformation: 'Sensitive Information',
  directories: 'Directories & Sensitive Paths',
  subdomainTakeover: 'Subdomain Takeover',
  pageMonitoring: 'Page Monitoring',
  crawlerData: 'Crawler Data',
  detectionData: 'Detection Data',
  sectionTablistLabel: 'Business Sections',
  resultTablistLabel: 'Result Types',
  mapEntry: 'Asset Map'
}
```

把新键合并进现有对象，不能复制第二个 `router` 或 `task` 对象，也不能删除旧键 `router.assetinfo` / `task.result`，以免影响其他潜在调用方。

- [ ] **Step 3: 只替换菜单展示标题**

`frontend/src/router/index.ts:91` 改为：

```ts
title: t('router.externalAssetWebRisk')
```

确认以下代码保持不变：

```ts
path: '/asset-information'
redirect: '/asset-information/index'
name: 'Asset-Information'
```

也确认 `ScanTemplate` 和 `PluginManagement` 路由块无 diff。

- [ ] **Step 4: 先把任务结果入口断言扩展为静态失败检查**

验证脚本追加：

```ts
const taskVuePath = fileURLToPath(new URL('../src/views/Task/Task.vue', import.meta.url))
const taskSource = readFileSync(taskVuePath, 'utf8')
assert.match(taskSource, /TASK_RESULT_DESTINATIONS/)
assert.match(taskSource, /task\.externalAssetResults/)
assert.match(taskSource, /task\.webRiskResults/)
assert.doesNotMatch(taskSource, /\/asset-information\/index\?task=\$\{/)
```

Run: `cd frontend; npm run verify:asset-navigation`

Expected: FAIL，因为 `Task.vue` 仍是旧单按钮和字符串拼接。

- [ ] **Step 5: 把单一结果按钮改成一个结果下拉、两个命令**

`Task.vue` 导入：

```ts
import {
  TASK_RESULT_DESTINATIONS,
  type AssetNavigationSelection
} from '../Asset/assetNavigation'

type TaskResultTarget = keyof typeof TASK_RESULT_DESTINATIONS
```

替换旧 `getTaskResult`：

```ts
const getTaskResult = (taskName: string, target: TaskResultTarget) => {
  const destination: AssetNavigationSelection = TASK_RESULT_DESTINATIONS[target]
  push({
    path: '/asset-information/index',
    query: {
      task: taskName,
      section: destination.section,
      tab: destination.tab
    }
  })
}
```

在 action formatter 内，用一个 `ElDropdown` 替换旧单一 `BaseButton`；触发按钮仍显示 `task.result`，下拉只包含两个明确项目：

```tsx
const resultDropdown = h(
  ElDropdown,
  {
    onCommand: (command: TaskResultTarget) => getTaskResult(row.name, command)
  },
  {
    default: () =>
      h(
        BaseButton,
        { type: 'primary', style: { marginLeft: '10px' } },
        () => [t('task.result'), h(ElIcon, { class: 'ml-4px' }, () => h(ArrowDown))]
      ),
    dropdown: () =>
      h(ElDropdownMenu, null, () => [
        h(ElDropdownItem, { command: 'externalAssets' }, () =>
          t('task.externalAssetResults')
        ),
        h(ElDropdownItem, { command: 'webRisk' }, () => t('task.webRiskResults'))
      ])
  }
)
```

把 formatter 返回片段中的旧结果按钮替换为 `{resultDropdown}`。不要根据模板、插件或任务状态隐藏任一结果入口；同一任务可能同时产生两类结果。不要调用任何任务 API。

- [ ] **Step 6: 运行目标验证并提交入口层改动**

```powershell
cd frontend
npm run verify:asset-navigation
npm run ts:check
npx eslint src/views/Task/Task.vue src/router/index.ts src/config/features.ts src/locales/zh-CN.ts src/locales/en.ts scripts/verify-external-asset-navigation.ts
cd ..
git add frontend/src/config/features.ts frontend/src/locales/zh-CN.ts frontend/src/locales/en.ts frontend/src/router/index.ts frontend/src/views/Task/Task.vue frontend/scripts/verify-external-asset-navigation.ts
git diff --cached --name-only
git commit -m "feat: add external asset result entry points"
```

Expected: 契约、类型检查和 ESLint 均退出码 0；暂存文件恰好为上述 6 个。`git diff --cached -- frontend/src/router/index.ts` 不包含扫描模板或插件管理路由变化。

**Acceptance:** 菜单显示新名称；结果按钮仍占一个操作位但下拉有两个稳定选项；任务名由 Vue Router 编码，不再手工拼 URL；两个落点分别为 `external-assets/overview` 与 `web-risk/vulnerability`；Map 默认关闭。

**Risk and rollback:** 若 action 列下拉触发器与既有“操作”下拉冲突，保留两个独立 `ElDropdown`，不要把结果选项塞进会执行启动/停止/删除的操作菜单。回滚该提交恢复旧入口，不影响 Task API 或结果数据。

---

### Task 3: 在 Asset.vue 实现两级稳定挂载页面

**Files:**
- Modify: `frontend/src/views/Asset/Asset.vue:1-96`
- Verify only: `frontend/src/views/Asset/components/*.vue`
- Verify only: `frontend/src/views/Asset/search/Csearch.vue`

**Interfaces:**
- Consumes: `resolveAssetNavigation`、`mergeAssetNavigationQuery`、`AssetSection`、`AssetTab`。
- Consumes: `features.assetMapEntry`。
- Preserves: `projectList`、`taskList` 的现有类型、加载函数、调用次数和传递方式。
- Produces UI state: `activeSection`、`externalAssetTab`、`webRiskTab`，其中后二者就是每组当前页面实例的最后选择。

- [ ] **Step 1: 先让稳定挂载结构检查失败**

Task 1 的验证脚本已经在检测到 `asset-navigation` class 后启用 SFC 结构检查。先只给 `Asset.vue` 根容器增加 `class="asset-navigation"`，不要改其他内容。

Run: `cd frontend; npm run verify:asset-navigation`

Expected: FAIL；旧页面仍缺少 `router.replace` 和 `window.dispatchEvent(new Event('resize'))`。

- [ ] **Step 2: 建立路由驱动的三段 Tab 状态**

在保留现有项目/任务预加载代码的基础上，使用以下状态和事件边界：

```ts
import { nextTick, onMounted, onUpdated, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import features from '@/config/features'
import {
  mergeAssetNavigationQuery,
  resolveAssetNavigation,
  type AssetNavigationSelection,
  type AssetSection,
  type ExternalAssetTab,
  type WebRiskTab
} from './assetNavigation'

const route = useRoute()
const router = useRouter()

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
```

约束：

- 路由 watcher 只读 query、更新 ref、布局重算；不得调用 `replaceSelection`，避免把旧链接强制改写或形成 watch/replace 环。
- 只有三个用户切换 handler 调用 `router.replace`。
- 不 watch `projectList`/`taskList`，不移动 `getProjectList()`/`getTaskList()`，不新增 API 请求。
- `void recalculateLayout()` 允许 watcher 与点击事件在同一切换中重复分发无副作用 resize；若实测出现明显双重抖动，可删除 handler 内的调用、只保留路由 watcher，但不得加防抖后的数据刷新。

- [ ] **Step 3: 给实际 Tablist 设置可访问名称**

Element Plus 把 `role="tablist"` 放在组件内部 nav，而透传到 `ElTabs` 根节点的 `aria-label` 不保证命中该元素，因此使用三个组件 ref 定位真实 tablist：

```ts
type TabsInstance = InstanceType<typeof ElTabs> & { $el: HTMLElement }

const sectionTabsRef = ref<TabsInstance>()
const externalTabsRef = ref<TabsInstance>()
const webRiskTabsRef = ref<TabsInstance>()

const setTablistLabel = (tabs: TabsInstance | undefined, label: string) => {
  tabs?.$el.querySelector<HTMLElement>('[role="tablist"]')?.setAttribute('aria-label', label)
}

const labelTablists = () => {
  setTablistLabel(sectionTabsRef.value, t('assetNavigation.sectionTablistLabel'))
  setTablistLabel(externalTabsRef.value, t('assetNavigation.resultTablistLabel'))
  setTablistLabel(webRiskTabsRef.value, t('assetNavigation.resultTablistLabel'))
}

onMounted(() => void recalculateLayout())
onUpdated(labelTablists)
```

`onUpdated` 只更新 DOM 的 aria 属性，不修改响应式状态；它保证切换语言后名称同步。隐藏分组的二级 tablist 也有名称，当前可见页面因此始终只有两个可访问的 tablist：业务分组、结果类型。

- [ ] **Step 4: 用硬编码组件标签完成两级结构，保证 13 个实例只出现一次**

模板结构必须完整列出所有组件，不能改为配置驱动动态组件：

```vue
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
      <ElTabPane
        :label="t('assetNavigation.externalAssets')"
        name="external-assets"
        :lazy="false"
      >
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
```

检查点：模板中 13 个业务组件标签各一次；唯一允许的 `v-if` 是 Map 工具栏；不存在 `<component>`；所有 15 个 `ElTabPane`（2 个一级 + 13 个二级）都显式 `:lazy="false"`。

- [ ] **Step 5: 增加最小样式，明确视觉层级、焦点和窄屏行为**

```vue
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

@media (max-width: 1366px) {
  .asset-navigation__sections > :deep(.el-tabs__header .el-tabs__item) {
    min-width: 112px;
  }
}
</style>
```

不设置二级 nav 强制换行；Element Plus 的 nav scroll/箭头负责窄屏溢出，避免 Tab 高度变化继续压缩表格。若当前主题下 `type="card"` 层级仍不够明显，只允许调整一级字体、背景或间距，不得把二级改为 `border-card`。

- [ ] **Step 6: 验证稳定挂载、SFC 解析、类型和静态质量**

```powershell
cd frontend
npm run verify:asset-navigation
node -e "const fs=require('fs');const {parse}=require('@vue/compiler-sfc');for(const f of ['src/views/Asset/Asset.vue','src/views/Task/Task.vue']){const r=parse(fs.readFileSync(f,'utf8'),{filename:f});if(r.errors.length){console.error(r.errors);process.exit(1)}}console.log('Vue SFC parse: PASS')"
npm run ts:check
npx eslint src/views/Asset/Asset.vue src/views/Asset/assetNavigation.ts src/views/Task/Task.vue src/router/index.ts src/config/features.ts src/locales/zh-CN.ts src/locales/en.ts scripts/verify-external-asset-navigation.ts
npx prettier --check "src/views/Asset/Asset.vue" "src/views/Asset/assetNavigation.ts" "src/views/Task/Task.vue" "src/router/index.ts" "src/config/features.ts" "src/locales/zh-CN.ts" "src/locales/en.ts" "scripts/verify-external-asset-navigation.ts"
npx stylelint "src/views/Asset/Asset.vue"
```

Expected: 所有命令退出码 0；契约脚本继续输出 PASS；SFC 解析无错误。若格式检查失败，使用仓库已有格式工具只格式化上述明确文件，再重跑检查，不能全仓库自动修复。

- [ ] **Step 7: 提交页面整合**

```powershell
cd ..
git add frontend/src/views/Asset/Asset.vue
git diff --cached --name-only
git commit -m "feat: group external assets and web risk views"
```

Expected: 此提交只包含 `Asset.vue`；13 个业务组件均无 diff。

**Acceptance:** 一级只有外部资产/网站风险；二级分别 7/6 个；URL 在外部资产，接管在网站风险，Crawler 有检测数据弱标签；所有组件状态在跨一级/二级往返时保留；切换只出现 resize，不出现额外网络请求；Tablist 可访问名称和焦点清晰。

**Risk and rollback:** 隐藏容器可能让表格首次测得错误宽度；先依赖 `nextTick + native resize`，不要修改 13 个子组件。若该机制仍不足，回退点是在 `Asset.vue` 内通过组件 ref 调用可确认存在的 `ElTable.doLayout()`，但不得调用 `getList()`；若双层结构整体不可接受，只回滚本提交即可恢复平铺 Tab，Task 双落点和后端均不需回滚。

---

### Task 4: Map 回滚演练、响应式/可访问性手工验收与生产验证

**Files:**
- Temporarily modify then restore: `frontend/src/config/features.ts`
- Verify: all task files and existing routes/components
- No new committed file

**Interfaces:**
- Verifies: `assetMapEntry=false` 默认产物与 `true` 重建恢复路径。
- Verifies: 旧 URL、SSO target、任务落点、13 个实例、无额外请求、两种分辨率和键盘操作。
- Produces: 三个已通过的小提交；本任务本身不应产生第四个提交，除非验收发现并修复了明确缺陷。

- [ ] **Step 1: 记录实现基线并证明后端零改动**

执行计划前应已记录 `$implementationBase = git rev-parse HEAD`。最终运行：

```powershell
git diff --name-only "$implementationBase..HEAD"
git diff --exit-code "$implementationBase..HEAD" -- internal pkg cmd/main
git diff --exit-code -- internal pkg cmd/main
```

Expected: 第一条只包含本计划文件表中的前端文件；后两条无输出、退出码 0。特别是不得出现 `.go`、Mongo migration、Redis key、`cmd/main/static` 构建产物。

- [ ] **Step 2: 做 URL/任务入口矩阵验收**

启动：

```powershell
cd frontend
npm run dev
```

逐项验证：

1. `/asset-information/index` -> 外部资产/资产总览。
2. `/asset-information/index?task=existing-task` -> 默认 Tab，筛选标签仍包含任务；URL 未被初始化 watcher 强制改写。
3. `?section=web-risk` -> 网站风险/漏洞。
4. `?tab=url-assets` -> 外部资产/URL 资产。
5. `?task=existing-task&source=sso&section=web-risk&tab=page-monitoring` -> 页面监测；切换后 `task`/`source` 保留。
6. `?section=external-assets&tab=vulnerability` 和非法字符串 -> 安全显示外部资产/资产总览，不空白。
7. 风险组选页面监测，切去外部资产选 URL，再来回切换 -> 两组分别记住页面监测和 URL。
8. 任务列表“外部资产结果” -> `task=<row.name>&section=external-assets&tab=overview`。
9. 任务列表“网站风险结果” -> `task=<row.name>&section=web-risk&tab=vulnerability`。
10. 浏览器刷新、离开后后退/前进、复制完整链接到新标签 -> 恢复 URL 对应选择。

Expected: 所有切换使用 replace，不为每个 Tab 产生一条浏览器历史；任务名中空格、`&`、中文由 Vue Router 正确编码。

- [ ] **Step 3: 验证稳定挂载和无副作用布局重算**

在 Chrome DevTools 中：

- 页面初次加载后记录 Network 请求总量和 `getEventListeners(window).resize.length`。
- 在两个一级分组和全部二级 Tab 间往返 20 次。
- 再次记录 resize listener 数；Expected: 数量不增加。
- 保持某个列表的分页、筛选文字、已选行或已打开弹窗状态后切走再返回；Expected: 状态仍在，证明组件未重建。
- Network 过滤 Fetch/XHR；Expected: 切换时没有新增业务查询，更没有 POST/PUT/PATCH/DELETE。首次挂载时 13 个组件各自已有查询属于改造前基线，不作为新增问题。
- 每次首次显示检查表格宽度、列对齐、max-height 和横纵滚动；Expected: nextTick 后尺寸正确。

若 listener 数增加，先检查是否误用了 `v-if`/dynamic/lazy；不得以给 12 个子组件批量补卸载逻辑来扩大本期范围。

- [ ] **Step 4: 在 1366×768 和 1920×1080 做视觉、响应式和键盘验收**

每个分辨率都检查：

- 一级分组显著高于二级线型 Tab，但没有卡片套卡片。
- 外部资产 7 个和网站风险 6 个二级入口都可达；1366 宽度下溢出箭头、工具栏、表格分页和弹窗内容可操作。
- 页面只有两个业务一级 Tab；Map 不作为第三个 Tab。
- Crawler 显示“爬虫数据”及弱化的“检测数据”标签。
- 使用 Tab 键进入一级 tablist、方向键切换；继续 Tab 到二级 tablist、方向键切换；焦点环可见。
- Accessibility tree 中当前两个可见 `tablist` 的 accessible name 分别为“业务分组”和“结果类型”（英文环境对应英文）。
- 切换中英文后菜单、Tab、结果下拉、可访问名称全部变化，无原始翻译 key。

- [ ] **Step 5: 演练 Map 编译期开关并恢复默认**

1. 用 `apply_patch` 把 `assetMapEntry: false` 精确改为 `true`。
2. 重新启动/构建前端，确认右上角出现“资产地图”，点击仍进入 `/map`，一级业务 Tab 仍只有两个。
3. 用 `apply_patch` 把同一行恢复为 `false`。
4. 重新构建，确认入口消失。
5. 运行 `git diff -- frontend/src/config/features.ts`，Expected: 相对已提交版本无 diff。

此开关只隐藏入口；不要把“直接访问 `/map` 仍可能成功”登记为本期缺陷。若以后要求禁止访问，必须另开服务端权限任务。

- [ ] **Step 6: 运行完整生产级验证**

从干净依赖状态复现 release CI：

```powershell
cd frontend
npm ci
npm run verify:asset-navigation
npm run ts:check
npx eslint src/views/Asset/Asset.vue src/views/Asset/assetNavigation.ts src/views/Task/Task.vue src/router/index.ts src/config/features.ts src/locales/zh-CN.ts src/locales/en.ts scripts/verify-external-asset-navigation.ts
npx prettier --check "src/views/Asset/Asset.vue" "src/views/Asset/assetNavigation.ts" "src/views/Task/Task.vue" "src/router/index.ts" "src/config/features.ts" "src/locales/zh-CN.ts" "src/locales/en.ts" "scripts/verify-external-asset-navigation.ts"
npx stylelint "src/views/Asset/Asset.vue"
npx vite build --mode pro
cd ..
git diff --check
```

Expected: 全部退出码 0；生产构建成功；不暂存或提交 `dist-*`、`cmd/main/static`、依赖目录或 lockfile 的非预期改动。

- [ ] **Step 7: 检查提交边界并停止**

```powershell
git log -3 --oneline
git show --stat --oneline HEAD
git show --stat --oneline HEAD~1
git show --stat --oneline HEAD~2
git status --short
```

Expected commits:

1. `test: define external asset navigation contract`
2. `feat: add external asset result entry points`
3. `feat: group external assets and web risk views`

`git status` 仍可能显示执行前已有的用户改动；不得清理、提交或回滚它们。页面实现完成后停下，等待用户决定集成方式。

**Acceptance:** 自动检查、生产构建、两分辨率、键盘、URL、任务落点、Map true/false、稳定挂载和后端零 diff 全部通过。

**Risk and rollback:** 任一自动检查失败不得用放宽 lint/tsconfig 或跳过构建解决；只修复本任务文件。手工验收失败时回滚到对应小提交边界：入口问题回滚 Task 2，双层布局问题回滚 Task 3，后端无需迁移或回滚。

---

## 3. 最终验收清单

- [ ] 菜单标题为“外部资产与网站风险”，路由路径和名称未变。
- [ ] 一级只有“外部资产 / 网站风险”；二级严格为 7/6 映射。
- [ ] 13 个业务组件标签各出现一次，无业务组件 `v-if`、动态组件或 lazy 销毁。
- [ ] 父页项目列表和任务名列表仍各加载一次；子组件 props/API 未改。
- [ ] `section`/`tab` 状态机、非法回退、每组记忆、replace 和查询保留符合第 2 节。
- [ ] 任务结果下拉有两个固定落点，不猜任务唯一结果类型。
- [ ] 切换后的 `nextTick + resize` 只重算布局，无额外请求或写操作。
- [ ] 两个可见 Tablist 有可访问名称、可见键盘焦点和方向键行为。
- [ ] Map 默认隐藏；开关 true 重建后恢复页头入口；`/map` 权限没有被误述。
- [ ] 扫描模板和插件管理入口仍可见；插件没有变成业务 Tab。
- [ ] 旧 `?task=`、SSO `/asset-information`、详情/导出/筛选行为兼容。
- [ ] Vue SFC parse、导航契约、`ts:check`、目标 ESLint/Prettier/Stylelint、生产构建、`git diff --check` 通过。
- [ ] 1366×768 与 1920×1080 手工验收通过。
- [ ] `internal/`、`pkg/`、`cmd/main/` 无 diff；MongoDB、Redis、节点与插件协议无改动。

## 4. 明确不实施

- 不修改任何 Go 代码、数据模型、API、Redis key 或扫描节点。
- 不重构 13 个业务组件、不补做统一 resize listener 生命周期治理。
- 不新增统一 Asset/Finding/Alert 模型，不建设主机、Agent、报告或响应编排。
- 不改变插件安装、扫描模板结构或插件输出协议。
- 不把 Map UI 开关升级为权限控制。
- 不重新启用远程插件市场或服务端插件 UI。
- 不恢复 `docs/架构改造实施计划.md`。

## 5. 计划自审记录

- **设计覆盖：通过。** 已确认设计中的菜单/分组/13 个落点、稳定挂载、两级视觉层次、可选 query、任务双落点、nextTick 布局、可访问名称、Map 开关、插件与扫描模板边界、兼容/回滚和验证命令均有对应任务与验收门槛。
- **真实代码一致性：通过。** 文件、路由名、现有父级请求、`Csearch` 的 task 初始化、Task 单按钮、features 模式、12 个 resize 监听及插件/模板路由均按 2026-07-18 工作区现状核对；计划没有假设新的后端接口。
- **类型一致性：通过。** `AssetNavigationSelection` 使用 section/tab 判别联合；Task 和 Asset 页面共同消费唯一常量，避免合法 key 的跨分组误配。
- **占位语句扫描：通过。** 所有代码步骤包含具体文件、接口、命令、预期结果和提交边界，没有留待实现者猜测的错误处理或测试描述。
- **已知实现风险已封闭。** `AssetInfo2` 没有业务层 `setMaxHeight`，因此先统一分发原生 resize 并在两种分辨率手工验证；只有证据表明仍需 `ElTable.doLayout()` 时才在父页增加纯布局调用，绝不以刷新数据替代布局修复。
- **后端边界：通过。** 最终设置两条 `git diff --exit-code` 门禁覆盖已提交和未提交状态，明确要求 `internal/`、`pkg/`、`cmd/main/` 零差异。
