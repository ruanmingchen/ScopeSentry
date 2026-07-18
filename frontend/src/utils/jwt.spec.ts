import { describe, expect, it } from 'vitest'
import { decodeJwtRole } from './jwt'

const encodePayload = (payload: object): string =>
  btoa(JSON.stringify(payload)).replace(/=/g, '').replace(/\+/g, '-').replace(/\//g, '_')

const tokenWithPayload = (payload: object): string => `header.${encodePayload(payload)}.signature`

describe('decodeJwtRole', () => {
  it('decodes a role from a raw token', () => {
    expect(decodeJwtRole(tokenWithPayload({ role: 'super_admin' }))).toBe('super_admin')
  })

  it('accepts a Bearer token without changing its role', () => {
    expect(decodeJwtRole(`Bearer ${tokenWithPayload({ role: 'admin' })}`)).toBe('admin')
  })

  it('returns an empty role for malformed or missing payload data', () => {
    expect(decodeJwtRole('not-a-jwt')).toBe('')
    expect(decodeJwtRole(tokenWithPayload({}))).toBe('')
    expect(decodeJwtRole(tokenWithPayload({ role: 42 }))).toBe('')
  })

  it('preserves an unknown role so permission mapping can deny it', () => {
    expect(decodeJwtRole(tokenWithPayload({ role: 'auditor' }))).toBe('auditor')
  })
})
