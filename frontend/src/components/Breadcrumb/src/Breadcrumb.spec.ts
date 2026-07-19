import { describe, expect, it } from 'vitest'
import { filterBreadcrumb } from './helper'
import * as breadcrumbHelper from './helper'

const getBreadcrumbItemNavigation = Reflect.get(breadcrumbHelper, 'getBreadcrumbItemNavigation') as
  | ((route: AppRouteRecordRaw) => { disabled: boolean; to: { path: string } })
  | undefined

describe('TrustGrid breadcrumb route contracts', () => {
  it('keeps nested breadcrumb paths while removing non-navigable hidden routes', () => {
    const routes = filterBreadcrumb([
      {
        path: '/projects',
        meta: { title: 'Projects' },
        children: [
          { path: 'list', meta: { title: 'Project list' } },
          { path: 'detail', meta: { hidden: true, title: 'Project detail' } }
        ]
      }
    ] as AppRouteRecordRaw[])

    expect(routes).toMatchObject([
      {
        path: '/projects',
        children: [{ path: '/projects/list', meta: { title: 'Project list' } }]
      }
    ])
  })

  it('retains the current no-redirect breadcrumb destination contract', () => {
    expect(getBreadcrumbItemNavigation).toBeTypeOf('function')
    expect(
      getBreadcrumbItemNavigation?.({
        path: '/traffic/alerts',
        redirect: 'noredirect',
        meta: { title: 'Traffic alerts' }
      } as AppRouteRecordRaw)
    ).toEqual({ disabled: true, to: { path: '' } })
  })

  it('keeps redirectable breadcrumb entries navigable at their resolved path', () => {
    expect(getBreadcrumbItemNavigation).toBeTypeOf('function')
    expect(
      getBreadcrumbItemNavigation?.({
        path: '/traffic',
        redirect: '/traffic/dashboard',
        meta: { title: 'Traffic' }
      } as AppRouteRecordRaw)
    ).toEqual({ disabled: false, to: { path: '/traffic' } })
  })
})
