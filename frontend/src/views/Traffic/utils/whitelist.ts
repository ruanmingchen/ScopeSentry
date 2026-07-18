import type {
  WhitelistCategory,
  WritableWhitelistDirection,
  WritableWhitelistTargetType
} from '@/api/traffic/types/whitelist'

export interface WhitelistValidationResult {
  valid: boolean
  normalized?: string
  message?: string
}

interface ParsedIp {
  version: 4 | 6
  normalized: string
  numeric: bigint
}

const invalid = (message: string): WhitelistValidationResult => ({ valid: false, message })

const parseIpv4 = (value: string): ParsedIp | null => {
  const parts = value.split('.')
  if (parts.length !== 4 || parts.some((part) => !/^\d{1,3}$/.test(part))) return null
  const octets = parts.map(Number)
  if (octets.some((part) => part > 255)) return null
  return {
    version: 4,
    normalized: octets.join('.'),
    numeric: octets.reduce((result, part) => (result << 8n) + BigInt(part), 0n)
  }
}

const parseIpv6 = (value: string): ParsedIp | null => {
  try {
    const url = new URL(`http://[${value}]/`)
    const normalized = url.hostname.slice(1, -1).toLowerCase()
    const sides = normalized.split('::')
    if (sides.length > 2) return null
    const left = sides[0] ? sides[0].split(':') : []
    const right = sides[1] ? sides[1].split(':') : []
    const missing = 8 - left.length - right.length
    if ((sides.length === 1 && missing !== 0) || missing < 0) return null
    const segments = [...left, ...Array(missing).fill('0'), ...right]
    if (segments.length !== 8 || segments.some((part) => !/^[0-9a-f]{1,4}$/.test(part))) {
      return null
    }
    return {
      version: 6,
      normalized,
      numeric: segments.reduce((result, part) => (result << 16n) + BigInt(`0x${part}`), 0n)
    }
  } catch {
    return null
  }
}

const parseIp = (value: string): ParsedIp | null =>
  parseIpv4(value.trim()) || parseIpv6(value.trim())

const validateIp = (value: string): WhitelistValidationResult => {
  const range = value.split('-').map((part) => part.trim())
  if (range.length === 2) {
    const start = parseIp(range[0])
    const end = parseIp(range[1])
    if (!start || !end || start.version !== end.version || start.numeric > end.numeric) {
      return invalid('Invalid or reversed IP range')
    }
    return { valid: true, normalized: `${start.normalized}-${end.normalized}` }
  }
  if (range.length > 2) return invalid('Invalid IP range')

  const cidr = value.split('/').map((part) => part.trim())
  if (cidr.length === 2) {
    const address = parseIp(cidr[0])
    const prefix = Number(cidr[1])
    const maximum = address?.version === 4 ? 32 : 128
    if (!address || !/^\d+$/.test(cidr[1]) || prefix < 0 || prefix > maximum) {
      return invalid('Invalid CIDR prefix')
    }
    return { valid: true, normalized: `${address.normalized}/${prefix}` }
  }
  if (cidr.length > 2) return invalid('Invalid CIDR')

  const address = parseIp(value)
  return address ? { valid: true, normalized: address.normalized } : invalid('Invalid IP target')
}

const validateDomain = (value: string, domainWildcard: boolean): WhitelistValidationResult => {
  let normalized = value.trim().toLowerCase().replace(/\.$/, '')
  if (domainWildcard && normalized.startsWith('*.')) normalized = normalized.slice(2)
  const labels = normalized.split('.')
  if (
    normalized.length > 253 ||
    labels.length < 2 ||
    labels.some(
      (label) =>
        !label ||
        label.length > 63 ||
        !/^[a-z0-9-]+$/.test(label) ||
        label.startsWith('-') ||
        label.endsWith('-')
    )
  ) {
    return invalid('Invalid domain target')
  }
  return { valid: true, normalized }
}

const validateUrl = (value: string): WhitelistValidationResult => {
  try {
    const parsed = new URL(value.trim())
    if (!['http:', 'https:'].includes(parsed.protocol) || parsed.username || parsed.password) {
      return invalid('Only credential-free HTTP and HTTPS URLs are allowed')
    }
    return { valid: true, normalized: parsed.toString() }
  } catch {
    return invalid('Invalid URL target')
  }
}

export const validateWhitelistTarget = (
  targetType: WritableWhitelistTargetType,
  value: string,
  domainWildcard: boolean
): WhitelistValidationResult => {
  if (!value.trim()) return invalid('Target is required')
  if (targetType === 'IP') return validateIp(value.trim())
  if (targetType === 'DOMAIN') return validateDomain(value, domainWildcard)
  return validateUrl(value)
}

export const allowedTargetTypes = (
  category: WhitelistCategory
): readonly WritableWhitelistTargetType[] =>
  category === 'TARGET_INTELLIGENCE' ? ['IP', 'DOMAIN', 'URL'] : ['IP']

export const requiredDirection = (
  category: WhitelistCategory,
  targetType: WritableWhitelistTargetType
): WritableWhitelistDirection => {
  if (category === 'INTERNAL_ASSET_IP') return 'SOURCE'
  if (category === 'TARGET_INTELLIGENCE' && targetType === 'IP') return 'DESTINATION'
  return 'ANY'
}
