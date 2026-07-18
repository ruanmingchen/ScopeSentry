interface JwtPayload {
  role?: unknown
}

const decodePayload = (value: string): JwtPayload | null => {
  try {
    const normalized = value.replace(/-/g, '+').replace(/_/g, '/')
    const padded = normalized.padEnd(Math.ceil(normalized.length / 4) * 4, '=')
    const bytes = Uint8Array.from(atob(padded), (character) => character.charCodeAt(0))
    const payload = JSON.parse(new TextDecoder().decode(bytes)) as unknown
    return typeof payload === 'object' && payload !== null ? (payload as JwtPayload) : null
  } catch {
    return null
  }
}

export const decodeJwtRole = (token: string): string => {
  const normalizedToken = token.trim().replace(/^Bearer\s+/i, '')
  const parts = normalizedToken.split('.')
  if (parts.length !== 3 || !parts[1]) {
    return ''
  }
  const payload = decodePayload(parts[1])
  return typeof payload?.role === 'string' ? payload.role : ''
}
