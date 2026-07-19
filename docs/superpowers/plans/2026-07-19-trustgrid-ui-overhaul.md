# TrustGrid UI Visual Overhaul Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the generic admin-template visual language with TrustGrid UI and ScopeGlyph while preserving ScopeSentry business behavior, routes, permissions, APIs, fields, queries, localization keys, storage keys, and deep links.

**Architecture:** Keep Vue 3, TypeScript, Element Plus, UnoCSS, Less, ECharts, Vue Router, Pinia, and the existing component architecture. Introduce one token layer and one semantic icon registry, migrate the application shell and shared primitives first, then migrate page groups in reviewable waves. Each wave must pass compatibility checks and can be reverted independently without reverting unrelated worktree changes.

**Tech Stack:** Vue 3.3.10, TypeScript 5.3.3, Element Plus 2.4.3, UnoCSS 0.58, Less 4.2, ECharts 5.4.3, Iconify, Tabler Icons from the installed `@iconify/json`, Vitest, Vue Test Utils, Playwright, pnpm 9.

## Global Constraints

- Work only in `D:\CodeWork\ScopeSentry` on the approved redesign branch.
- Preserve the ScopeSentry logo and product name unchanged.
- Preserve every route path, route name, redirect, route meta contract, permission identifier, active-menu rule, keep-alive rule, no-cache rule, query parameter, deep link, form field, payload field, localization key, storage key, API request, API response, and keyboard contract unless separately approved.
- Preserve all unrelated dirty-worktree changes. Inspect `git status --short` before every task and stage only the task's explicit files.
- Do not migrate away from Vue 3, Element Plus, UnoCSS, Less, ECharts, Vue Router, Pinia, or the existing localization architecture.
- Do not install a new component library or icon dependency. ScopeGlyph uses Tabler Icons through the existing Iconify infrastructure.
- Do not create fake data, fake controls, fake telemetry, or navigation for unfinished capabilities.
- A scan node is not a host Agent. A vulnerability result status is not response orchestration.
- Use TrustGrid target dials `DESIGN_VARIANCE: 4`, `MOTION_INTENSITY: 2`, `VISUAL_DENSITY: 7`.
- Use the approved light-first palette, deep navy shell, `#246BCE` brand accent, 4px/6px/8px radius system, and Chinese-first local or system fonts.
- Red, orange, amber, and green are reserved for real semantic states. Color must never be the only state channel.
- New user-visible copy must be Chinese-first, use existing localization keys where available, and contain no em dash character.
- No external font CDN, Google Font, remote icon, or Internet-only asset.
- No decorative perpetual animation. Respect `prefers-reduced-motion`.
- Never use recursive or bulk deletion commands. Delete only one explicit file path when deletion is approved.

## Baseline Commit and Preservation Procedure

Command working-directory convention:

- Run `pnpm`, `vitest`, `vue-tsc`, ESLint, Stylelint, and Prettier commands from `D:\CodeWork\ScopeSentry\frontend`.
- Run `git add` blocks from `D:\CodeWork\ScopeSentry` because their path lists are repository-root relative.
- `git status`, `git diff`, and `git commit` may run from either directory only when their pathspecs match the current directory. Prefer the repository root for review and staging.

Before Wave 1, record the implementation base without changing the repository:

```powershell
$trustgridBase = git rev-parse HEAD
git status --short --branch
git diff --check
```

Expected result: the current branch is `codex/trustgrid-ui-audit`; any pre-existing dirty files are recorded as user-owned; `git diff --check` reports no new whitespace error.

For every task:

1. Record `git status --short` before editing.
2. Edit only files named by that task.
3. Run the task's focused checks.
4. Run `pnpm run ts:check` when TypeScript or Vue interfaces changed.
5. Run `git diff --check`.
6. Review `git diff -- <explicit file list>`.
7. Commit only the approved task files with the specified Conventional Commit subject.

## Compatibility Baseline

The implementation must retain the following characterized behavior:

- Hash-router entry paths and names from `frontend/src/router/index.ts`.
- Traffic permissions `traffic:read`, `traffic:manage`, `traffic:import`, and `traffic:respond`.
- Asset query keys `section`, `tab`, and `task`.
- Traffic query keys `beginTime`, `endTime`, `severity`, `sourceIp`, `destinationIp`, `sid`, `keyword`, `flowId`, `transportProtocol`, `applicationProtocol`, and `ip` where currently consumed.
- Login query key `redirect`.
- Storage keys `app`, `permission`, `user`, `lock`, `isDark`, `assetActiveSegment`, `columnConfig_${index}`, `plugin_key`, and session key `lang`.
- Existing form schema fields, table `field` keys, API request types, response types, and localization calls.
- Special component-key behavior in `frontend/src/layout/components/AppView.vue` for route name `Asset-Information`.
- Existing task, result detail, silent refresh, tags-view, breadcrumb, permission-denied, error, loading, empty, and disabled behavior.

---

# Wave 1: Tokens, Typography, ScopeGlyph, and Compatibility Guardrails

## Task 1: Add TrustGrid tokens and characterize the compatibility baseline

**Files:**

- Create: `frontend/src/styles/trustgrid.tokens.css`
- Create: `frontend/src/styles/trustgrid.tokens.spec.ts`
- Create: `frontend/src/router/trustgridCompatibility.spec.ts`
- Modify: `frontend/src/styles/index.less`
- Modify: `frontend/src/styles/var.css`
- Modify: `frontend/src/store/modules/app.ts`

**Interfaces:**

- Consumes: existing Element Plus CSS variables, `.dark` theme class, Pinia `ThemeTypes`, and `setCssVarTheme()`.
- Produces: stable `--tg-*` design tokens, Element Plus token aliases, and a route compatibility characterization test used by every later wave.

- [ ] **Step 1: Write the token contract test**

Create a Vitest test that reads `trustgrid.tokens.css` and asserts the approved values and both theme scopes:

```ts
import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { describe, expect, it } from "vitest";

const css = readFileSync(resolve(__dirname, "trustgrid.tokens.css"), "utf8");

describe("TrustGrid tokens", () => {
  it("defines the approved light and dark foundations", () => {
    expect(css).toContain("--tg-shell-bg: #132238");
    expect(css).toContain("--tg-canvas-bg: #f4f7fa");
    expect(css).toContain("--tg-brand-primary: #246bce");
    expect(css).toContain("--tg-radius-control: 6px");
    expect(css).toContain("--tg-density-table-row: 40px");
    expect(css).toContain(".dark {");
    expect(css).toContain("--tg-shell-bg: #0b1422");
    expect(css).toContain("--tg-surface-bg: #152232");
  });
});
```

- [ ] **Step 2: Run the token test and confirm it fails**

Run:

```powershell
pnpm exec vitest run src/styles/trustgrid.tokens.spec.ts
```

Expected: FAIL because `trustgrid.tokens.css` does not exist.

- [ ] **Step 3: Add the complete token file**

Define these groups in `:root` and override their dark values in `.dark`:

```css
:root {
  --tg-shell-bg: #132238;
  --tg-canvas-bg: #f4f7fa;
  --tg-surface-bg: #ffffff;
  --tg-surface-raised: #ffffff;
  --tg-surface-subtle: #f8fafc;
  --tg-border-default: #dce3ea;
  --tg-divider: #e8edf2;
  --tg-text-primary: #172033;
  --tg-text-secondary: #4d5b6a;
  --tg-text-tertiary: #5f6e7d;
  --tg-text-disabled: #8a96a3;
  --tg-brand-primary: #246bce;
  --tg-brand-hover: #1d5db5;
  --tg-brand-active: #184e99;
  --tg-brand-subtle: #eaf2fd;
  --tg-critical: #b4232a;
  --tg-critical-bg: #fdecee;
  --tg-high: #a9430d;
  --tg-high-bg: #fff0e7;
  --tg-medium: #805300;
  --tg-medium-bg: #fff6d8;
  --tg-success: #176b48;
  --tg-success-bg: #eaf7f0;
  --tg-info: #1d5db5;
  --tg-info-bg: #eaf2fd;
  --tg-neutral-state: #536273;
  --tg-neutral-state-bg: #eef1f4;
  --tg-space-1: 4px;
  --tg-space-2: 8px;
  --tg-space-3: 12px;
  --tg-space-4: 16px;
  --tg-space-6: 24px;
  --tg-space-8: 32px;
  --tg-radius-compact: 4px;
  --tg-radius-control: 6px;
  --tg-radius-panel: 8px;
  --tg-control-height: 32px;
  --tg-density-table-row: 40px;
  --tg-density-table-row-compact: 36px;
  --tg-font-sans: "Microsoft YaHei UI", "Microsoft YaHei", "PingFang SC",
    "Hiragino Sans GB", "Noto Sans CJK SC", -apple-system, BlinkMacSystemFont, "Segoe UI",
    Arial, sans-serif;
  --tg-font-mono: ui-monospace, SFMono-Regular, Consolas, "Liberation Mono",
    Menlo, Monaco, monospace;
  --tg-motion-instant: 80ms;
  --tg-motion-fast: 120ms;
  --tg-motion-normal: 160ms;
  --tg-motion-overlay: 200ms;
  --el-color-primary: var(--tg-brand-primary);
  color-scheme: light;
}

.dark {
  --tg-shell-bg: #0b1422;
  --tg-canvas-bg: #101a28;
  --tg-surface-bg: #152232;
  --tg-surface-raised: #1b2a3d;
  --tg-surface-subtle: #1a2839;
  --tg-border-default: #314156;
  --tg-divider: #27374a;
  --tg-text-primary: #e9eef5;
  --tg-text-secondary: #b7c1ce;
  --tg-text-tertiary: #8d9aaa;
  --tg-text-disabled: #637183;
  --tg-brand-primary: #70adff;
  --tg-brand-hover: #8bbcff;
  --tg-brand-active: #5598ed;
  --tg-brand-subtle: #1d3858;
  color-scheme: dark;
}

@media (prefers-reduced-motion: reduce) {
  :root {
    --tg-motion-instant: 1ms;
    --tg-motion-fast: 1ms;
    --tg-motion-normal: 1ms;
    --tg-motion-overlay: 1ms;
  }
}
```

Add all approved dark semantic foreground and background values from the Step 2 specification in the same file. Import this file before general overrides in `styles/index.less`.

- [ ] **Step 4: Rebind legacy layout variables without deleting them**

Update `var.css` so existing layout code still reads the same variable names while values come from TrustGrid:

```css
--left-menu-max-width: 208px;
--left-menu-min-width: 56px;
--left-menu-bg-color: var(--tg-shell-bg);
--logo-height: 52px;
--top-tool-height: 52px;
--tags-view-height: 32px;
--app-content-padding: 16px;
--app-content-bg-color: var(--tg-canvas-bg);
--transition-time-02: var(--tg-motion-overlay);
```

Remove the quote characters around existing `--top-header-bg-color` and `--top-header-text-color` values. Do not rename the legacy variables because layout components consume them.

- [ ] **Step 5: Align the Pinia theme defaults**

In `app.ts`, change only visual defaults:

```ts
elColorPrimary: '#246bce',
leftMenuBgColor: '#132238',
leftMenuBgLightColor: '#1b304b',
leftMenuBgActiveColor: 'rgba(112, 173, 255, 0.16)',
leftMenuCollapseBgActiveColor: 'rgba(112, 173, 255, 0.16)',
leftMenuTextColor: '#b7c1ce',
leftMenuTextActiveColor: '#ffffff',
topHeaderBgColor: '#ffffff',
topHeaderTextColor: '#172033',
topHeaderHoverColor: '#eef3f8',
topToolBorderColor: '#dce3ea'
```

Do not change Pinia field names, persistence, `isDark`, `layout`, `currentSize`, or setter behavior.

- [ ] **Step 6: Add a route characterization test before changing route icons**

Create `trustgridCompatibility.spec.ts` that imports the router, normalizes every route, excludes only the visual `meta.icon` and localized `meta.title`, sorts by path, and stores an inline snapshot containing:

```ts
type StableRouteContract = {
  path: string;
  name: string | null;
  redirect: string | null;
  hidden: boolean;
  noTagsView: boolean;
  noCache: boolean;
  activeMenu: string | null;
  canTo: boolean;
  requiredPermissions: string[];
};
```

Generate the initial inline snapshot from the unmodified route contracts:

```powershell
pnpm exec vitest run src/router/trustgridCompatibility.spec.ts -u
pnpm exec vitest run src/router/trustgridCompatibility.spec.ts
```

Expected: PASS. Review the generated snapshot and confirm it contains all existing constant routes and traffic permission metadata.

- [ ] **Step 7: Run focused and baseline checks**

```powershell
pnpm exec vitest run src/styles/trustgrid.tokens.spec.ts src/router/trustgridCompatibility.spec.ts
pnpm run ts:check
pnpm exec stylelint src/styles/trustgrid.tokens.css src/styles/var.css src/styles/index.less
git diff --check
```

Expected: all commands pass. Use the direct read-only Stylelint invocation shown above instead of the repository `lint:style` script because that script enables automatic fixes across a broad glob.

- [ ] **Step 8: Commit Wave 1 token foundation**

```powershell
git add frontend/src/styles/trustgrid.tokens.css frontend/src/styles/trustgrid.tokens.spec.ts frontend/src/styles/index.less frontend/src/styles/var.css frontend/src/store/modules/app.ts frontend/src/router/trustgridCompatibility.spec.ts
git commit -m "feat: add TrustGrid visual tokens"
```

## Task 2: Implement the ScopeGlyph semantic registry and accessible Icon wrapper

**Files:**

- Create: `frontend/src/components/Icon/src/scopeGlyph.ts`
- Create: `frontend/src/components/Icon/src/scopeGlyph.spec.ts`
- Create: `frontend/src/components/Icon/src/Icon.spec.ts`
- Modify: `frontend/src/components/Icon/src/Icon.vue`
- Modify: `frontend/src/components/Icon/src/types/index.ts`
- Modify: `frontend/src/components/Icon/index.ts`

**Interfaces:**

- Consumes: installed `@iconify/vue`, installed Tabler data in `@iconify/json`, existing `svg-icon:*` compatibility.
- Produces: `ScopeGlyphName`, `scopeGlyphMap`, `resolveScopeGlyph()`, `isScopeGlyph()`, and accessible `label`/`decorative` Icon props.

- [ ] **Step 1: Write registry tests**

Test exact semantic separation:

```ts
expect(resolveScopeGlyph("scope.object.scan-node")).toBe(
  "tabler:topology-star-3",
);
expect(resolveScopeGlyph("scope.object.host-agent")).toBe(
  "tabler:device-desktop",
);
expect(resolveScopeGlyph("scope.object.finding")).toBe("tabler:alert-hexagon");
expect(resolveScopeGlyph("scope.module.response")).toBe("tabler:first-aid-kit");
expect(resolveScopeGlyph("tabler:search")).toBe("tabler:search");
```

Run the test and confirm failure because the registry does not exist.

- [ ] **Step 2: Add the typed registry**

Implement a readonly object with all approved Step 2 keys. The minimum required groups are:

```ts
export const scopeGlyphMap = {
  "scope.module.overview": "tabler:layout-dashboard",
  "scope.module.asset": "tabler:database-search",
  "scope.module.scan": "tabler:route-scan",
  "scope.module.web-risk": "tabler:shield-search",
  "scope.module.traffic": "tabler:network",
  "scope.module.response": "tabler:first-aid-kit",
  "scope.module.configuration": "tabler:settings",
  "scope.object.scan-node": "tabler:topology-star-3",
  "scope.object.host-agent": "tabler:device-desktop",
  "scope.object.finding": "tabler:alert-hexagon",
  "scope.action.search": "tabler:search",
  "scope.action.refresh": "tabler:refresh",
  "scope.action.edit": "tabler:edit",
  "scope.action.delete": "tabler:trash",
  "scope.action.upload": "tabler:upload",
  "scope.action.export": "tabler:download",
  "scope.status.success": "tabler:circle-check",
  "scope.status.failure": "tabler:circle-x",
  "scope.status.warning": "tabler:alert-triangle",
  "scope.status.unknown": "tabler:help-circle",
  "scope.utility.theme-light": "tabler:sun",
  "scope.utility.theme-dark": "tabler:moon",
  "scope.utility.language": "tabler:language",
  "scope.utility.fullscreen-enter": "tabler:maximize",
  "scope.utility.fullscreen-exit": "tabler:minimize",
} as const;

export type ScopeGlyphName = keyof typeof scopeGlyphMap;

export const isScopeGlyph = (icon: string): icon is ScopeGlyphName =>
  icon in scopeGlyphMap;

export const resolveScopeGlyph = (icon: string): string =>
  isScopeGlyph(icon) ? scopeGlyphMap[icon] : icon;
```

Include every module, object, action, navigation, status, and utility mapping approved in Step 2, not just the minimum shown above.

- [ ] **Step 3: Write Icon accessibility tests**

Using Vue Test Utils, verify:

```ts
const labelled = mount(Icon, {
  props: { icon: "scope.action.refresh", label: "刷新数据", decorative: false },
});
expect(labelled.get('[role="img"]').attributes("aria-label")).toBe("刷新数据");

const decorative = mount(Icon, {
  props: { icon: "scope.module.overview", decorative: true },
});
expect(decorative.get(".iconify").attributes("aria-hidden")).toBe("true");
```

- [ ] **Step 4: Update the wrapper without breaking legacy rendering**

Add props and computed values:

```ts
label: propTypes.string.def(''),
decorative: propTypes.bool.def(true)
```

Resolve semantic keys before passing the ID to Iconify. Render `aria-hidden="true"` for decorative icons and `role="img"` plus `aria-label` for non-decorative icons. Keep `svg-icon:*` rendering intact for the ScopeSentry logo and approved local assets.

- [ ] **Step 5: Export the registry and types**

Export `scopeGlyphMap`, `resolveScopeGlyph`, `isScopeGlyph`, and `ScopeGlyphName` from the Icon barrel. Extend `IconTypes` with:

```ts
label?: string
decorative?: boolean
```

- [ ] **Step 6: Verify and commit**

```powershell
pnpm exec vitest run src/components/Icon/src/scopeGlyph.spec.ts src/components/Icon/src/Icon.spec.ts
pnpm run ts:check
git diff --check
git add frontend/src/components/Icon
git commit -m "feat: add ScopeGlyph icon registry"
```

## Task 3: Migrate route and shared utility icons to ScopeGlyph

**Files:**

- Create: `frontend/scripts/verify-scopeglyph.ts`
- Modify: `frontend/package.json`
- Modify: `frontend/src/router/index.ts`
- Modify: `frontend/src/components/Collapse/src/Collapse.vue`
- Modify: `frontend/src/components/ThemeSwitch/src/ThemeSwitch.vue`
- Modify: `frontend/src/components/LocaleDropdown/src/LocaleDropdown.vue`
- Modify: `frontend/src/components/Screenfull/src/Screenfull.vue`
- Modify: `frontend/src/components/SizeDropdown/src/SizeDropdown.vue`
- Modify: `frontend/src/components/Infotip/src/Infotip.vue`
- Modify: `frontend/src/components/ContentWrap/src/ContentWrap.vue`
- Modify: `frontend/src/components/Descriptions/src/Descriptions.vue`

**Interfaces:**

- Consumes: Task 2 semantic registry.
- Produces: ScopeGlyph-only route metadata and a repeatable icon audit command.

- [ ] **Step 1: Add an icon audit script**

The script must scan `frontend/src` Vue/TS/TSX files, list all explicit `namespace:glyph` values, classify `tabler:*`, `scope.*`, `svg-icon:*`, Element Plus internal rendering, and legacy namespaces, then fail when legacy icons remain outside these explicit temporary migration areas:

```ts
const temporaryWaveAllowlist = [
  "src/views/Asset/",
  "src/views/Dashboard/",
  "src/views/Task/",
  "src/views/Traffic/",
  "src/views/Node/",
  "src/views/Project/",
  "src/views/Plugins/",
  "src/views/Configuration/",
  "src/views/Poc/",
  "src/views/Fingerprint/",
  "src/views/Sensitive/",
  "src/views/DictionaryManagement/",
  "src/views/Components/",
];
```

The script output must include `file`, `line`, `legacyIcon`, and migration status. The allowlist shrinks after each wave and contains only unreachable demo components at final completion.

Add package script:

```json
"verify:scopeglyph": "esno ./scripts/verify-scopeglyph.ts"
```

- [ ] **Step 2: Replace route icon metadata semantically**

Replace only `meta.icon` values. Do not modify route paths, names, redirects, titles, permissions, caching flags, active menu, or component imports. Required distinctions include:

```ts
icon: "scope.module.overview";
icon: "scope.module.asset";
icon: "scope.module.scan";
icon: "scope.object.scan-node";
icon: "scope.object.project";
icon: "scope.module.configuration";
```

Traffic children must use their specific semantics for overview, source profiles, statistics, engine rules, knowledge base, whitelist, blocks, alerts, and flows.

- [ ] **Step 3: Replace shared utility icons and add names**

Use ScopeGlyph keys for sidebar collapse, theme, language, full screen, density, help, info, close, and description expansion. Icon-only interactive wrappers receive a visible Tooltip and an accessible Chinese name from existing localization keys where available.

- [ ] **Step 4: Prove route contracts did not change**

```powershell
pnpm exec vitest run src/router/trustgridCompatibility.spec.ts
pnpm run verify:scopeglyph
pnpm run ts:check
git diff --check
```

Expected: route snapshot unchanged; the icon script reports only paths still listed for later waves.

- [ ] **Step 5: Commit**

```powershell
git add frontend/package.json frontend/scripts/verify-scopeglyph.ts frontend/src/router/index.ts frontend/src/components/Collapse frontend/src/components/ThemeSwitch frontend/src/components/LocaleDropdown frontend/src/components/Screenfull frontend/src/components/SizeDropdown frontend/src/components/Infotip frontend/src/components/ContentWrap frontend/src/components/Descriptions
git commit -m "refactor: migrate shell icons to ScopeGlyph"
```

### Wave 1 verification and rollback boundary

Run:

```powershell
pnpm exec vitest run src/styles/trustgrid.tokens.spec.ts src/components/Icon/src src/router/trustgridCompatibility.spec.ts
pnpm run verify:scopeglyph
pnpm run ts:check
git diff --check
```

Visual check: load login, dashboard, assets, and traffic in light and dark themes. At this boundary, page layouts may still look legacy, but tokens must not break content or interaction.

Rollback boundary: the three Wave 1 commits. Revert them newest first with `git revert <commit>` if the token or icon foundation is rejected. Do not reset or discard unrelated files.

---

# Wave 2: Application Shell, Menu, Header, Breadcrumb, and Tags View

## Task 4: Apply the TrustGrid shell geometry and responsive structure

**Files:**

- Create: `frontend/src/layout/components/AppView.spec.ts`
- Modify: `frontend/src/layout/Layout.vue`
- Modify: `frontend/src/layout/components/useRenderLayout.tsx`
- Modify: `frontend/src/layout/components/ToolHeader.vue`
- Modify: `frontend/src/layout/components/AppView.vue`
- Modify: `frontend/src/components/ConfigGlobal/src/ConfigGlobal.vue`
- Modify: `frontend/src/components/Logo/src/Logo.vue`

**Interfaces:**

- Consumes: legacy layout CSS variables rebound in Task 1 and existing four `LayoutType` values.
- Produces: one visual shell shared by classic, topLeft, top, and cutMenu without deleting layout selection behavior.

- [ ] Add tests that assert `Asset-Information` still keys AppView by `route.path`, other routes still key by `route.fullPath`, and mobile mode still forces classic layout below 768px.
- [ ] Replace broad `transition: all` declarations with width, transform, background-color, or opacity transitions using TrustGrid durations.
- [ ] Set shell surfaces, 208px/56px navigation widths, 52px header, 32px Tags View, and 16px/20px content gutters.
- [ ] Keep the existing mobile breakpoint contract. Add CSS breakpoints for `768px`, `1024px`, and `1440px` without changing route or store behavior.
- [ ] Give the unchanged Logo asset a stable navy backing and visible product-name typography in both themes. Do not edit the logo image or product string.
- [ ] Run AppView tests, `ts:check`, read-only Stylelint on the changed style files, and `git diff --check`.
- [ ] Commit with `feat: apply TrustGrid application shell`.

## Task 5: Standardize menu, breadcrumb, and navigation affordances

**Files:**

- Create: `frontend/src/components/Menu/src/Menu.spec.ts`
- Create: `frontend/src/components/Breadcrumb/src/Breadcrumb.spec.ts`
- Modify: `frontend/src/components/Menu/src/Menu.vue`
- Modify: `frontend/src/components/Menu/src/helper.ts`
- Modify: `frontend/src/components/Menu/src/components/useRenderMenuItem.tsx`
- Modify: `frontend/src/components/Menu/src/components/useRenderMenuTitle.tsx`
- Modify: `frontend/src/components/TabMenu/src/TabMenu.vue`
- Modify: `frontend/src/components/TabMenu/src/helper.ts`
- Modify: `frontend/src/components/Breadcrumb/src/Breadcrumb.vue`
- Modify: `frontend/src/components/Breadcrumb/src/helper.ts`

**Interfaces:**

- Consumes: route `meta.title`, `meta.icon`, `meta.hidden`, and `meta.activeMenu` without changing them.
- Produces: consistent selected, collapsed, nested, focus, and tooltip behavior.

- [ ] Characterize active-menu resolution and nested menu labels in tests before style changes.
- [ ] Use ScopeGlyph at 20px for standard navigation and 24px only for primary module entries.
- [ ] Render selected state with background, text, icon, and structural indicator, not color alone.
- [ ] Ensure collapsed menu items expose both Tooltip text and an accessible name.
- [ ] Preserve `uniqueOpened`, route navigation, external-link handling, and active-menu behavior.
- [ ] Keep breadcrumb route generation unchanged; update only spacing, separators, focus, truncation, and icon sizing.
- [ ] Run focused tests, route compatibility test, `ts:check`, and `git diff --check`.
- [ ] Commit with `feat: unify TrustGrid navigation`.

## Task 6: Redesign Tags View and header utilities without changing commands

**Files:**

- Create: `frontend/src/components/TagsView/src/TagsView.spec.ts`
- Modify: `frontend/src/components/TagsView/src/TagsView.vue`
- Modify: `frontend/src/components/TagsView/src/helper.ts`
- Modify: `frontend/src/layout/components/ToolHeader.vue`
- Modify: `frontend/src/components/UserInfo/src/UserInfo.vue`
- Modify: `frontend/src/components/Setting/src/Setting.vue`
- Modify: `frontend/src/components/Setting/src/components/InterfaceDisplay.vue`
- Modify: `frontend/src/components/Setting/src/components/ColorRadioPicker.vue`
- Modify: `frontend/src/components/Setting/src/components/LayoutRadioPicker.vue`

**Interfaces:**

- Consumes: existing tags store actions for refresh, close current, close left, close right, close others, and close all.
- Produces: compact 32px tags bar, named utility buttons, consistent context menus, and tokenized settings surfaces.

- [ ] Test every existing Tags View command and confirm route names and navigation destinations are unchanged.
- [ ] Replace Ant icons with ScopeGlyph semantic keys.
- [ ] Remove icon-only ambiguity by adding Tooltip and accessible labels.
- [ ] Reduce 500ms tag scrolling to the approved motion range while preserving scroll destinations.
- [ ] Restyle the user menu and settings drawer with 4px/6px/8px radii and token colors.
- [ ] Retain layout, theme, locale, size, breadcrumb, Tags View, and footer toggles.
- [ ] Run Tags View tests, route characterization, `ts:check`, read-only Stylelint on the changed files, and `git diff --check`.
- [ ] Commit with `feat: redesign header and tags view`.

### Wave 2 verification and rollback boundary

- Verify all four layout modes at 1440px and 1024px.
- Verify classic mobile layout at 767px.
- Navigate every top-level route from the menu.
- Verify direct Hash URLs still select the correct menu and tag.
- Verify refresh and all close commands in Tags View.
- Verify keyboard focus for collapse, language, theme, full screen, user, and settings controls.
- Run route compatibility, unit tests, `ts:check`, ScopeGlyph audit, and `git diff --check`.

Rollback boundary: the three Wave 2 commits. Wave 1 remains usable independently.

---

# Wave 3: Shared Page, Filter, Table, Form, Dialog, Chart, and State Primitives

## Task 7: Add a shared page header and make ContentWrap transitional

**Files:**

- Create: `frontend/src/components/PageHeader/index.ts`
- Create: `frontend/src/components/PageHeader/src/PageHeader.vue`
- Create: `frontend/src/components/PageHeader/src/PageHeader.spec.ts`
- Modify: `frontend/src/components/ContentWrap/src/ContentWrap.vue`

**Interfaces:**

- Produces props `title`, `description`, `meta`, `bordered`, and slots `breadcrumb`, `actions`, and `default`.
- ContentWrap retains its existing props and slots so pages can migrate incrementally.

- [ ] Test semantic heading output, optional metadata, action slot order, and absence of a card wrapper by default.
- [ ] Implement the header with a 20px heading, optional description, right-aligned action zone, responsive wrapping, and no elevation.
- [ ] Add a visual compatibility mode to ContentWrap using its existing API; do not rename or remove current props.
- [ ] Export PageHeader from its local barrel. Do not globally register it until usage justifies that change.
- [ ] Run tests, `ts:check`, read-only Stylelint on the changed files, and `git diff --check`.
- [ ] Commit with `feat: add TrustGrid page header`.

## Task 8: Unify search, filter, and form presentation

**Files:**

- Create: `frontend/src/components/Search/src/Search.spec.ts`
- Modify: `frontend/src/components/Search/src/Search.vue`
- Modify: `frontend/src/components/Search/src/components/ActionButton.vue`
- Modify: `frontend/src/components/Search/src/types/index.ts`
- Modify: `frontend/src/components/Form/src/Form.vue`
- Modify: `frontend/src/components/Form/src/types/index.ts`
- Modify: `frontend/src/components/Form/src/components/useRenderSelect.tsx`
- Modify: `frontend/src/components/Form/src/components/useRenderRadio.tsx`
- Modify: `frontend/src/components/Form/src/components/useRenderCheckbox.tsx`
- Modify: `frontend/src/views/Traffic/components/TrafficQueryBar.vue`
- Modify: `frontend/src/views/Traffic/components/TrafficTimeRangePicker.vue`

**Interfaces:**

- Preserves all schema `field` names, model values, validation events, `search` and `reset` emissions, and Traffic query props/emits.
- Produces a 32px Query Bar visual contract with expandable advanced filters and visible applied-condition count.

- [ ] Characterize emitted model values and search/reset behavior before editing.
- [ ] Replace local sizes, radii, colors, and ad hoc gaps with TrustGrid tokens.
- [ ] Keep labels visible and maintain existing Enter behavior.
- [ ] Add visible focus states and disabled-reason hooks without changing field names.
- [ ] Verify Traffic query tests and asset navigation tests remain unchanged.
- [ ] Commit with `feat: unify TrustGrid filters and forms`.

## Task 9: Standardize table, pagination, descriptions, and long content

**Files:**

- Create: `frontend/src/components/Table/src/Table.spec.ts`
- Modify: `frontend/src/components/Table/src/Table.vue`
- Modify: `frontend/src/components/Table/src/components/TableActions.vue`
- Modify: `frontend/src/components/Table/src/types/index.ts`
- Modify: `frontend/src/components/Table/src/helper/index.ts`
- Modify: `frontend/src/components/Descriptions/src/Descriptions.vue`
- Modify: `frontend/src/components/Descriptions/src/types/index.ts`
- Modify: `frontend/src/components/ContentDetailWrap/src/ContentDetailWrap.vue`

**Interfaces:**

- Preserves `columns`, `data`, pagination shape, selection, action slots, sort, filter, and table field keys.
- Produces `density: 'default' | 'compact'`, tokenized pagination, predictable empty state slot, and technical-content classes.

- [ ] Test existing pagination emissions, selection preservation, action rendering, and loading/empty states.
- [ ] Add density as an optional visual prop defaulting to `default`; do not change current page size or data behavior.
- [ ] Use 40px and 36px rows, 38px headers, horizontal dividers, distinct hover and selection states, and a 48px pagination region.
- [ ] Keep `border` prop behavior for pages that explicitly need a full grid, but change the visual default only after all shared tests pass.
- [ ] Ensure long URL/IP/hash/timestamp cells can opt into mono, ellipsis, Tooltip, and copy without altering their underlying values.
- [ ] Commit with `feat: standardize TrustGrid data tables`.

## Task 10: Standardize dialogs, drawers, and destructive actions

**Files:**

- Create: `frontend/src/components/Dialog/src/Dialog.spec.ts`
- Modify: `frontend/src/components/Dialog/src/Dialog.vue`
- Modify: `frontend/src/components/ContextMenu/src/ContextMenu.vue`
- Modify: `frontend/src/components/UserInfo/src/components/ChangePassword.vue`
- Modify: `frontend/src/components/UserInfo/src/components/LockDialog.vue`
- Modify: `frontend/src/views/Traffic/components/TrafficAlertDetailDrawer.vue`
- Modify: `frontend/src/views/Traffic/components/TrafficFlowDetailDrawer.vue`

**Interfaces:**

- Preserves existing Dialog props, draggable/fullscreen behavior, close emissions, drawer models, and detail data contracts.
- Produces focus restoration, named icon controls, 8px overlay radius, fixed header/footer behavior, and responsive max size.

- [ ] Test close, fullscreen, cancel, confirm, and slot behavior before styling.
- [ ] Tokenize overlay dimensions, border, shadow, padding, and motion.
- [ ] Add accessible names to full-screen and close controls.
- [ ] Keep Escape behavior consistent with current Element Plus configuration.
- [ ] Ensure destructive confirmations include visible action text at page usage sites; do not change payloads.
- [ ] Commit with `feat: standardize TrustGrid overlays`.

## Task 11: Add shared status semantics and an ECharts theme adapter

**Files:**

- Create: `frontend/src/components/StatusIndicator/index.ts`
- Create: `frontend/src/components/StatusIndicator/src/StatusIndicator.vue`
- Create: `frontend/src/components/StatusIndicator/src/StatusIndicator.spec.ts`
- Create: `frontend/src/components/Echart/src/trustgridTheme.ts`
- Create: `frontend/src/components/Echart/src/trustgridTheme.spec.ts`
- Modify: `frontend/src/components/Echart/src/Echart.vue`

**Interfaces:**

- StatusIndicator consumes `kind`, `label`, optional `detail`, and optional source enum value without rewriting the enum.
- EChart adapter consumes `isDark` and returns tokenized text, axis, divider, tooltip, legend, animation, and aria defaults.

- [ ] Define visual kinds `critical`, `high`, `medium`, `low`, `success`, `info`, `pending`, `disabled`, and `unknown`.
- [ ] Require visible label text for all status kinds. Render icon, text, and tokenized shape together.
- [ ] Keep domain enum mapping at each page boundary so risk, execution, health, and connectivity remain separate.
- [ ] Disable chart animation under reduced motion and silent refresh.
- [ ] Use semantic colors only for semantic series; use cool categorical colors otherwise.
- [ ] Run StatusIndicator and EChart tests, traffic chart option tests, `ts:check`, and `git diff --check`.
- [ ] Commit with `feat: add TrustGrid status and chart primitives`.

### Wave 3 verification and rollback boundary

- Mount shared primitives in both themes.
- Test loading, silent refresh, empty, error, disabled, and permission states.
- Verify all existing shared component props compile unchanged.
- Run unit tests for Search, Table, Dialog, StatusIndicator, EChart, TrafficQueryBar, and traffic chart options.
- Run `ts:check`, ScopeGlyph audit, read-only Stylelint on the changed files, and `git diff --check`.

Rollback boundary: five Wave 3 commits. Shell and tokens remain independently usable.

---

# Wave 4: Login and Dashboard Pilot Pages

## Task 12: Redesign the login page without changing authentication

**Files:**

- Create: `frontend/src/views/Login/Login.spec.ts`
- Modify: `frontend/src/views/Login/Login.vue`
- Modify: `frontend/src/views/Login/components/LoginForm.vue`

**Interfaces:**

- Preserves username/password field names, validation, submit action, redirect query handling, theme switch, locale switch, loading, and error behavior.

- [ ] Characterize login submission and `redirect` query behavior in tests.
- [ ] Replace the consumer-style large-radius narrow layout with the approved TrustGrid split shell and 40px login controls.
- [ ] Keep the ScopeSentry logo and product name unchanged.
- [ ] Ensure 1024px, 767px, light, and dark layouts have no horizontal or vertical overflow caused by the page shell.
- [ ] Verify the logo remains visible in dark mode without modifying its asset.
- [ ] Run login test, route compatibility, `ts:check`, read-only Stylelint on the changed files, and `git diff --check`.
- [ ] Commit with `feat: redesign ScopeSentry login`.

## Task 13: Redesign Dashboard as the first data hierarchy pilot

**Files:**

- Create: `frontend/src/views/Dashboard/components/PanelGroup.spec.ts`
- Modify: `frontend/src/views/Dashboard/Analysis.vue`
- Modify: `frontend/src/views/Dashboard/components/PanelGroup.vue`

**Interfaces:**

- Preserves dashboard API calls, metric values, navigation targets, task tables, version data, loading, and error behavior.
- Produces a non-card metric strip, ScopeGlyph dashboard icons, contextual metric labels, and TrustGrid table/chart composition.

- [ ] Test that each metric preserves its value and existing click destination.
- [ ] Replace five equal elevated cards with one grouped metric region using dividers and token surfaces.
- [ ] Map root domain, subdomain, URL, sensitive information, and vulnerability metrics to distinct ScopeGlyph semantics without decorative colors.
- [ ] Remove the 380ms broad transition and use approved 120ms or 160ms feedback only.
- [ ] Keep current dashboard API data and do not add attack maps, fake trends, or invented telemetry.
- [ ] Run dashboard tests, `ts:check`, ScopeGlyph audit, and visual checks at 1440px, 1024px, and 767px in both themes.
- [ ] Commit with `feat: redesign ScopeSentry dashboard`.

### Wave 4 verification and rollback boundary

Pilot acceptance requires screenshots for login and dashboard at:

- 1440 × 900 light
- 1440 × 900 dark
- 1024 × 768 light
- 767 × 900 light

Verify no external assets are requested, no interaction contract changed, no unlabeled toolbar button remains, and no decorative perpetual animation exists.

Rollback boundary: login and dashboard are separate commits.

---

# Wave 5: Dense Business Page Migration

## Task 14: Migrate unified assets and website-risk pages

**Files:**

- Modify: `frontend/src/views/Asset/Asset.vue`
- Modify: `frontend/src/views/Asset/search/Csearch.vue`
- Modify: `frontend/src/views/Asset/export/exportData.vue`
- Modify: `frontend/src/views/Asset/detail/AssetDetail2.vue`
- Modify: `frontend/src/views/Asset/components/AssetInfo2.vue`
- Modify: `frontend/src/views/Asset/components/IP.vue`
- Modify: `frontend/src/views/Asset/components/RootDomain.vue`
- Modify: `frontend/src/views/Asset/components/Subdomain.vue`
- Modify: `frontend/src/views/Asset/components/URL.vue`
- Modify: `frontend/src/views/Asset/components/APP.vue`
- Modify: `frontend/src/views/Asset/components/MP.vue`
- Modify: `frontend/src/views/Asset/components/vul.vue`
- Modify: `frontend/src/views/Asset/components/SensitiveInformation.vue`
- Modify: `frontend/src/views/Asset/components/DirScan.vue`
- Modify: `frontend/src/views/Asset/components/SubdomainTakeover.vue`
- Modify: `frontend/src/views/Asset/components/PageMonitoring.vue`
- Modify: `frontend/src/views/Asset/components/Crawler.vue`

**Interfaces:**

- Preserves `assetNavigation.ts`, `section`, `tab`, `task`, existing panel lazy loading, API calls, columns, export payload, result-detail routing, and deep links.

- [ ] Run existing asset navigation verification before editing and record its passing output.
- [ ] Add tests for current query preservation when switching first-level and second-level tabs.
- [ ] Apply PageHeader, Query Bar, shared Table, StatusIndicator, and ScopeGlyph without renaming fields or routes.
- [ ] Remove nested visual card shells while retaining component boundaries and lazy-loading behavior.
- [ ] Present task context as labeled metadata while preserving the raw query value.
- [ ] Add horizontal table overflow, fixed key columns where already supported, mono technical identifiers, and visible long-content access.
- [ ] Verify every existing asset and web-risk tab can load directly from its Hash URL.
- [ ] Run `pnpm run verify:asset-navigation`, relevant unit tests, `ts:check`, ScopeGlyph audit, and `git diff --check`.
- [ ] Commit with `feat: migrate asset workspace to TrustGrid`.

## Task 15: Migrate scan task, schedule, template, and node pages

**Files:**

- Modify: `frontend/src/views/Task/Task.vue`
- Modify: `frontend/src/views/Task/ScheduledTask.vue`
- Modify: `frontend/src/views/Task/ScanTemplate.vue`
- Modify: `frontend/src/views/Task/components/AddTask.vue`
- Modify: `frontend/src/views/Task/components/DetailTemplate.vue`
- Modify: `frontend/src/views/Task/components/ProgressInfo.vue`
- Modify: `frontend/src/views/Task/components/PageMonit.vue`
- Modify: `frontend/src/views/Node/Node.vue`
- Modify: `frontend/src/views/Node/components/plugin.vue`
- Modify: `frontend/src/views/Node/components/Configuration.vue`

**Interfaces:**

- Preserves task creation fields and payloads, scheduling rules, templates, progress, result links, stop operations, node registration, node configuration, plugin behavior, and node dispatch contracts.

- [ ] Characterize task form and result-link payloads before visual edits.
- [ ] Use separate ScopeGlyph semantics for scan task, schedule, template, progress, and scan node.
- [ ] Never label or depict scan nodes as host Agents.
- [ ] Apply StatusIndicator separately to execution and connectivity states.
- [ ] Preserve running-task progress and stop behavior without decorative animation.
- [ ] Run focused tests or add characterization tests for submit/stop/navigation paths, then run `ts:check`, ScopeGlyph audit, and `git diff --check`.
- [ ] Commit with `feat: migrate scan operations to TrustGrid`.

## Task 16: Migrate traffic detection pages and retain all query contracts

**Files:**

- Modify: `frontend/src/views/Traffic/styles/traffic.less`
- Modify: `frontend/src/views/Traffic/Dashboard.vue`
- Modify: `frontend/src/views/Traffic/SourceProfiles.vue`
- Modify: `frontend/src/views/Traffic/Statistics.vue`
- Modify: `frontend/src/views/Traffic/EngineRules.vue`
- Modify: `frontend/src/views/Traffic/KnowledgeBase.vue`
- Modify: `frontend/src/views/Traffic/Whitelists.vue`
- Modify: `frontend/src/views/Traffic/Blocks.vue`
- Modify: `frontend/src/views/Traffic/Alerts.vue`
- Modify: `frontend/src/views/Traffic/Flows.vue`
- Modify: `frontend/src/views/Traffic/components/TrafficKpiCards.vue`
- Modify: `frontend/src/views/Traffic/components/TrafficSourceProfileCards.vue`
- Modify: `frontend/src/views/Traffic/components/TrafficAnalyticsMeta.vue`
- Modify: `frontend/src/views/Traffic/components/TrafficApplyStatus.vue`
- Modify: `frontend/src/views/Traffic/components/TrafficEvidencePanel.vue`
- Modify: `frontend/src/views/Traffic/components/TrafficAlertDetailDrawer.vue`
- Modify: `frontend/src/views/Traffic/components/TrafficFlowDetailDrawer.vue`
- Modify: `frontend/src/views/Traffic/analytics/charts/options.ts`

**Interfaces:**

- Preserves all existing Traffic API types, `traffic:read/manage/import/respond` checks, time windows, source/destination filters, `sid`, `flowId`, `ip`, alert-to-flow navigation, block workflows, whitelist mappings, silent refresh, and tests.

- [ ] Run the complete existing Traffic test set before editing.
- [ ] Replace generic cards and raw local tables with shared TrustGrid composition without rewriting API or state logic.
- [ ] Use distinct alert, flow, block, whitelist, engine-rule, knowledge, source-profile, and statistics icons.
- [ ] Keep vulnerability/alert disposition presentation separate from response orchestration.
- [ ] Preserve `useSilentRefresh.ts` behavior and suppress refresh flicker.
- [ ] Apply ECharts theme defaults without changing metric definitions or query windows.
- [ ] Run all `src/views/Traffic/**/*.spec.ts`, `ts:check`, ScopeGlyph audit, read-only Stylelint on the changed files, and `git diff --check`.
- [ ] Commit with `feat: migrate traffic detection to TrustGrid`.

## Task 17: Migrate projects, plugins, scan capability, and platform configuration

**Files:**

- Modify: `frontend/src/views/Project/Project.vue`
- Modify: `frontend/src/views/Project/components/ProjectList.vue`
- Modify: `frontend/src/views/Project/components/AddProject.vue`
- Modify: `frontend/src/views/Project/detail/ProjectDetail.vue`
- Modify: `frontend/src/views/Project/detail/components/Dashboard.vue`
- Modify: `frontend/src/views/Project/detail/components/Subdomain.vue`
- Modify: `frontend/src/views/Project/detail/components/Service.vue`
- Modify: `frontend/src/views/Project/detail/components/Port.vue`
- Modify: `frontend/src/views/Plugins/plugin.vue`
- Modify: `frontend/src/views/Plugins/components/ServerPlugin.vue`
- Modify: `frontend/src/views/Plugins/components/ClientPlugin.vue`
- Modify: `frontend/src/views/Plugins/components/PluginMarket.vue`
- Modify: `frontend/src/views/Plugins/components/detail.vue`
- Modify: `frontend/src/views/Poc/Poc.vue`
- Modify: `frontend/src/views/Poc/components/Detail.vue`
- Modify: `frontend/src/views/Fingerprint/Fingerprint.vue`
- Modify: `frontend/src/views/Fingerprint/components/Detail.vue`
- Modify: `frontend/src/views/Sensitive/Sensitive.vue`
- Modify: `frontend/src/views/Sensitive/components/Detail.vue`
- Modify: `frontend/src/views/DictionaryManagement/manage.vue`
- Modify: `frontend/src/views/DictionaryManagement/PortDictionary.vue`
- Modify: `frontend/src/views/DictionaryManagement/components/PortDetail.vue`
- Modify: `frontend/src/views/Configuration/system.vue`
- Modify: `frontend/src/views/Configuration/ApiKey.vue`
- Modify: `frontend/src/views/Configuration/Subfinder.vue`
- Modify: `frontend/src/views/Configuration/rad.vue`
- Modify: `frontend/src/views/Configuration/components/notification.vue`
- Modify: `frontend/src/views/Configuration/components/Deduplication.vue`
- Modify: `frontend/src/views/about.vue`

**Interfaces:**

- Preserves project deep links, plugin upload headers and fields, POC/fingerprint/sensitive/dictionary schemas, configuration values, API Key behavior, notification settings, About version information, and all existing API contracts.

- [ ] Split implementation into four focused commits: project, plugins, scan capability, platform configuration.
- [ ] Replace local hard-coded colors, gradients, radii, and legacy icons with tokens and ScopeGlyph.
- [ ] Remove cartoon and emoji icons from product-visible areas.
- [ ] Do not change upload endpoints, Authorization headers, field names, plugin keys, or configuration payloads.
- [ ] Keep About product name and logo unchanged.
- [ ] Run focused tests where present, add characterization tests around critical submissions, then run `ts:check`, ScopeGlyph audit, and `git diff --check` after each commit.

### Wave 5 verification and rollback boundary

Wave 5A through 5D are separate rollback boundaries:

- 5A: assets and website risk
- 5B: task and scan nodes
- 5C: traffic detection
- 5D1: projects
- 5D2: plugins
- 5D3: scan capabilities
- 5D4: platform configuration

For each boundary, verify direct Hash entry, query restoration, form submit, table actions, dialogs/drawers, loading, empty, error, disabled, permission, light theme, dark theme, 1440px, 1024px, and 767px behavior before moving to the next group.

---

# Wave 6: Dark Theme, Responsive Behavior, Accessibility, and Final Consistency

## Task 18: Perform cross-page dark, responsive, keyboard, contrast, and motion cleanup

**Files:**

- Modify only files already changed in Waves 1 through 5 and identified by a failed audit.
- Modify: `frontend/src/styles/trustgrid.tokens.css`
- Modify: `frontend/src/styles/index.less`
- Modify: `frontend/src/components/ConfigGlobal/src/ConfigGlobal.vue`
- Modify: `frontend/src/components/Icon/src/Icon.vue`

**Interfaces:**

- Preserves all established Wave interfaces and changes only styling, accessibility attributes, responsive layout, or reduced-motion behavior.

- [ ] Audit both themes at 1440px, 1024px, 767px, and 375px.
- [ ] Fix low-contrast text, borders, focus rings, selected rows, disabled controls, semantic tags, and chart text using TrustGrid tokens.
- [ ] Verify no horizontal body overflow. Wide tables may scroll inside their own data region.
- [ ] Verify all icon buttons have accessible names and all functional icons use ScopeGlyph.
- [ ] Verify focus order, focus restoration, Enter, Space, and Escape behavior.
- [ ] Verify `prefers-reduced-motion` removes nonessential transitions and chart animation.
- [ ] Verify long Chinese labels, long URLs, IPv6, hashes, timestamps, and large table data do not overlap controls.
- [ ] Commit only audit-driven fixes with `fix: complete TrustGrid accessibility audit`.

## Task 19: Run final preservation and pre-flight audits

**Files:**

- Create: `docs/superpowers/audits/2026-07-19-trustgrid-ui-verification.md`
- Modify: none of the application files unless a check fails.

**Interfaces:**

- Produces the final evidence report. Any failed check blocks completion and reopens the responsible Wave task.

- [ ] **Run the new-copy em-dash audit**

```powershell
rg -n "—" frontend/src
```

Expected: no newly introduced user-visible em dash. Existing unrelated occurrences are listed with provenance.

- [ ] **Run ScopeGlyph consistency audits**

```powershell
pnpm run verify:scopeglyph
```

Expected: no legacy family in product-visible surfaces. The report lists any approved framework-internal or unreachable-demo exception.

- [ ] **Run route and navigation preservation audits**

```powershell
pnpm exec vitest run src/router/trustgridCompatibility.spec.ts
git diff $trustgridBase..HEAD -- frontend/src/router frontend/src/store/modules/permission.ts frontend/src/store/modules/tagsView.ts
```

Expected preservation output lists no changed path, route name, redirect, permission, navigation label, active-menu rule, keep-alive rule, or no-cache rule. Visual `meta.icon` replacements are recorded separately as approved ScopeGlyph changes.

- [ ] **Run query and deep-link audits**

```powershell
pnpm run verify:asset-navigation
pnpm exec vitest run src/views/Asset src/views/Traffic src/views/Login
```

Expected: all existing query and deep-link tests pass. The audit explicitly lists `section`, `tab`, `task`, `redirect`, Traffic time/filter keys, `flowId`, and `ip` as unchanged.

- [ ] **Run forms, payloads, localization, storage, and API diff audits**

```powershell
git diff $trustgridBase..HEAD -- frontend/src/api frontend/src/locales frontend/src/store frontend/src/views | Select-String -Pattern "field:|v-model|payload|query|localStorage|sessionStorage|setStorage|getStorage|t\('"
```

Review every result. The verification document must contain explicit empty lists for changed form fields, payload fields, localization keys, storage keys, and API contracts unless separately approved.

- [ ] **Run product-state audits**

Manually verify loading, silent refresh, empty, error, disabled, permission denied, destructive confirmation, table selection, long content, dark theme, responsive layout, and keyboard focus on the pilot and representative dense pages.

- [ ] **Run contrast and motion audits**

Use browser accessibility inspection and computed styles to verify WCAG AA contrast for body text, buttons, focus indicators, semantic labels, disabled explanatory text, and both themes. Emulate `prefers-reduced-motion: reduce` and confirm nonessential motion is disabled.

- [ ] **Run dependency, TypeScript, unit, lint, and diff checks**

```powershell
git -C D:\CodeWork\ScopeSentry diff $trustgridBase..HEAD -- frontend/package.json frontend/pnpm-lock.yaml
pnpm run ts:check
pnpm run test:unit
$trustgridChanged = git -C D:\CodeWork\ScopeSentry diff --name-only --diff-filter=ACMR "$trustgridBase..HEAD" -- frontend/src
$trustgridFrontendRelative = $trustgridChanged | ForEach-Object { $_ -replace '^frontend/', '' }
$trustgridEslint = $trustgridFrontendRelative | Where-Object { $_ -match '\.(js|ts|tsx|vue)$' }
$trustgridStylelint = $trustgridFrontendRelative | Where-Object { $_ -match '\.(vue|less|css|scss|postcss)$' }
$trustgridPrettier = $trustgridFrontendRelative | Where-Object { $_ -match '\.(js|ts|tsx|vue|less|css|json|md|html)$' }
if ($trustgridEslint.Count -gt 0) { pnpm exec eslint $trustgridEslint }
if ($trustgridStylelint.Count -gt 0) { pnpm exec stylelint $trustgridStylelint }
if ($trustgridPrettier.Count -gt 0) { pnpm exec prettier --check $trustgridPrettier }
git -C D:\CodeWork\ScopeSentry diff --check
git -C D:\CodeWork\ScopeSentry status --short
```

The lint and formatting commands above are read-only and operate only on files changed from `$trustgridBase`. Do not use the repository-wide `--fix` scripts while unrelated user changes are present.

- [ ] **Write the verification report**

The report must include:

1. Applicable tasteskill v2 pre-flight results.
2. Product Console Pre-Flight results.
3. Route, navigation, query, form, payload, localization, storage, API, keyboard, state, density, contrast, responsive, motion, dependency, and worktree preservation results.
4. Brand transition mapping from `#409EFF` to `#246BCE` and the approval reference.
5. Confirmation that the ScopeSentry name and logo survived unchanged.
6. ScopeGlyph remaining-legacy report and every intentional exception.
7. Exact commands, pass/fail results, unrelated baseline failures, and screenshots.
8. Preservation lists for every changed compatibility contract. These lists must be empty unless the user separately approved a change.

- [ ] **Commit the verification evidence only after every check passes**

```powershell
git add docs/superpowers/audits/2026-07-19-trustgrid-ui-verification.md
git commit -m "docs: record TrustGrid verification audit"
```

### Wave 6 rollback boundary

Audit-driven fixes are one focused commit. The verification report is a separate documentation commit. A failed audit is not accepted as a documented exception unless the user explicitly approves that exception; otherwise return to the responsible Wave, fix it, and rerun the affected checks.

---

# Review Gates

Stop after each gate and wait for approval:

1. Wave 1: tokens and ScopeGlyph foundation
2. Wave 2: application shell
3. Wave 3: shared primitives
4. Wave 4: login and dashboard pilot
5. Wave 5A: assets and website risk
6. Wave 5B: scan task and nodes
7. Wave 5C: traffic detection
8. Wave 5D: remaining business and configuration pages
9. Wave 6: final consistency and verification

The first implementation approval authorizes only Wave 1. It does not authorize later Waves.

# Plan Self-Review Result

- Spec coverage: all approved TrustGrid and ScopeGlyph sections map to a task and final audit.
- Compatibility: route, permission, query, form, payload, localization, storage, API, state, and dirty-worktree checks are explicit.
- Scope: no React, Tailwind, external font, new component library, new capability, fake telemetry, logo replacement, or product-name replacement is included.
- Rollback: each shared layer and business page group has a commit-level rollback boundary.
- Pilot pages: login, Dashboard, unified assets, and Traffic Alerts cover authentication, statistics, charts, double navigation, filters, dense tables, status semantics, deep links, and drawers.
- Deferred decisions: layout retirement, new fonts, new capability navigation, backend enum changes, new shortcuts, and information-architecture changes remain outside implementation scope.
