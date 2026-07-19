import { mount } from '@vue/test-utils'
import { defineComponent, h, nextTick } from 'vue'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { RouteLocationNormalizedLoaded } from 'vue-router'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import TagsView from './TagsView.vue'
import { setTagsViewHeight, TAGS_VIEW_SCROLL_DURATION } from './helper'

const harness = vi.hoisted(() => {
  const currentRoute = { value: undefined as RouteLocationNormalizedLoaded | undefined }
  const push = vi.fn()
  const actions = {
    closeAll: vi.fn((callback?: Fn) => callback?.()),
    closeLeft: vi.fn(),
    closeRight: vi.fn(),
    closeOther: vi.fn(),
    closeCurrent: vi.fn((_view?: RouteLocationNormalizedLoaded, callback?: Fn) => callback?.()),
    refreshPage: vi.fn()
  }
  const tagsStore = {
    getVisitedViews: [] as RouteLocationNormalizedLoaded[],
    getSelectedTag: undefined as RouteLocationNormalizedLoaded | undefined,
    addVisitedView: vi.fn(),
    addView: vi.fn(),
    setSelectedTag: vi.fn(),
    updateVisitedView: vi.fn()
  }
  const appStore = {
    getTagsView: true,
    getTagsViewIcon: false,
    getIsDark: false
  }

  return { actions, appStore, currentRoute, push, tagsStore }
})

vi.mock('vue-router', async () => {
  const actual = await vi.importActual<typeof import('vue-router')>('vue-router')
  return {
    ...actual,
    useRouter: () => ({ currentRoute: harness.currentRoute, push: harness.push })
  }
})

vi.mock('@/hooks/web/useTagsView', () => ({ useTagsView: () => harness.actions }))
vi.mock('@/store/modules/tagsView', () => ({ useTagsViewStore: () => harness.tagsStore }))
vi.mock('@/store/modules/permission', () => ({
  usePermissionStore: () => ({
    getRouters: [],
    getAddRouters: [{ path: '/dashboard', redirect: '/dashboard/index' }]
  })
}))
vi.mock('@/store/modules/app', () => ({
  useAppStore: () => harness.appStore
}))
vi.mock('@/hooks/web/useI18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/hooks/web/useDesign', () => ({
  useDesign: () => ({ getPrefixCls: () => 'scope-tags-view' })
}))

const ContextMenuStub = defineComponent({
  name: 'ContextMenu',
  props: {
    schema: { type: Array, default: () => [] },
    tagItem: { type: Object, default: () => ({}) },
    trigger: { type: String, default: 'contextmenu' }
  },
  emits: ['visibleChange'],
  setup(_, { slots }) {
    return () => h('div', { class: 'context-menu-stub' }, slots.default?.())
  }
})

const ElScrollbarStub = defineComponent({
  name: 'ElScrollbar',
  setup(_, { slots, expose }) {
    expose({ wrapRef: document.createElement('div') })
    return () => h('div', slots.default?.())
  }
})

const RouterLinkStub = defineComponent({
  name: 'RouterLink',
  props: { to: { type: Object, required: true } },
  setup(_, { slots }) {
    return () => h('a', slots.default?.({ navigate: vi.fn() }))
  }
})

const route = (name: string, path: string, affix = false) =>
  ({
    name,
    path,
    fullPath: path,
    meta: { title: name, affix },
    matched: []
  }) as unknown as RouteLocationNormalizedLoaded

const mountTagsView = () =>
  mount(TagsView, {
    global: {
      stubs: {
        ContextMenu: ContextMenuStub,
        ElScrollbar: ElScrollbarStub,
        Icon: true,
        'router-link': RouterLinkStub
      }
    }
  })

describe('TagsView', () => {
  const selected = route('ScanTask', '/task-management/ScanTask')
  const fallback = route('Dashboard', '/dashboard/index', true)

  beforeEach(() => {
    vi.clearAllMocks()
    harness.currentRoute.value = selected
    harness.tagsStore.getVisitedViews = [fallback, selected]
    harness.tagsStore.getSelectedTag = selected
    harness.appStore.getTagsView = true
    document.documentElement.style.removeProperty('--tags-view-height')
  })

  it('keeps tag route names and destinations unchanged', () => {
    const wrapper = mountTagsView()
    const destinations = wrapper.findAllComponents(RouterLinkStub).map((link) => link.props('to'))

    expect(destinations).toEqual([fallback, selected])
  })

  it('dispatches every existing tag command and preserves close navigation destinations', () => {
    const wrapper = mountTagsView()
    const contextMenus = wrapper.findAllComponents(ContextMenuStub)
    const tagCommands = contextMenus[1].props('schema') as Array<{ command: () => void }>
    const utilityCommands = contextMenus.at(-1)!.props('schema') as Array<{ command: () => void }>

    tagCommands[0].command()
    tagCommands[1].command()
    tagCommands[2].command()
    tagCommands[3].command()
    tagCommands[4].command()
    tagCommands[5].command()
    utilityCommands[0].command()
    utilityCommands[1].command()
    utilityCommands[2].command()
    utilityCommands[3].command()
    utilityCommands[4].command()
    utilityCommands[5].command()

    expect(harness.actions.refreshPage).toHaveBeenCalledWith(selected)
    expect(harness.actions.closeCurrent).toHaveBeenCalledWith(selected, expect.any(Function))
    expect(harness.actions.closeLeft).toHaveBeenCalledTimes(2)
    expect(harness.actions.closeRight).toHaveBeenCalledTimes(2)
    expect(harness.actions.closeOther).toHaveBeenCalledTimes(2)
    expect(harness.actions.closeAll).toHaveBeenCalledTimes(2)
    expect(harness.push).toHaveBeenCalledWith(selected)
  })

  it('uses the approved TrustGrid normal motion duration for tag scrolling', () => {
    expect(TAGS_VIEW_SCROLL_DURATION).toBe(160)
  })

  it('synchronizes the compact visible height during component setup', async () => {
    document.documentElement.style.setProperty('--tags-view-height', '35px')
    mountTagsView()

    expect(document.documentElement.style.getPropertyValue('--tags-view-height')).toBe('32px')
    await nextTick()
    expect(document.documentElement.style.getPropertyValue('--tags-view-height')).toBe('32px')
    setTagsViewHeight(false)
    expect(document.documentElement.style.getPropertyValue('--tags-view-height')).toBe('0px')
    setTagsViewHeight(true)
    expect(document.documentElement.style.getPropertyValue('--tags-view-height')).toBe('32px')
  })

  it('renders the actions trigger with the existing tools label and all six commands', async () => {
    const wrapper = mountTagsView()
    const actionTrigger = wrapper.find('button[aria-label="common.tool"]')
    const actionMenu = wrapper.findAllComponents(ContextMenuStub).at(-1)!

    expect(actionTrigger.exists()).toBe(true)
    expect(actionTrigger.attributes('title')).toBe('common.tool')
    await actionTrigger.trigger('click')
    expect(actionMenu.props('trigger')).toBe('click')
    expect(harness.actions.closeAll).not.toHaveBeenCalled()
    expect(actionMenu.props('schema')).toHaveLength(6)
  })

  it('uses the configurable Element primary token for selected tag and settings feedback', () => {
    const srcRoot = resolve(__dirname, '../../..')
    const tagsViewSource = readFileSync(
      resolve(srcRoot, 'components/TagsView/src/TagsView.vue'),
      'utf8'
    )
    const settingSource = readFileSync(
      resolve(srcRoot, 'components/Setting/src/Setting.vue'),
      'utf8'
    )

    expect(tagsViewSource).toContain('background-color: var(--el-color-primary)')
    expect(tagsViewSource).toContain('border: 1px solid var(--el-color-primary)')
    expect(settingSource).toContain('bg-[var(--el-color-primary)]')
  })

  it('uses global selectors for the teleported settings drawer surfaces', () => {
    const srcRoot = resolve(__dirname, '../../..')
    const settingSource = readFileSync(
      resolve(srcRoot, 'components/Setting/src/Setting.vue'),
      'utf8'
    )

    expect(settingSource).toContain(':global(.scope-setting__drawer)')
    expect(settingSource).toContain(':global(.scope-setting__drawer .el-drawer__header)')
    expect(settingSource).toContain(':global(.scope-setting__drawer .el-drawer__body)')
    expect(settingSource).not.toMatch(/:deep\(\.scope-setting__drawer/)
  })

  it('keeps each non-affix close control keyboard-visible', () => {
    const source = readFileSync(resolve(__dirname, 'TagsView.vue'), 'utf8')
    const closeStyle = source.match(/&--close\s*\{([\s\S]*?)\n\s*\}/)?.[1] ?? ''

    expect(closeStyle).not.toContain('display: none')
    expect(source).toMatch(/__item--affix\):focus-within/)
  })

  it('uses only defined TrustGrid tokens and no hardcoded brand color in Task 6 sources', () => {
    const srcRoot = resolve(__dirname, '../../..')
    const taskFiles = [
      'components/TagsView/src/TagsView.vue',
      'components/TagsView/src/TagsView.spec.ts',
      'components/TagsView/src/helper.ts',
      'layout/components/ToolHeader.vue',
      'components/UserInfo/src/UserInfo.vue',
      'components/Setting/src/Setting.vue',
      'components/Setting/src/components/InterfaceDisplay.vue',
      'components/Setting/src/components/ColorRadioPicker.vue',
      'components/Setting/src/components/LayoutRadioPicker.vue'
    ]
    const tokenSource = readFileSync(resolve(srcRoot, 'styles/trustgrid.tokens.css'), 'utf8')
    const definedTokens = new Set(
      [...tokenSource.matchAll(/--(tg-[\w-]+)\s*:/g)].map((match) => match[1])
    )
    const taskSource = taskFiles
      .map((file) => readFileSync(resolve(srcRoot, file), 'utf8'))
      .join('\n')
    const taskStyleSource = taskFiles
      .filter((file) => file.endsWith('.vue'))
      .map((file) => readFileSync(resolve(srcRoot, file), 'utf8'))
      .join('\n')
    const usedTokens = [...taskSource.matchAll(/var\(--(tg-[\w-]+)\)/g)].map((match) => match[1])

    expect(usedTokens.filter((token) => !definedTokens.has(token))).toEqual([])
    expect(taskStyleSource).not.toMatch(/#246bce/i)
  })
})
