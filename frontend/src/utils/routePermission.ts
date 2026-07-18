const normalizePath = (path: string): string => {
  const normalized = `/${path}`.replace(/\/{2,}/g, '/').replace(/\/$/, '')
  return normalized || '/'
}

const joinPath = (parentPath: string, childPath: string): string =>
  normalizePath(childPath.startsWith('/') ? childPath : `${parentPath}/${childPath}`)

const pathMatches = (routePath: string, requestedPath: string): boolean => {
  const routeSegments = normalizePath(routePath).split('/').filter(Boolean)
  const requestedSegments = normalizePath(requestedPath).split('/').filter(Boolean)
  if (routeSegments.length !== requestedSegments.length) {
    return false
  }
  return routeSegments.every(
    (segment, index) => segment.startsWith(':') || segment === requestedSegments[index]
  )
}

const uniquePermissions = (permissions: readonly string[]): string[] => [...new Set(permissions)]

export const hasPermission = (granted: readonly string[], required: string): boolean =>
  granted.includes(required)

const hasAllPermissions = (granted: readonly string[], required: readonly string[]): boolean =>
  required.every((permission) => hasPermission(granted, permission))

export const requiredPermissionsForPath = (
  routes: readonly AppRouteRecordRaw[],
  path: string
): readonly string[] | null => {
  const visit = (
    candidates: readonly AppRouteRecordRaw[],
    parentPath: string,
    inheritedPermissions: readonly string[]
  ): readonly string[] | null => {
    for (const route of candidates) {
      const fullPath = joinPath(parentPath, route.path)
      const requirements = uniquePermissions([
        ...inheritedPermissions,
        ...(route.meta.requiredPermissions ?? [])
      ])
      if (pathMatches(fullPath, path)) {
        return requirements
      }
      if (route.children) {
        const childRequirements = visit(route.children, fullPath, requirements)
        if (childRequirements !== null) {
          return childRequirements
        }
      }
    }
    return null
  }

  return visit(routes, '/', [])
}

export const filterRoutesByPermissions = (
  routes: readonly AppRouteRecordRaw[],
  granted: readonly string[],
  inheritedPermissions: readonly string[] = []
): AppRouteRecordRaw[] => {
  const filtered: AppRouteRecordRaw[] = []
  for (const route of routes) {
    const requirements = uniquePermissions([
      ...inheritedPermissions,
      ...(route.meta.requiredPermissions ?? [])
    ])
    if (!hasAllPermissions(granted, requirements)) {
      continue
    }
    const children = route.children
      ? filterRoutesByPermissions(route.children, granted, requirements)
      : undefined
    if (route.children && children?.length === 0) {
      continue
    }
    filtered.push({
      ...route,
      ...(children ? { children } : {})
    })
  }
  return filtered
}
