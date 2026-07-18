import { describe, expect, it } from 'vitest'

import { allowedTargetTypes, requiredDirection, validateWhitelistTarget } from './whitelist'

describe('traffic whitelist input rules', () => {
  it.each([
    ['192.168.001.010', '192.168.1.10'],
    ['2001:0db8::1', '2001:db8::1'],
    ['10.0.0.0/24', '10.0.0.0/24'],
    ['2001:db8::/64', '2001:db8::/64'],
    ['10.0.0.1 - 10.0.0.9', '10.0.0.1-10.0.0.9']
  ])('normalizes valid IP shape %s', (value, normalized) => {
    expect(validateWhitelistTarget('IP', value, false)).toEqual({ valid: true, normalized })
  })

  it('rejects invalid prefixes, mixed or reversed ranges, and empty values', () => {
    expect(validateWhitelistTarget('IP', '10.0.0.0/33', false).valid).toBe(false)
    expect(validateWhitelistTarget('IP', '10.0.0.9-10.0.0.1', false).valid).toBe(false)
    expect(validateWhitelistTarget('IP', '10.0.0.1-2001:db8::1', false).valid).toBe(false)
    expect(validateWhitelistTarget('IP', '', false).valid).toBe(false)
  })

  it('normalizes exact and wildcard domains without storing wildcard syntax', () => {
    expect(validateWhitelistTarget('DOMAIN', 'Example.COM.', false)).toEqual({
      valid: true,
      normalized: 'example.com'
    })
    expect(validateWhitelistTarget('DOMAIN', '*.Example.COM', true)).toEqual({
      valid: true,
      normalized: 'example.com'
    })
  })

  it('accepts only credential-free HTTP and HTTPS URLs', () => {
    expect(validateWhitelistTarget('URL', 'HTTPS://Example.COM/a?b=1', false)).toEqual({
      valid: true,
      normalized: 'https://example.com/a?b=1'
    })
    expect(validateWhitelistTarget('URL', 'ftp://example.com/a', false).valid).toBe(false)
    expect(validateWhitelistTarget('URL', 'https://user:pass@example.com/a', false).valid).toBe(
      false
    )
  })

  it('locks product categories to supported target types and directions', () => {
    expect(allowedTargetTypes('TARGET_INTELLIGENCE')).toEqual(['IP', 'DOMAIN', 'URL'])
    expect(allowedTargetTypes('INTERNAL_ASSET_IP')).toEqual(['IP'])
    expect(allowedTargetTypes('MONITORED_IP_RANGE')).toEqual(['IP'])
    expect(requiredDirection('TARGET_INTELLIGENCE', 'IP')).toBe('DESTINATION')
    expect(requiredDirection('TARGET_INTELLIGENCE', 'DOMAIN')).toBe('ANY')
    expect(requiredDirection('INTERNAL_ASSET_IP', 'IP')).toBe('SOURCE')
    expect(requiredDirection('MONITORED_IP_RANGE', 'IP')).toBe('ANY')
  })
})
