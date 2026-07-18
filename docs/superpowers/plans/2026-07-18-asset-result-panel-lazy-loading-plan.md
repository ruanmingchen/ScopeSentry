# Asset Result Panel Lazy Loading Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking. Use superpowers:test-driven-development for the Red/Green change and superpowers:verification-before-completion before the final commit.

**Goal:** Keep all external-asset and web-risk tab headers available while mounting and loading only the initially active result panel and panels the user subsequently activates.

**Architecture:** Continue using the existing nested Element Plus `ElTabs`/`ElTabPane` structure and all 13 statically declared result components. Enable `ElTabPane.lazy` at both section and result levels so Element Plus defers each inactive pane's slot, records it as loaded after first activation, and then preserves the mounted instance. Do not introduce `v-if`, dynamic components, a new request layer, or backend/API changes.

**Tech Stack:** Vue 3.3.10, TypeScript 5.3.3, Element Plus declared as `^2.4.3` and resolved by the current lockfile/install as 2.6.3, Vite 5, the existing `verify:asset-navigation` contract script.

## Global Constraints

- Run every read, edit, Git, build, and verification command with `D:\CodeWork\ScopeSentry\.worktrees\external-assets-web-risk-navigation` or its `frontend` directory as the explicit working directory.
- Frontend only. Do not modify `internal`, `pkg`, `cmd`, `main`, Go services, MongoDB, Redis, NodeTask/TaskInfo, scanning nodes, or plugin protocols.
- Preserve all existing routes, query parameters, API URLs, methods, request bodies, filtering, exporting, details, task creation, and task-result navigation.
- Preserve all 13 result components as one static declaration each and retain every component's existing `defineProps` contract.
- The default active result panel loads on initial page entry. An inactive result panel does not mount or request data until it becomes active for the first time.
- After a panel's first activation, switching away and back must reuse the mounted instance and must not repeat its initialization request merely because of the tab switch.
- Preserve the `AppView.vue` route-key exception that keeps `/asset-information/index` mounted across `section` and `tab` query changes.
- Do not use `v-if`, dynamic `component :is`, `@ts-ignore`, `@ts-nocheck`, dummy `void`, unjustified `any`, or TypeScript/lint rule weakening to implement the optimization.
- Do not reinstall frontend dependencies. Do not modify generated output under `cmd/main/static`.
- Stage only the exact files named by the task. Do not use `git add .`. Do not push or merge.

## Current Evidence and Expected Result

- Current `Asset.vue` contains 15 `ElTabPane` declarations: two section panes plus 13 result panes, all explicitly configured with `:lazy="false"`.
- Each result component contains `Csearch.vue`; its initial `tagClickFilterSearch()` invokes the component's query callback when the component mounts.
- The captured page-load window contained 60 requests across 27 API paths. Hidden result endpoints were requested even though their tabs had not been visited.
- With this plan implemented, the initial `external-assets/overview` route may request shared project/task options and overview APIs, but it must not request IP, root-domain, subdomain, URL, application, mini-program, vulnerability, sensitive-information, directory-scan, takeover, page-monitoring, or crawler result endpoints.
- A direct route such as `#/asset-information/index?section=web-risk&tab=page-monitoring` must initially mount Page Monitoring instead of Overview and must leave all other result panels unmounted.

## Planning-Session Handoff Prerequisite

Before opening the implementation task, the planning-session owner must commit this plan by itself from the worktree root:

```powershell
git add docs/superpowers/plans/2026-07-18-asset-result-panel-lazy-loading-plan.md
git diff --cached --check
git diff --cached --name-only
git commit -m "docs: add asset result lazy-loading plan"
git status --short
```

Expected:

- The staged-name output contains only `docs/superpowers/plans/2026-07-18-asset-result-panel-lazy-loading-plan.md`.
- The commit succeeds and its SHA is recorded for the completion report.
- `git status --short` is empty before the implementation worker begins Task 1.
- The implementation worker verifies this prerequisite instead of recommitting the plan document.

---

### Task 1: Enforce and implement lazy result-panel mounting

**Files:**
- Modify: `frontend/scripts/verify-external-asset-navigation.ts`
- Modify: `frontend/src/views/Asset/Asset.vue:146-229`

**Interfaces:**
- Consumes: Element Plus `ElTabPane` Boolean prop `lazy`; existing `activeSection`, `externalAssetTab`, and `webRiskTab` models; existing route-query synchronization.
- Produces: exactly 15 lazy pane declarations while preserving exactly one static mount point for each of the 13 result components.

- [ ] **Step 1: Add a failing lazy-mount contract check**

In the existing `if (readFileSync(assetVuePath, 'utf8').includes('asset-navigation'))` block, immediately after `const source = readFileSync(assetVuePath, 'utf8')`, add:

```ts
  const paneTags = source.match(/<ElTabPane\b[\s\S]*?>/g) || []
  assert.equal(paneTags.length, 15, 'exactly two section panes and 13 result panes must exist')
  for (const paneTag of paneTags) {
    assert.match(paneTag, /:lazy="true"/, 'every asset section and result pane must be lazy')
  }
  assert.doesNotMatch(source, /:lazy="false"/, 'eager asset panes are forbidden')
```

Keep the existing assertions that each component appears exactly once, `v-if` is forbidden, dynamic components are forbidden, query changes use `router.replace`, and tab changes retain the resize recalculation path.

- [ ] **Step 2: Run the focused check and confirm Red**

Run from `frontend`:

```powershell
npm run verify:asset-navigation
```

Expected: FAIL at `every asset section and result pane must be lazy` because the current pane tags contain `:lazy="false"`. Confirm the failure is caused only by the newly added assertion before editing `Asset.vue`.

- [ ] **Step 3: Enable lazy rendering on every section and result pane**

In `frontend/src/views/Asset/Asset.vue`, retain the existing component hierarchy and change the pane declarations to the following final template structure:

```vue
    <ElTabs
      ref="sectionTabsRef"
      v-model="activeSection"
      class="asset-navigation__sections"
      type="card"
      @tab-change="handleSectionChange"
    >
      <ElTabPane :label="t('assetNavigation.externalAssets')" name="external-assets" :lazy="true">
        <ElTabs
          ref="externalTabsRef"
          v-model="externalAssetTab"
          class="asset-navigation__results"
          @tab-change="handleExternalTabChange"
        >
          <ElTabPane :label="t('assetNavigation.overview')" name="overview" :lazy="true">
            <AssetInfo2 :projectList="projectList" :taskList="taskList" />
          </ElTabPane>
          <ElTabPane :label="t('assetNavigation.ipServices')" name="ip-services" :lazy="true">
            <IP :projectList="projectList" :taskList="taskList" />
          </ElTabPane>
          <ElTabPane :label="t('assetNavigation.rootDomains')" name="root-domains" :lazy="true">
            <RootDomain :projectList="projectList" :taskList="taskList" />
          </ElTabPane>
          <ElTabPane :label="t('assetNavigation.subdomains')" name="subdomains" :lazy="true">
            <Subdomain :projectList="projectList" :taskList="taskList" />
          </ElTabPane>
          <ElTabPane :label="t('assetNavigation.urlAssets')" name="url-assets" :lazy="true">
            <URL :projectList="projectList" :taskList="taskList" />
          </ElTabPane>
          <ElTabPane :label="t('assetNavigation.applications')" name="applications" :lazy="true">
            <APP :projectList="projectList" :taskList="taskList" />
          </ElTabPane>
          <ElTabPane :label="t('assetNavigation.miniPrograms')" name="mini-programs" :lazy="true">
            <MP :projectList="projectList" :taskList="taskList" />
          </ElTabPane>
        </ElTabs>
      </ElTabPane>

      <ElTabPane :label="t('assetNavigation.webRisk')" name="web-risk" :lazy="true">
        <ElTabs
          ref="webRiskTabsRef"
          v-model="webRiskTab"
          class="asset-navigation__results"
          @tab-change="handleWebRiskTabChange"
        >
          <ElTabPane :label="t('assetNavigation.vulnerability')" name="vulnerability" :lazy="true">
            <vul :projectList="projectList" :taskList="taskList" />
          </ElTabPane>
          <ElTabPane
            :label="t('assetNavigation.sensitiveInformation')"
            name="sensitive-information"
            :lazy="true"
          >
            <SensitiveInformation :projectList="projectList" :taskList="taskList" />
          </ElTabPane>
          <ElTabPane :label="t('assetNavigation.directories')" name="directories" :lazy="true">
            <DirScan :projectList="projectList" :taskList="taskList" />
          </ElTabPane>
          <ElTabPane
            :label="t('assetNavigation.subdomainTakeover')"
            name="subdomain-takeover"
            :lazy="true"
          >
            <SubdomainTakeover :projectList="projectList" :taskList="taskList" />
          </ElTabPane>
          <ElTabPane
            :label="t('assetNavigation.pageMonitoring')"
            name="page-monitoring"
            :lazy="true"
          >
            <PageMonitoring :projectList="projectList" :taskList="taskList" />
          </ElTabPane>
          <ElTabPane name="crawler-data" :lazy="true">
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
```

Do not change imports, tab names, labels, component props, route handling, `recalculateLayout`, or child components.

- [ ] **Step 4: Run the focused check and confirm Green**

Run from `frontend`:

```powershell
npm run verify:asset-navigation
```

Expected: PASS with `external asset navigation contract: PASS`.

- [ ] **Step 5: Run targeted static validation**

Run from `frontend`:

```powershell
npm run ts:check
npx eslint scripts/verify-external-asset-navigation.ts src/views/Asset/Asset.vue
npx prettier --check scripts/verify-external-asset-navigation.ts src/views/Asset/Asset.vue
```

Expected: all commands exit 0. If a new failure appears, stop and identify whether the new test or the lazy-prop change caused it before making any additional edit.

- [ ] **Step 6: Parse every Vue SFC**

Run from `frontend`:

```powershell
@'
const { readdirSync, readFileSync } = require('node:fs')
const { join } = require('node:path')
const { parse } = require('@vue/compiler-sfc')

const walk = (dir) => readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
  const path = join(dir, entry.name)
  return entry.isDirectory() ? walk(path) : path.endsWith('.vue') ? [path] : []
})

for (const file of walk('src')) {
  const { errors } = parse(readFileSync(file, 'utf8'), { filename: file })
  if (errors.length) throw new Error(`${file}: ${errors.join('\n')}`)
}
console.log('all Vue SFCs parse: PASS')
'@ | node
```

Expected: `all Vue SFCs parse: PASS`.

- [ ] **Step 7: Perform browser and Network regression against the configured server**

Use the existing frontend dev server and the configured proxy target `http://192.168.77.128:8082`. Clear the Network log before each scenario.

1. Open `http://127.0.0.1:4000/#/asset-information/index` and reload once.
   - Expected visible panel: Overview.
   - Expected initial result requests: Overview-related APIs only, plus shared `/api/project/all`, `/api/task/names`, and normal layout/version requests.
   - Forbidden before visiting their tabs: `/api/assets/ip`, `/api/assets/root_domain`, `/api/assets/subdomain`, `/api/assets/url`, `/api/assets/app`, `/api/assets/mp`, `/api/assets/vulnerability`, `/api/assets/sensitive`, `/api/assets/dirscan`, `/api/assets/subdomain/taker`, `/api/assets/page-monitoring`, and `/api/assets/crawler`.
2. Click IP Services once.
   - Expected: IP mounts and `/api/assets/ip` is requested.
   - Switch to Overview and back to IP Services.
   - Expected: no additional initialization request solely from the second activation.
3. Click Website Risk, then Page Monitoring.
   - Expected: the active website-risk panel mounts when selected; unvisited website-risk endpoints remain absent.
4. Open `http://127.0.0.1:4000/#/asset-information/index?section=web-risk&tab=page-monitoring` directly in a fresh reload.
   - Expected visible panel: Page Monitoring.
   - Expected: Page Monitoring requests occur; Overview and other unvisited result endpoints do not occur.
5. Confirm filtering, exporting, detail opening, task-result navigation, and the existing query parameters remain functional in the panels visited during the regression.

Record the actual request counts in the implementation handoff. Treat any hidden-panel request as a failed Green check and trace the component mount before changing unrelated request code.

- [ ] **Step 8: Run production and repository-boundary verification**

Run from `frontend`:

```powershell
npx vite build --mode pro
```

Run from the worktree root:

```powershell
git diff --check
git diff --name-only HEAD -- internal pkg cmd main
git status --short
```

Expected:
- Vite production build exits 0.
- `git diff --check` exits 0 with no output.
- The backend/generated-directory diff command produces no output.
- `git status --short` lists only the two intended frontend files before the implementation commit.

- [ ] **Step 9: Commit the focused implementation**

Run from the worktree root:

```powershell
git add frontend/scripts/verify-external-asset-navigation.ts frontend/src/views/Asset/Asset.vue
git diff --cached --check
git diff --cached --name-only
git commit -m "perf: lazy load asset result panels"
git status --short
```

Expected:
- The staged-name output contains exactly the two named frontend files.
- The commit succeeds with subject `perf: lazy load asset result panels`.
- Final `git status --short` is empty.

## Completion Report

Report:

- the plan-document commit and implementation commit SHA;
- Red failure and Green pass for `npm run verify:asset-navigation`;
- `ts:check`, targeted ESLint/Prettier, all-SFC parse, production build, and `git diff --check` results;
- initial-page and first-click Network request counts, including evidence that unvisited result endpoints were absent;
- direct-query and return-to-visited-tab behavior;
- any manual flows that could not be verified;
- confirmation that no backend/generated files changed and that nothing was pushed or merged.
