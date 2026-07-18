export type TrafficPermission =
  | 'traffic:read'
  | 'traffic:manage'
  | 'traffic:import'
  | 'traffic:respond'

export const trafficPermissionsByRole: Readonly<Record<string, readonly TrafficPermission[]>> = {
  super_admin: ['traffic:read', 'traffic:manage', 'traffic:import', 'traffic:respond'],
  admin: ['traffic:read'],
  user: [],
  guest: []
}
