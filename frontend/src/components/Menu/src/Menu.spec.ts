import { mount } from '@vue/test-utils'
import { ElTooltip } from 'element-plus'
import { defineComponent, h, nextTick } from 'vue'
import { describe, expect, it, vi } from 'vitest'
import * as menuHelper from './helper'
import { useRenderMenuTitle } from './components/useRenderMenuTitle'
;(globalThis as typeof globalThis & { React?: unknown }).React = {
  createElement: (
    type: string | ReturnType<typeof defineComponent>,
    props: Recordable,
    ...children: unknown[]
  ) => {
    const normalizedChildren = children.flatMap((child) =>
      typeof child === 'function' && typeof type === 'string' ? child() : child
    )
    if (typeof type === 'string') {
      return h(
        type,
        props,
        normalizedChildren.length === 1 ? normalizedChildren[0] : normalizedChildren
      )
    }
    return h(
      type,
      props,
      normalizedChildren.length ? { default: () => normalizedChildren } : undefined
    )
  }
}

const tabMenuMocks = vi.hoisted(() => ({
  app: {
    getCollapse: false,
    getFixedMenu: false,
    setCollapse: vi.fn()
  },
  permission: {
    getRouters: [
      {
        path: '/traffic',
        meta: { alwaysShow: true, icon: 'scope.module.traffic', title: 'Traffic' }
      }
    ] as AppRouteRecordRaw[],
    setMenuTabRouters: vi.fn()
  },
  push: vi.fn(),
  route: { value: { path: '/traffic' } }
}))

vi.mock('@/store/modules/app', () => ({
  useAppStore: () => tabMenuMocks.app
}))

vi.mock('@/store/modules/permission', () => ({
  usePermissionStore: () => tabMenuMocks.permission
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({ currentRoute: tabMenuMocks.route, push: tabMenuMocks.push })
}))

vi.mock('@/hooks/web/useDesign', () => ({
  useDesign: () => ({
    getPrefixCls: (name: string) => `v-${name}`,
    variables: { namespace: 'v' }
  })
}))

vi.mock('@/components/Menu', () => ({
  Menu: defineComponent({ name: 'Menu', setup: () => () => h('div') })
}))

import TabMenu from '@/components/TabMenu/src/TabMenu.vue'
import { Icon } from '@/components/Icon'

const resolveActiveMenu = Reflect.get(menuHelper, 'resolveActiveMenu') as
  | ((route: AppRouteRecordRaw) => string)
  | undefined

const getMenuLabel = Reflect.get(menuHelper, 'getMenuLabel') as
  | ((route: AppRouteRecordRaw) => string)
  | undefined

const resolveMenuCollapse = Reflect.get(menuHelper, 'resolveMenuCollapse') as
  | ((layout: LayoutType, collapse: boolean) => boolean)
  | undefined

describe('TrustGrid menu route contracts', () => {
  it('uses activeMenu for detail routes while retaining the visible parent selection', () => {
    expect(resolveActiveMenu).toBeTypeOf('function')
    expect(
      resolveActiveMenu?.({
        path: '/project-management/project-detail',
        meta: { activeMenu: '/project-management', title: 'Project detail' }
      } as AppRouteRecordRaw)
    ).toBe('/project-management')
  })

  it('keeps the current route path active when activeMenu is absent', () => {
    expect(resolveActiveMenu).toBeTypeOf('function')
    expect(
      resolveActiveMenu?.({
        path: '/traffic/alerts',
        meta: { title: 'Traffic alerts' }
      } as AppRouteRecordRaw)
    ).toBe('/traffic/alerts')
  })

  it('does not request collapsed menu titles for top or cut-menu layouts', () => {
    expect(resolveMenuCollapse).toBeTypeOf('function')
    expect(resolveMenuCollapse?.('top', true)).toBe(false)
    expect(resolveMenuCollapse?.('cutMenu', true)).toBe(false)
    expect(resolveMenuCollapse?.('classic', true)).toBe(true)
  })

  it('uses the visible nested child title when a parent has one visible child', () => {
    expect(getMenuLabel).toBeTypeOf('function')
    const parent = {
      path: '/traffic',
      meta: { title: 'Traffic' },
      children: [
        { path: 'dashboard', meta: { title: 'Dashboard' } },
        { path: 'internal', meta: { hidden: true, title: 'Internal' } }
      ]
    } as AppRouteRecordRaw

    const { onlyOneChild, oneShowingChild } = menuHelper.hasOneShowingChild(parent.children, parent)

    expect(oneShowingChild).toBe(true)
    expect(getMenuLabel?.(onlyOneChild as AppRouteRecordRaw)).toBe('Dashboard')
  })

  it('keeps a collapsed menu icon as the tooltip trigger with an accessible name', () => {
    const { renderMenuTitle } = useRenderMenuTitle()
    const Harness = defineComponent({
      setup() {
        return () =>
          h('div', [
            renderMenuTitle({ icon: 'scope.module.traffic', title: 'Traffic' }, { collapse: true })
          ])
      }
    })

    const wrapper = mount(Harness)
    const trigger = wrapper.get('[data-menu-title-trigger]')

    expect(trigger.element.tagName).toBe('I')
    expect(trigger.attributes('aria-label')).toBe('Traffic')
    expect(wrapper.find('.v-menu__title').attributes('aria-hidden')).toBe('true')
    expect(wrapper.getComponent(ElTooltip).props('content')).toBe('Traffic')
  })

  it('keeps TabMenu entries focusable and activates them with Enter and Space', async () => {
    const wrapper = mount(TabMenu, { attachTo: document.body })
    const [entry, collapseControl] = wrapper.findAll('[role="button"]')

    ;(entry.element as HTMLElement).focus()
    expect(document.activeElement).toBe(entry.element)
    expect(entry.attributes('tabindex')).toBe('0')

    await entry.trigger('keydown', { key: 'Enter' })
    await entry.trigger('keydown', { key: ' ' })
    await nextTick()

    expect(tabMenuMocks.push).toHaveBeenCalledTimes(2)
    expect(tabMenuMocks.push).toHaveBeenNthCalledWith(1, '/traffic')
    expect(tabMenuMocks.push).toHaveBeenNthCalledWith(2, '/traffic')
    expect(collapseControl.attributes('tabindex')).toBe('0')
    ;(collapseControl.element as HTMLElement).focus()
    expect(document.activeElement).toBe(collapseControl.element)
    await collapseControl.trigger('keydown', { key: 'Enter' })
    await collapseControl.trigger('keydown', { key: ' ' })
    expect(tabMenuMocks.app.setCollapse).toHaveBeenCalledTimes(2)
    expect(tabMenuMocks.app.setCollapse).toHaveBeenCalledWith(true)

    wrapper.unmount()
  })

  it('uses a neutral ScopeGlyph when a cut-menu route has no icon', () => {
    const originalRouters = tabMenuMocks.permission.getRouters
    tabMenuMocks.permission.getRouters = [
      {
        path: '/dashboard',
        meta: { alwaysShow: true, title: 'Dashboard' }
      }
    ] as AppRouteRecordRaw[]

    try {
      const wrapper = mount(TabMenu)

      expect(wrapper.findAllComponents(Icon)[0].props('icon')).toBe('scope.utility.info')
      wrapper.unmount()
    } finally {
      tabMenuMocks.permission.getRouters = originalRouters
    }
  })

  it('labels a cut-menu parent from its only visible child', () => {
    const originalRouters = tabMenuMocks.permission.getRouters
    tabMenuMocks.permission.getRouters = [
      {
        path: '/project-management',
        meta: {},
        children: [
          {
            path: 'index',
            meta: { title: 'Project management' }
          },
          {
            path: 'detail',
            meta: { hidden: true, title: 'Project detail' }
          }
        ]
      }
    ] as AppRouteRecordRaw[]

    try {
      const wrapper = mount(TabMenu)

      expect(wrapper.get('.v-tab-menu__item').attributes('aria-label')).toBe('Project management')
      wrapper.unmount()
    } finally {
      tabMenuMocks.permission.getRouters = originalRouters
    }
  })
})
