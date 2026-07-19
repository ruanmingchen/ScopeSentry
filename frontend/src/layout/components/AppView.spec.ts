import { describe, expect, it, vi } from 'vitest'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'

vi.mock('@/store/modules/app', () => ({
  useAppStore: () => ({
    getLayout: 'classic',
    getFixedHeader: false,
    getFooter: false,
    getTagsView: true
  })
}))

vi.mock('@/store/modules/tagsView', () => ({
  useTagsViewStore: () => ({ getCachedViews: [] })
}))

import * as appView from './AppView.vue'
import * as configGlobal from '@/components/ConfigGlobal/src/ConfigGlobal.vue'

const appViewSource = readFileSync(resolve(__dirname, 'AppView.vue'), 'utf8')

describe('TrustGrid shell behavior', () => {
  it('keys the asset information route by path and other routes by fullPath', () => {
    expect(
      appView.getRouteViewKey({
        name: 'Asset-Information',
        path: '/asset/1',
        fullPath: '/asset/1?tab=ports'
      })
    ).toBe('/asset/1')
    expect(
      appView.getRouteViewKey({
        name: 'Dashboard',
        path: '/dashboard',
        fullPath: '/dashboard?range=24h'
      })
    ).toBe('/dashboard?range=24h')
  })

  it('forces the classic layout only below the 768px mobile breakpoint', () => {
    expect(configGlobal.getViewportLayoutState(767, 'top')).toEqual({
      mobile: true,
      layout: 'classic',
      leftMenuMinWidth: '0'
    })
    expect(configGlobal.getViewportLayoutState(768, 'top')).toEqual({
      mobile: false,
      layout: 'top',
      leftMenuMinWidth: '64px'
    })
  })

  it('uses the responsive shell gutter for all AppView geometry', () => {
    expect(appViewSource).toContain('p-[var(--tg-shell-gutter)]')
    expect(appViewSource).not.toContain('var(--app-content-padding)')
  })
})
