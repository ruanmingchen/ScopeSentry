import { describe, expect, it } from 'vitest'
import {
  filterRoutesByPermissions,
  hasPermission,
  requiredPermissionsForPath
} from './routePermission'
import { trafficPermissionsByRole } from '@/constants/trafficPermissions'
import { asyncRouterMap } from '@/router'

const routes: AppRouteRecordRaw[] = [
  {
    path: '/traffic',
    name: 'Traffic',
    meta: {},
    children: [
      {
        path: 'alerts',
        name: 'TrafficAlerts',
        meta: { requiredPermissions: ['traffic:read'] }
      },
      {
        path: 'rules/:sid',
        name: 'TrafficRuleDetail',
        meta: { requiredPermissions: ['traffic:read', 'traffic:manage'] }
      }
    ]
  },
  {
    path: '/public',
    name: 'Public',
    meta: {}
  }
]

describe('traffic role permissions', () => {
  it('matches the backend role matrix', () => {
    expect(trafficPermissionsByRole.super_admin).toEqual([
      'traffic:read',
      'traffic:manage',
      'traffic:import',
      'traffic:respond'
    ])
    expect(trafficPermissionsByRole.admin).toEqual(['traffic:read'])
    expect(trafficPermissionsByRole.user).toEqual([])
    expect(trafficPermissionsByRole.guest).toEqual([])
  })

  it('requires every permission declared by a route', () => {
    expect(hasPermission(['traffic:read'], 'traffic:read')).toBe(true)
    expect(hasPermission(['traffic:read'], 'traffic:manage')).toBe(false)
  })
})

describe('requiredPermissionsForPath', () => {
  it('resolves child and dynamic paths', () => {
    expect(requiredPermissionsForPath(routes, '/traffic/alerts')).toEqual(['traffic:read'])
    expect(requiredPermissionsForPath(routes, '/traffic/rules/210001')).toEqual([
      'traffic:read',
      'traffic:manage'
    ])
  })

  it('distinguishes public and unknown paths', () => {
    expect(requiredPermissionsForPath(routes, '/public')).toEqual([])
    expect(requiredPermissionsForPath(routes, '/missing')).toBeNull()
  })
})

describe('filterRoutesByPermissions', () => {
  it('retains only routes whose full requirements are granted', () => {
    const filtered = filterRoutesByPermissions(routes, ['traffic:read'])

    expect(filtered[0].children?.map((route) => route.name)).toEqual(['TrafficAlerts'])
    expect(filtered.map((route) => route.name)).toEqual(['Traffic', 'Public'])
  })

  it('removes a protected parent when none of its children are accessible', () => {
    const filtered = filterRoutesByPermissions(routes, [])

    expect(filtered.map((route) => route.name)).toEqual(['Public'])
  })
})

describe('traffic analytics routes', () => {
  it('registers the three cached read-only analytics pages behind traffic:read', () => {
    const traffic = asyncRouterMap.find((route) => route.path === '/traffic')

    expect(traffic?.redirect).toBe('/traffic/dashboard')
    expect(
      traffic?.children
        ?.filter((route) =>
          ['TrafficDashboard', 'TrafficSourceProfiles', 'TrafficStatistics'].includes(
            String(route.name)
          )
        )
        .map((route) => ({
          name: route.name,
          permissions: route.meta?.requiredPermissions,
          noCache: route.meta?.noCache
        }))
    ).toEqual([
      { name: 'TrafficDashboard', permissions: ['traffic:read'], noCache: false },
      { name: 'TrafficSourceProfiles', permissions: ['traffic:read'], noCache: false },
      { name: 'TrafficStatistics', permissions: ['traffic:read'], noCache: false }
    ])
  })

  it('registers the two cached control read pages behind traffic:read', () => {
    const traffic = asyncRouterMap.find((route) => route.path === '/traffic')

    expect(
      traffic?.children
        ?.filter((route) =>
          ['TrafficEngineRules', 'TrafficKnowledgeBase'].includes(String(route.name))
        )
        .map((route) => ({
          name: route.name,
          permissions: route.meta?.requiredPermissions,
          noCache: route.meta?.noCache
        }))
    ).toEqual([
      { name: 'TrafficEngineRules', permissions: ['traffic:read'], noCache: false },
      { name: 'TrafficKnowledgeBase', permissions: ['traffic:read'], noCache: false }
    ])
  })

  it('registers the cached read-only whitelist page behind traffic:read', () => {
    const traffic = asyncRouterMap.find((route) => route.path === '/traffic')
    const whitelist = traffic?.children?.find((route) => route.name === 'TrafficWhitelists')

    expect(whitelist?.path).toBe('whitelists')
    expect(whitelist?.meta?.requiredPermissions).toEqual(['traffic:read'])
    expect(whitelist?.meta?.noCache).toBe(false)
  })

  it('registers the cached read-only response page behind traffic:read', () => {
    const traffic = asyncRouterMap.find((route) => route.path === '/traffic')
    const blocks = traffic?.children?.find((route) => route.name === 'TrafficBlocks')

    expect(blocks?.path).toBe('blocks')
    expect(blocks?.meta?.requiredPermissions).toEqual(['traffic:read'])
    expect(blocks?.meta?.noCache).toBe(false)
  })
})
