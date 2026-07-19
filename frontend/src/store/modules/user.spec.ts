import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { useUserStore } from './user'

vi.mock('@/router', () => ({
  default: {
    replace: vi.fn()
  }
}))

const encodePayload = (payload: object): string =>
  btoa(JSON.stringify(payload)).replace(/=/g, '').replace(/\+/g, '-').replace(/\//g, '_')

const tokenForRole = (role: string): string => `header.${encodePayload({ role })}.signature`

describe('user traffic session', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('sets token, identity and permissions atomically from the JWT role', () => {
    const userStore = useUserStore()
    const token = tokenForRole('super_admin')

    userStore.setSession(token, 'alice')

    expect(userStore.getToken).toBe(`Bearer ${token}`)
    expect(userStore.getUserInfo?.username).toBe('alice')
    expect(userStore.getUserInfo?.role).toBe('super_admin')
    expect(userStore.getPermissions).toEqual([
      'traffic:read',
      'traffic:manage',
      'traffic:import',
      'traffic:respond'
    ])
  })

  it('does not grant traffic access to an unknown role', () => {
    const userStore = useUserStore()

    userStore.setSession(`Bearer ${tokenForRole('auditor')}`, 'reviewer')

    expect(userStore.getToken.startsWith('Bearer Bearer')).toBe(false)
    expect(userStore.getUserInfo?.role).toBe('auditor')
    expect(userStore.getPermissions).toEqual([])
  })

  it('restores admin traffic visibility from a persisted pre-permission session', () => {
    const userStore = useUserStore()
    const token = tokenForRole('admin')

    userStore.token = `Bearer ${token}`
    userStore.userInfo = {
      username: 'admin',
      password: '',
      role: '',
      roleId: ''
    }
    userStore.permissions = []

    expect(userStore.getPermissions).toEqual(['traffic:read'])
  })

  it('clears permissions together with the rest of the session', () => {
    const userStore = useUserStore()
    userStore.setSession(tokenForRole('admin'), 'admin-user')

    userStore.reset()

    expect(userStore.getToken).toBe('')
    expect(userStore.getUserInfo).toBeUndefined()
    expect(userStore.getPermissions).toEqual([])
  })
})
