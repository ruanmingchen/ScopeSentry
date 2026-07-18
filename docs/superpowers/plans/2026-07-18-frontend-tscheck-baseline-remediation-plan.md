# Frontend TypeScript Baseline Remediation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Eliminate all 145 existing `npm run ts:check` errors without changing current routes, API payloads, visible business behavior, component prop contracts, or backend execution contracts.

**Architecture:** Treat the errors as three distinct classes: unreachable legacy SFCs, behavior-neutral unused declarations in active code, and nine active type-contract defects. Remove only files proven unreachable, preserve active component macros and callback signatures during cleanup, and repair active contracts at the narrowest caller/type boundary. Each task starts with the failing `vue-tsc` slice, ends with that slice clean, and is committed independently.

**Tech Stack:** Vue 3.3, TypeScript 5.3, vue-tsc 1.8, Element Plus 2.4, Vite 5, PowerShell, Git.

## Global Constraints

- Work only in `D:\CodeWork\ScopeSentry\.worktrees\external-assets-web-risk-navigation`.
- Frontend-only: do not modify `internal/`, `pkg/`, `cmd/`, `main/`, Go APIs, MongoDB, Redis, node tasks, or plugin protocols.
- Do not weaken `strict`, `noUnusedLocals`, or `noUnusedParameters`; do not add `@ts-ignore`, `@ts-nocheck`, dummy `void` reads, or broad `any` casts merely to hide diagnostics.
- Preserve current route paths and names, especially `/asset-information/index`, `Asset-Information`, project detail, scheduled task, login, and configuration routes.
- Preserve all active component props and emitted-event declarations. For unused `const props = defineProps<...>()`, retain `defineProps<...>()` and remove only the unused local binding.
- Preserve API URLs, HTTP methods, request payloads, response field names, filters, exports, task creation, and table selection behavior.
- Do not edit generated `cmd/main/static` output.
- Delete only one explicitly named file per command/change; never use recursive or wildcard deletion.
- Stage only explicitly listed files; never use `git add .`.
- Use Red-Green verification for every task. A task is green when no `vue-tsc` diagnostics remain for its target files, even if later tasks still leave the full command failing.

---

## Baseline and impact inventory

`npm run ts:check` currently exits `2` with exactly 145 diagnostics:

| Diagnostic | Count | Disposition                                                                                                |
| ---------- | ----: | ---------------------------------------------------------------------------------------------------------- |
| `TS6133`   |   123 | Remove unused bindings, preserve macros/signatures, or remove confirmed unreachable files.                 |
| `TS6192`   |     3 | Remove entire unused import declarations after confirming imported modules have no top-level side effects. |
| `TS6196`   |     3 | Remove unused type import specifiers; compile-time only.                                                   |
| `TS2339`   |     8 | Seven are active contract/nullability errors; one belongs to a dead legacy view.                           |
| `TS2554`   |     2 | Both belong to dead legacy views.                                                                          |
| `TS2345`   |     2 | One belongs to a dead detail view and one to a copied scheduled-task file.                                 |
| `TS2769`   |     2 | Active Node page uses `''` for an Element Plus tag type.                                                   |
| `TS2322`   |     1 | Dead prototype uses `''` for an Element Plus tag type.                                                     |
| `TS2722`   |     1 | Active asset search calls an optional callback without a guard.                                            |

### Confirmed unreachable files

These files have no import, route, or component reference under `frontend/src`; their active replacements are shown explicitly.

| File                                             | Errors removed | Evidence and business-impact judgment                                                                                             |
| ------------------------------------------------ | -------------: | --------------------------------------------------------------------------------------------------------------------------------- |
| `src/views/Asset/components/assetInfo.vue`       |              2 | Prototype is not imported; `/asset-information/index` mounts `AssetInfo2.vue`. Removing it cannot affect the active asset page.   |
| `src/views/Asset/detail/AssetDetail.vue`         |              2 | No route/import uses it; active asset detail is `AssetDetail2.vue`, mounted from `AssetInfo2.vue`.                                |
| `src/views/Setting/Subfinder.vue`                |              4 | Router points to `src/views/Configuration/Subfinder.vue`; the legacy file incorrectly calls the node-list API as a paginated API. |
| `src/views/Task/ScheduledTask copy.vue`          |              2 | Router points to `ScheduledTask.vue`; the active file already passes `tp="scan"` and `:target-ids="[]"`.                          |
| `src/views/Task/components/ProgressInfo.bak.vue` |              6 | No import references the `.bak.vue` file; active consumers use `ProgressInfo.vue`.                                                |

Do not delete `src/views/Project/detail/ProjectDetail.vue`: it is the active component for the `/project-management/project-detail` route and needs import cleanup only.

### Active unused-declaration decisions

Every existing unused diagnostic is covered below. Items on the same row have the same runtime-impact analysis.

| Files                                                                                                                                                                                                                                     | Exact declarations                                                                                                                                  | Planned change and impact                                                                                                                                                                                                                                                                                                                                                                                |
| ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `src/api/plugins/index.ts`, `src/api/poc/index.ts`, `src/api/task/index.ts`                                                                                                                                                               | `RemotePluginResponse`, `pocNameList`, `TemplateData`                                                                                               | Remove only unused type import specifiers. Types emit no runtime JavaScript; API requests remain byte-for-byte equivalent.                                                                                                                                                                                                                                                                               |
| `src/components/ContextMenu/src/ContextMenu.vue`, `src/components/Setting/src/components/InterfaceDisplay.vue`                                                                                                                            | `string`, `ElMessage`                                                                                                                               | Remove unused named imports. Neither declaration is read or registered as a rendered component.                                                                                                                                                                                                                                                                                                          |
| `src/store/modules/app.ts`, `src/store/modules/user.ts`                                                                                                                                                                                   | `getCssVar`, `loginOutApi`                                                                                                                          | Remove unused named imports. Do not change store actions, logout flow, or state persistence.                                                                                                                                                                                                                                                                                                             |
| `src/views/Configuration/system.vue`                                                                                                                                                                                                      | `onMounted`                                                                                                                                         | Remove unused Vue import only. Existing setup-time request remains unchanged.                                                                                                                                                                                                                                                                                                                            |
| `src/views/Dashboard/Analysis.vue`                                                                                                                                                                                                        | `ElPopconfirm`, `updateSystem`                                                                                                                      | Remove unused component import and the unreachable handler. Keep dialogs, update API, timers, and all currently invoked handlers unchanged.                                                                                                                                                                                                                                                              |
| `src/views/DictionaryManagement/manage.vue`                                                                                                                                                                                               | formatter parameter `row`                                                                                                                           | Rename to `_row`; preserve callback arity so Element Plus continues supplying later positional arguments identically.                                                                                                                                                                                                                                                                                    |
| `src/views/Login/components/LoginForm.vue`                                                                                                                                                                                                | `ElLink`, `Icon`, `iconSize`, `iconColor`, `hoverColor`, `toRegister`                                                                               | Remove unused visual bindings and handler. Replace `const emit = defineEmits(['to-register'])` with bare `defineEmits(['to-register'])` so the public emitted-event contract remains declared. Login submission is untouched.                                                                                                                                                                            |
| `src/views/Login/Login.vue`                                                                                                                                                                                                               | `t`, `toRegister`, `toLogin`                                                                                                                        | Remove unused i18n binding and `toLogin`; replace `@to-register="toRegister"` with `@to-register="isLogin = false"` before removing `toRegister`, preserving the listener's current effect if the child emits later.                                                                                                                                                                                     |
| `src/views/Node/components/plugin.vue`, `src/views/Node/Node.vue`                                                                                                                                                                         | `h`, `watch`                                                                                                                                        | Remove unused imports only; node polling, restart/delete/log/plugin actions remain unchanged.                                                                                                                                                                                                                                                                                                            |
| `src/views/Plugins/components/ServerPlugin.vue`                                                                                                                                                                                           | `reCheckPluginApi`, `uninstallPluginApi`, `moduleColorMap`                                                                                          | Remove imports and the unused color map. Keep currently rendered install/delete/check actions and their APIs unchanged.                                                                                                                                                                                                                                                                                  |
| Asset result components `APP.vue`, `Crawler.vue`, `DirScan.vue`, `IP.vue`, `MP.vue`, `PageMonitoring.vue`, `RootDomain.vue`, `SensitiveInformation.vue`, `Subdomain.vue`, `SubdomainTakeover.vue`, `URL.vue`, `vul.vue`, `AssetInfo2.vue` | unused local `props` bindings                                                                                                                       | Change `const props = defineProps<...>()` to `defineProps<...>()`. This is mandatory to preserve runtime prop declarations, attribute handling, parent compatibility, and all 13 stable result-component contracts.                                                                                                                                                                                      |
| `src/views/Asset/components/AssetInfo2.vue`                                                                                                                                                                                               | `onMounted`, `watch`, Node `inspector.url`, `getScreenshot`, `action`                                                                               | Remove unused imports/functions plus their newly orphaned `getAssetScreenshotApi`, `useRouter`, and `push` bindings. The rendered screenshot path uses `handleImageClick` directly and remains unchanged.                                                                                                                                                                                                |
| `src/views/Asset/components/IP.vue`                                                                                                                                                                                                       | `h`, `nextTick`, `Ref`, `addTagApi`, `deleteTagApi`, formatter parameters `column`, `rowIndex`                                                      | Remove unused imports; rename positional parameters `_column` and `_rowIndex`. Keep IP queries, tags displayed by current columns, selection, and export behavior unchanged.                                                                                                                                                                                                                             |
| `src/views/Asset/components/PageMonitoring.vue`                                                                                                                                                                                           | `filterChange`                                                                                                                                      | Remove the unreferenced wrapper only. Keep the shared `filter` object and active `handleFilterSearch` flow unchanged.                                                                                                                                                                                                                                                                                    |
| `src/views/Asset/components/SensitiveInformation.vue`                                                                                                                                                                                     | `ElLink`, `Icon`                                                                                                                                    | Remove unused component imports only. Existing sensitive-result detail/export behavior is untouched.                                                                                                                                                                                                                                                                                                     |
| `src/views/Asset/components/vul.vue`                                                                                                                                                                                                      | `ElMessage`, `getPocContentApi`                                                                                                                     | Remove unused imports only. Current vulnerability detail and status actions use different active bindings and remain unchanged.                                                                                                                                                                                                                                                                          |
| `src/views/Asset/search/Csearch.vue`                                                                                                                                                                                                      | `nextTick`, `onMounted`, two unused watch values, `getIconByHash`, `clearAllTags`                                                                   | Remove unused imports/helpers; change both watchers to zero-argument callbacks. Keep immediate task-query tag injection, filter recomputation, close-one-tag behavior, exports, and task creation unchanged.                                                                                                                                                                                             |
| `src/views/Poc/components/Detail.vue`                                                                                                                                                                                                     | `ElInput`, `FormRules`, `ElSelectV2`, `ElTag`, `reactive`, `levelOptions`, tag-editor handlers                                                      | Remove the unused imports/options and the unreachable tag-editor state (`inputValue`, `inputVisible`, `InputRef`) with `nextTick`/`InputInstance`. Keep `dynamicTags` itself because it is submitted unchanged with POC updates.                                                                                                                                                                         |
| `src/views/Poc/Poc.vue`                                                                                                                                                                                                                   | `h`, `nextTick`, `Ref`, `InputInstance`, `getPocContentApi`, `addTagApi`, `deleteTagApi`, `rowStateMap`, `uploadSuccess`, callback `row` and `file` | Remove unused imports/state/handler; rename callback parameters `_row` and `_file` to preserve third-argument `tags` and second-argument `fileList`. Keep the active `handleUploadSuccess` flow and upload request unchanged.                                                                                                                                                                            |
| `src/views/Project/components/AddProject.vue`                                                                                                                                                                                             | ten unused Element Plus imports, `handleCheckAll`, `editTemplate`                                                                                   | Remove imports used only inside HTML comments and the two unreachable handlers. Removing `handleCheckAll` also makes `CheckboxValueType` and `indeterminate` unreachable, so remove those in the same edit. Do not remove the active project form, its payload, existing setup-time node/template GETs, or the currently mounted template dialog; this avoids changing network behavior in this cleanup. |
| `src/views/Project/components/ProjectList.vue`                                                                                                                                                                                            | `ElForm`, `ElFormItem`                                                                                                                              | Remove unused component imports only.                                                                                                                                                                                                                                                                                                                                                                    |
| `src/views/Project/detail/components/Dashboard.vue`                                                                                                                                                                                       | `watch`, `ElCollapseItem`, `ElCollapse`, destructured `flag`, `v-for` alias `index`                                                                 | Remove imports and `flag`; rename the alias to `_index` and keep `:key="_index"` to preserve existing keyed rendering exactly.                                                                                                                                                                                                                                                                           |
| `src/views/Project/detail/components/Service.vue`, `Subdomain.vue`                                                                                                                                                                        | `ElDivider`, `handleSearch`                                                                                                                         | Remove unused imports/handlers and the newly orphaned `searchParams` refs. These project tabs fetch with the existing literal empty search and use their active field-filter controls; list loading, selection, and export flows remain unchanged.                                                                                                                                                       |
| `src/views/Project/detail/ProjectDetail.vue`                                                                                                                                                                                              | `ContentDetailWrap`, `reactive`, `ref`, `useRouter`, `useRoute`, `DescriptionsSchema`, `getAssetDetailApi`                                          | Remove stale imports and the commented legacy fetch block only. Keep route component, tabs, Dashboard/Subdomain/Port/Service mounting, and route name unchanged.                                                                                                                                                                                                                                         |
| `src/views/Task/components/AddTask.vue`                                                                                                                                                                                                   | `ElInputNumber`, `ElText`, `toRefs`, two validator parameters `rule`                                                                                | Remove imports; rename validator parameters `_rule` so validation callback arity and value/callback positions remain unchanged.                                                                                                                                                                                                                                                                          |
| `src/views/Task/components/DetailTemplate.vue`                                                                                                                                                                                            | `ElTag`                                                                                                                                             | Remove unused component import only.                                                                                                                                                                                                                                                                                                                                                                     |
| `src/views/Task/components/ProgressInfo.vue`                                                                                                                                                                                              | `effect`, `ElTooltipProps`                                                                                                                          | Remove unused value/type imports only.                                                                                                                                                                                                                                                                                                                                                                   |
| `src/views/Task/ScanTemplate.vue`                                                                                                                                                                                                         | `h`, `ElSwitch`                                                                                                                                     | Remove unused imports only.                                                                                                                                                                                                                                                                                                                                                                              |
| `src/views/Task/Task.vue`                                                                                                                                                                                                                 | `resolveComponent`, `ElSelect`, `ElOption`                                                                                                          | Remove the three old imports only. Do not change the two new task-result destinations, router query handling, task table, dialogs, or task APIs.                                                                                                                                                                                                                                                         |

### Nine active type-contract errors

| Root cause                                                                                                                   | Diagnostics | Minimal correction                                                                                                                                                                                                                 | Business-impact judgment                                                                                                                                                                    |
| ---------------------------------------------------------------------------------------------------------------------------- | ----------: | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Csearch.getElTableExpose` is declared `() => void` but every parent passes async `useTable().tableMethods.getElTableExpose` |           1 | Declare a narrow async structural return type containing `getSelectionRows(): Array<{ id: string }>` and `undefined`.                                                                                                              | Type-only correction; emitted JS and selection behavior do not change. Test all 13 consumers because this is a shared component.                                                            |
| Optional `changeStatisticsHidden` is invoked without checking it                                                             |           1 | Use optional invocation in the existing `@change` expression.                                                                                                                                                                      | Non-asset result tabs do not provide this callback. Guard prevents a possible runtime exception; AssetInfo2 still invokes it normally.                                                      |
| Dashboard API is typed as a nested array wrapper and `.catch(() => {})` makes the result possibly `void`                     |           5 | Type `/api/assets/statistics` as `IResponse<DashboardTotalTypes>` with transport field `assetCount`; rename the local typo `asetCount` and its single template binding; use `try/catch/finally`, leaving zero defaults on failure. | Success payload and displayed number remain unchanged. Failure behavior improves from a secondary `res.data` exception to stable zero cards; verify exactly one GET and loading completion. |
| Node usage tags pass invalid empty string type                                                                               |           2 | Replace the low-usage branch `''` with `undefined`, leaving `warning` and `danger` thresholds unchanged.                                                                                                                           | `undefined` matches an omitted Element Plus prop and preserves the default low-usage tag style. Compare DOM classes at `<50`, `50-79.99`, and `>=80`.                                       |

---

## Execution setup: commit this reviewed plan

The plan file is intentionally created before implementation and may still be untracked when a fresh
execution window starts. Commit it separately so documentation is never mixed into a business-code
commit:

```powershell
git add -- docs/superpowers/plans/2026-07-18-frontend-tscheck-baseline-remediation-plan.md
git commit -m 'docs: add frontend tscheck remediation plan'
```

Expected: one documentation commit followed by the five implementation commits below.

### Task 1: Remove five confirmed unreachable legacy SFCs

**Files:**

- Delete: `frontend/src/views/Asset/components/assetInfo.vue`
- Delete: `frontend/src/views/Asset/detail/AssetDetail.vue`
- Delete: `frontend/src/views/Setting/Subfinder.vue`
- Delete: `frontend/src/views/Task/ScheduledTask copy.vue`
- Delete: `frontend/src/views/Task/components/ProgressInfo.bak.vue`

**Interfaces:**

- Consumes: current router and static import graph.
- Produces: active SFC graph unchanged; 16 diagnostics removed.

- [ ] **Step 1: Re-run the reference proof before deletion**

Run from repository root:

```powershell
rg -n --glob '!frontend/node_modules/**' --glob '!cmd/main/static/**' `
  'ProgressInfo\.bak|assetInfo\.vue|detail/AssetDetail\.vue|Setting/Subfinder\.vue|ScheduledTask copy\.vue' `
  frontend/src
rg -n 'AssetInfo2|AssetDetail2|Configuration/Subfinder\.vue|ScheduledTask\.vue|ProgressInfo\.vue' frontend/src
```

Expected: the first command has no matches; the second shows the active router/import paths described in the inventory.

- [ ] **Step 2: Verify the target slice is red**

```powershell
$output = & npm --prefix frontend run ts:check 2>&1
$output | Select-String 'assetInfo\.vue|AssetDetail\.vue|Setting/Subfinder\.vue|ScheduledTask copy\.vue|ProgressInfo\.bak\.vue'
```

Expected: exactly 16 matching diagnostics.

- [ ] **Step 3: Delete each explicit file separately**

Use `apply_patch` once per file. Do not use a wildcard, recursive command, or a multi-file deletion command.

- [ ] **Step 4: Verify the active replacements still parse and build**

```powershell
$output = & npm --prefix frontend run ts:check 2>&1
$legacy = $output | Select-String 'assetInfo\.vue|AssetDetail\.vue|Setting/Subfinder\.vue|ScheduledTask copy\.vue|ProgressInfo\.bak\.vue'
if ($legacy) { $legacy; exit 1 }
npm --prefix frontend exec -- vite -- build --mode pro
```

Expected: no legacy-file diagnostics; Vite production build exits `0`.

- [ ] **Step 5: Commit only the five deletions**

```powershell
git add -- 'frontend/src/views/Asset/components/assetInfo.vue'
git add -- 'frontend/src/views/Asset/detail/AssetDetail.vue'
git add -- 'frontend/src/views/Setting/Subfinder.vue'
git add -- 'frontend/src/views/Task/ScheduledTask copy.vue'
git add -- 'frontend/src/views/Task/components/ProgressInfo.bak.vue'
git commit -m 'chore: remove unreachable frontend legacy views'
```

### Task 2: Clean shared, platform, login, and API unused declarations

**Files:**

- Modify: `frontend/src/api/plugins/index.ts`
- Modify: `frontend/src/api/poc/index.ts`
- Modify: `frontend/src/api/task/index.ts`
- Modify: `frontend/src/components/ContextMenu/src/ContextMenu.vue`
- Modify: `frontend/src/components/Setting/src/components/InterfaceDisplay.vue`
- Modify: `frontend/src/store/modules/app.ts`
- Modify: `frontend/src/store/modules/user.ts`
- Modify: `frontend/src/views/Configuration/system.vue`
- Modify: `frontend/src/views/Dashboard/Analysis.vue`
- Modify: `frontend/src/views/DictionaryManagement/manage.vue`
- Modify: `frontend/src/views/Login/components/LoginForm.vue`
- Modify: `frontend/src/views/Login/Login.vue`
- Modify: `frontend/src/views/Node/components/plugin.vue`
- Modify: `frontend/src/views/Node/Node.vue`
- Modify: `frontend/src/views/Plugins/components/ServerPlugin.vue`

**Interfaces:**

- Consumes: current public LoginForm event, store actions, dashboard timers, node/plugin APIs.
- Produces: identical active runtime interfaces with 24 unused diagnostics removed.

- [ ] **Step 1: Capture the target diagnostics and login behavior before editing**

```powershell
$pattern = 'src/(api/(plugins|poc|task)|components/(ContextMenu|Setting)|store/modules|views/(Configuration/system|Dashboard/Analysis|DictionaryManagement/manage|Login|Node|Plugins))'
$output = & npm --prefix frontend run ts:check 2>&1
$target = $output | Select-String $pattern | Select-String 'TS6133|TS6192|TS6196'
$target
if ($target.Count -ne 24) { throw "Expected 24 target diagnostics, got $($target.Count)" }
```

Manually record that valid credentials still submit once, invalid credentials still show the existing error, and the login page registers an `@to-register` listener without displaying a registration control.

- [ ] **Step 2: Apply compile-only import and parameter cleanup**

Remove exactly the declarations listed in the inventory. Preserve positional callbacks with underscore names, for example:

```ts
formatter: (_row: Recordable, __: TableColumn, cellValue: string) => {
  // existing formatter body
}
```

- [ ] **Step 3: Preserve the LoginForm event contract while removing dead bindings**

Use these exact shapes:

```ts
defineEmits(['to-register'])
```

```vue
<LoginForm
  v-if="isLogin"
  class="p-20px h-auto m-auto lt-xl:rounded-3xl lt-xl:light:bg-white"
  @to-register="isLogin = false"
/>
```

Do not change the login API call, token storage, permission loading, redirect calculation, or route generation.

- [ ] **Step 4: Verify the task slice is green**

```powershell
$output = & npm --prefix frontend run ts:check 2>&1
$target = $output | Select-String $pattern | Select-String 'TS6133|TS6192|TS6196'
if ($target) { $target; exit 1 }
```

Expected: no diagnostics from the listed shared/platform files.

- [ ] **Step 5: Run targeted formatting and commit**

```powershell
npm --prefix frontend exec -- prettier -- --check `
  src/api/plugins/index.ts src/api/poc/index.ts src/api/task/index.ts `
  src/components/ContextMenu/src/ContextMenu.vue `
  src/components/Setting/src/components/InterfaceDisplay.vue `
  src/store/modules/app.ts src/store/modules/user.ts `
  src/views/Configuration/system.vue src/views/Dashboard/Analysis.vue `
  src/views/DictionaryManagement/manage.vue src/views/Login/components/LoginForm.vue `
  src/views/Login/Login.vue src/views/Node/components/plugin.vue src/views/Node/Node.vue `
  src/views/Plugins/components/ServerPlugin.vue
git add -- frontend/src/api/plugins/index.ts frontend/src/api/poc/index.ts frontend/src/api/task/index.ts
git add -- frontend/src/components/ContextMenu/src/ContextMenu.vue frontend/src/components/Setting/src/components/InterfaceDisplay.vue
git add -- frontend/src/store/modules/app.ts frontend/src/store/modules/user.ts
git add -- frontend/src/views/Configuration/system.vue frontend/src/views/Dashboard/Analysis.vue frontend/src/views/DictionaryManagement/manage.vue
git add -- frontend/src/views/Login/components/LoginForm.vue frontend/src/views/Login/Login.vue
git add -- frontend/src/views/Node/components/plugin.vue frontend/src/views/Node/Node.vue frontend/src/views/Plugins/components/ServerPlugin.vue
git commit -m 'chore: clean shared frontend declarations'
```

### Task 3: Clean unused declarations in active asset views without changing contracts

**Files:**

- Modify: `frontend/src/views/Asset/components/APP.vue`
- Modify: `frontend/src/views/Asset/components/AssetInfo2.vue`
- Modify: `frontend/src/views/Asset/components/Crawler.vue`
- Modify: `frontend/src/views/Asset/components/DirScan.vue`
- Modify: `frontend/src/views/Asset/components/IP.vue`
- Modify: `frontend/src/views/Asset/components/MP.vue`
- Modify: `frontend/src/views/Asset/components/PageMonitoring.vue`
- Modify: `frontend/src/views/Asset/components/RootDomain.vue`
- Modify: `frontend/src/views/Asset/components/SensitiveInformation.vue`
- Modify: `frontend/src/views/Asset/components/Subdomain.vue`
- Modify: `frontend/src/views/Asset/components/SubdomainTakeover.vue`
- Modify: `frontend/src/views/Asset/components/URL.vue`
- Modify: `frontend/src/views/Asset/components/vul.vue`
- Modify: `frontend/src/views/Asset/search/Csearch.vue`

**Interfaces:**

- Consumes: all existing result-component props, `Csearch` filters, task-query compatibility, table selections, exports, and detail dialogs.
- Produces: the same 13 component prop declarations and stable mounts with 36 unused diagnostics removed.

- [ ] **Step 1: Verify the asset unused slice is red**

```powershell
$output = & npm --prefix frontend run ts:check 2>&1
$target = $output | Select-String 'src/views/Asset/' | Select-String 'TS6133|TS6192|TS6196'
$target
if ($target.Count -ne 36) { throw "Expected 36 asset unused diagnostics, got $($target.Count)" }
```

- [ ] **Step 2: Preserve each prop macro while dropping only its local binding**

For every unused `props` binding listed in the inventory, apply this exact transformation and leave the type body unchanged:

```ts
// before
const props = defineProps<{
  projectList: Project[]
  taskList: { id: string; name: string }[]
}>()

// after
defineProps<{
  projectList: Project[]
  taskList: { id: string; name: string }[]
}>()
```

Do not apply this to `Csearch.vue`, which actively uses its `props` binding.

- [ ] **Step 3: Remove the exact asset imports, locals, and helpers in the inventory**

For destructured callback arguments, retain the supplied object shape while aliasing unused fields:

```ts
const spanMethod = ({ row, column: _column, rowIndex: _rowIndex, columnIndex }) => {
  // existing span calculation body
}
```

For watches that ignore the new value, keep the same source and timing:

```ts
watch(
  () => projectValue.value,
  () => {
    filterChange()
  },
)

watch(
  () => taskValue.value,
  () => {
    filterChange()
  },
)
```

- [ ] **Step 4: Verify no target unused diagnostics remain**

```powershell
$output = & npm --prefix frontend run ts:check 2>&1
$target = $output | Select-String 'src/views/Asset/' | Select-String 'TS6133|TS6192|TS6196'
if ($target) { $target; exit 1 }
```

- [ ] **Step 5: Run asset navigation and SFC regression checks**

```powershell
npm --prefix frontend run verify:asset-navigation
npm --prefix frontend exec -- prettier -- --check 'src/views/Asset/**/*.{ts,vue}'
```

Expected: navigation contract passes; Prettier reports all matched files formatted.

Manually verify all 13 result panels remain mounted once, task query tags still filter, selection/export still use selected IDs, asset detail still opens, and the Network panel shows no added request on section/tab changes.

- [ ] **Step 6: Commit only asset cleanup files**

```powershell
git add -- frontend/src/views/Asset/components/APP.vue frontend/src/views/Asset/components/AssetInfo2.vue
git add -- frontend/src/views/Asset/components/Crawler.vue frontend/src/views/Asset/components/DirScan.vue frontend/src/views/Asset/components/IP.vue
git add -- frontend/src/views/Asset/components/MP.vue frontend/src/views/Asset/components/PageMonitoring.vue frontend/src/views/Asset/components/RootDomain.vue
git add -- frontend/src/views/Asset/components/SensitiveInformation.vue frontend/src/views/Asset/components/Subdomain.vue
git add -- frontend/src/views/Asset/components/SubdomainTakeover.vue frontend/src/views/Asset/components/URL.vue frontend/src/views/Asset/components/vul.vue
git add -- frontend/src/views/Asset/search/Csearch.vue
git commit -m 'chore: clean asset view declarations'
```

### Task 4: Clean unused declarations in POC, project, and task views

**Files:**

- Modify: `frontend/src/views/Poc/components/Detail.vue`
- Modify: `frontend/src/views/Poc/Poc.vue`
- Modify: `frontend/src/views/Project/components/AddProject.vue`
- Modify: `frontend/src/views/Project/components/ProjectList.vue`
- Modify: `frontend/src/views/Project/detail/components/Dashboard.vue`
- Modify: `frontend/src/views/Project/detail/components/Service.vue`
- Modify: `frontend/src/views/Project/detail/components/Subdomain.vue`
- Modify: `frontend/src/views/Project/detail/ProjectDetail.vue`
- Modify: `frontend/src/views/Task/components/AddTask.vue`
- Modify: `frontend/src/views/Task/components/DetailTemplate.vue`
- Modify: `frontend/src/views/Task/components/ProgressInfo.vue`
- Modify: `frontend/src/views/Task/ScanTemplate.vue`
- Modify: `frontend/src/views/Task/Task.vue`

**Interfaces:**

- Consumes: POC save/import payloads, project create/edit payloads, project detail route, task validators, current task-result destinations.
- Produces: identical active behavior with all remaining 60 unused diagnostics removed.

- [ ] **Step 1: Verify this unused slice is red**

```powershell
$output = & npm --prefix frontend run ts:check 2>&1
$target = $output | Select-String 'src/views/(Poc|Project|Task)/' | Select-String 'TS6133|TS6192|TS6196'
$target
if ($target.Count -ne 60) { throw "Expected 60 POC/project/task unused diagnostics, got $($target.Count)" }
```

- [ ] **Step 2: Remove dormant POC editor declarations without changing submitted tags**

Keep the active submission lines using `dynamicTags.value`. Remove only the unused tag editor UI state and helpers. Preserve callback positions:

```ts
formatter: (_row: Recordable, __: TableColumn, tags: string[]) => {
  // existing formatter body
}

const handleFileChange = (_file, fileList) => {
  if (fileList.length > 0) {
    upload.value!.submit()
  }
}
```

- [ ] **Step 3: Remove project declarations while preserving active routes and requests**

Keep `ProjectDetail.vue` and its four tab components. In project Dashboard preserve index-based keys with:

```vue
<template v-for="(o, _index) in projectInfo.domain" :key="_index">
  <div class="text item">{{ o }}</div>
</template>
```

Change `const { color, flag } = levelMap[item._id]` to `const { color } = levelMap[item._id]`. Do not remove `getNodeList()` or `getTemplateList()` from AddProject in this type-only change, because that would alter current request timing.

In AddProject, remove `CheckboxValueType` and `const indeterminate = ref(false)` together with `handleCheckAll`; otherwise the cleanup would introduce new unused diagnostics.

- [ ] **Step 4: Remove task imports and preserve validator signatures**

```ts
validator: (_rule, value, callback) => {
  // existing validation logic unchanged
}
```

Do not change `AddTask` props, task API calls, current filter/query behavior, or Task.vue result-menu targets.

- [ ] **Step 5: Verify the slice is green**

```powershell
$output = & npm --prefix frontend run ts:check 2>&1
$target = $output | Select-String 'src/views/(Poc|Project|Task)/' | Select-String 'TS6133|TS6192|TS6196'
if ($target) { $target; exit 1 }
```

- [ ] **Step 6: Run route and workflow smoke tests**

Manually verify:

1. POC list loads; edit saves the same `id/name/content/level/tags`; import submits once and refreshes once.
2. Project create/edit sends the same payload and still performs the same setup-time node/template GETs.
3. `/project-management/project-detail?id=<valid-id>` renders Overview, Subdomain, Port, and Service tabs.
4. Task creation hour/minute validators retain their current accepted/rejected values.
5. Task result dropdown still has the two current destinations and preserves query parameters.

- [ ] **Step 7: Format and commit**

```powershell
npm --prefix frontend exec -- prettier -- --check 'src/views/{Poc,Project,Task}/**/*.vue'
git add -- frontend/src/views/Poc/components/Detail.vue frontend/src/views/Poc/Poc.vue
git add -- frontend/src/views/Project/components/AddProject.vue frontend/src/views/Project/components/ProjectList.vue
git add -- frontend/src/views/Project/detail/components/Dashboard.vue frontend/src/views/Project/detail/components/Service.vue
git add -- frontend/src/views/Project/detail/components/Subdomain.vue frontend/src/views/Project/detail/ProjectDetail.vue
git add -- frontend/src/views/Task/components/AddTask.vue frontend/src/views/Task/components/DetailTemplate.vue
git add -- frontend/src/views/Task/components/ProgressInfo.vue frontend/src/views/Task/ScanTemplate.vue frontend/src/views/Task/Task.vue
git commit -m 'chore: clean poc project and task declarations'
```

### Task 5: Repair the nine active type contracts

**Files:**

- Modify: `frontend/src/views/Asset/search/Csearch.vue`
- Modify: `frontend/src/api/dashboard/analysis/index.ts`
- Modify: `frontend/src/api/dashboard/analysis/types.ts`
- Modify: `frontend/src/views/Dashboard/components/PanelGroup.vue`
- Modify: `frontend/src/views/Node/Node.vue`

**Interfaces:**

- Consumes: async table expose returned by `useTable`, optional asset-statistics visibility callback, backend `StatisticsData`, Element Plus tag props.
- Produces: correctly typed selection, stable dashboard failure handling, and valid tag props with unchanged thresholds.

- [ ] **Step 1: Verify exactly nine active type diagnostics remain**

```powershell
$output = & npm --prefix frontend run ts:check 2>&1
$output
$errors = $output | Select-String 'error TS'
if ($errors.Count -ne 9) { throw "Expected 9 active type diagnostics, got $($errors.Count)" }
```

- [ ] **Step 2: Correct the narrow Csearch table interface and optional callback**

Add this local interface above `defineProps`:

```ts
interface SelectionTableExpose {
  getSelectionRows: () => Array<{ id: string }>
}
```

Change only this prop type:

```ts
getElTableExpose: () => Promise<SelectionTableExpose | undefined>
```

Guard the optional visibility callback in the existing template:

```vue
@change="changeStatisticsHidden?.(localStatisticsHidden)"
```

Do not alter `getIds`, selected-row mapping, delete/export/task payloads, or any parent `useTable` implementation.

- [ ] **Step 3: Align dashboard transport types with the Go response**

Use this response model in `types.ts`:

```ts
export type DashboardTotalTypes = {
  assetCount: number
  subdomainCount: number
  sensitiveCount: number
  urlCount: number
  vulnerabilityCount: number
}
```

Use this API signature in `index.ts` and remove the incorrect nested wrapper interface:

```ts
export const getAssetStatisticsApi = (): Promise<IResponse<DashboardTotalTypes>> => {
  return request.get({ url: '/api/assets/statistics' })
}
```

In `PanelGroup.vue`, initialize `totalState.assetCount` instead of `totalState.asetCount`, update the one CountTo binding to `totalState.assetCount`, and use explicit success/failure handling:

```ts
const getCount = async () => {
  try {
    const res = await getAssetStatisticsApi()
    totalState.assetCount = res.data.assetCount
    totalState.subdomainCount = res.data.subdomainCount
    totalState.sensitiveCount = res.data.sensitiveCount
    totalState.urlCount = res.data.urlCount
    totalState.vulnerabilityCount = res.data.vulnerabilityCount
  } catch (error) {
    console.error('Error fetching asset statistics:', error)
  } finally {
    loading.value = false
  }
}
```

- [ ] **Step 4: Use an omitted tag type for low node utilization**

Apply the same expression to CPU and memory columns:

```ts
type: numericValue < 50 ? undefined : numericValue < 80 ? 'warning' : 'danger'
```

Do not change parsing, rounding, thresholds, labels, or displayed percentages.

- [ ] **Step 5: Run the global green check**

```powershell
npm --prefix frontend run ts:check
```

Expected: exit `0` with no TypeScript diagnostics.

- [ ] **Step 6: Run targeted format/lint checks and commit**

```powershell
npm --prefix frontend exec -- prettier -- --check `
  src/views/Asset/search/Csearch.vue src/api/dashboard/analysis/index.ts `
  src/api/dashboard/analysis/types.ts src/views/Dashboard/components/PanelGroup.vue `
  src/views/Node/Node.vue
npm --prefix frontend exec -- eslint -- `
  src/views/Asset/search/Csearch.vue src/api/dashboard/analysis/index.ts `
  src/api/dashboard/analysis/types.ts src/views/Dashboard/components/PanelGroup.vue `
  src/views/Node/Node.vue
git add -- frontend/src/views/Asset/search/Csearch.vue frontend/src/api/dashboard/analysis/index.ts
git add -- frontend/src/api/dashboard/analysis/types.ts frontend/src/views/Dashboard/components/PanelGroup.vue frontend/src/views/Node/Node.vue
git commit -m 'fix: align active frontend type contracts'
```

### Task 6: Full regression and scope proof

**Files:**

- Verify only; modify no business files unless a preceding target check exposes a regression.

**Interfaces:**

- Consumes: all five implementation commits.
- Produces: zero-error type-check and evidence that active behavior and backend scope remain unchanged.

- [ ] **Step 1: Run automated verification**

```powershell
npm --prefix frontend run ts:check
npm --prefix frontend run verify:asset-navigation
npm --prefix frontend exec -- vite -- build --mode pro
git diff --check
```

Expected: all commands exit `0`; `ts:check` reports zero diagnostics.

- [ ] **Step 2: Parse every remaining Vue SFC**

```powershell
Set-Location frontend
node --input-type=module -e "import fs from 'node:fs'; import path from 'node:path'; import { parse } from '@vue/compiler-sfc'; const walk=(d)=>fs.readdirSync(d,{withFileTypes:true}).flatMap(e=>e.isDirectory()?walk(path.join(d,e.name)):[path.join(d,e.name)]); const failures=[]; for(const file of walk('src').filter(f=>f.endsWith('.vue'))){const r=parse(fs.readFileSync(file,'utf8'),{filename:file}); if(r.errors.length) failures.push([file,r.errors]);} if(failures.length){console.error(failures);process.exit(1)} console.log('All Vue SFCs parsed')"
Set-Location ..
```

Expected: `All Vue SFCs parsed`.

- [ ] **Step 3: Prove frontend-only scope relative to the execution base**

At execution start record `$implementationBase = git rev-parse HEAD`. After all commits run:

```powershell
git diff --exit-code $implementationBase -- internal pkg cmd main
git status --short
```

Expected: zero backend diff; worktree clean after commits.

- [ ] **Step 4: Complete browser regression at 1366x768 and 1920x1080**

Verify:

1. Login succeeds/fails as before; no registration UI unexpectedly appears.
2. Dashboard issues one `/api/assets/statistics` GET, renders all five counts on success, and leaves zero cards without an uncaught exception on failure.
3. Node CPU/memory tags retain low/default, warning, and danger visual states at the same thresholds.
4. Asset navigation, query preservation, task tag, table selection, delete/export/task actions, detail dialog, and all 13 stable mounts remain unchanged.
5. Project create/edit, detail tabs, POC edit/import, scan task, scheduled task, and scan template flows still work.
6. Network comparison shows no added requests; AddProject retains its existing node/template requests.

- [ ] **Step 5: Record final evidence**

Report the documentation commit and five implementation commits, zero-error `ts:check`, build/lint/parse results, frontend-only diff proof, browser routes exercised, viewport coverage, and any manual item that could not be verified because a backend/login fixture was unavailable.

## Self-review results

- All 145 baseline diagnostics are accounted for: 16 removed with five unreachable files, 120 unused diagnostics cleaned in active code, and nine active type-contract diagnostics repaired.
- No task changes compiler strictness, suppresses diagnostics, or changes backend/API request shapes.
- Active routes and component contracts are explicitly preserved; `ProjectDetail.vue` is not misclassified as dead.
- Potentially behavior-sensitive cleanup is isolated: Login emitted-event metadata is retained, AddProject request timing is retained, callback arity is retained, and asset props macros are retained.
- Final verification includes type-check, navigation contract, SFC parse, targeted lint/format, production build, diff check, frontend-only scope proof, viewport checks, URL/keyboard checks, stable mounting, and Network comparison.
