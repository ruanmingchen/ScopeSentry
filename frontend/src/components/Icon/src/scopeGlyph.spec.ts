import tablerCollection from '@iconify/json/json/tabler.json'
import { describe, expect, it } from 'vitest'
import { resolveScopeGlyph, scopeGlyphMap } from './scopeGlyph'

describe('ScopeGlyph registry', () => {
  it('keeps scan nodes, host agents, findings, and response actions semantically distinct', () => {
    expect(resolveScopeGlyph('scope.object.scan-node')).toBe('tabler:topology-star-3')
    expect(resolveScopeGlyph('scope.object.host-agent')).toBe('tabler:device-desktop')
    expect(resolveScopeGlyph('scope.object.finding')).toBe('tabler:alert-hexagon')
    expect(resolveScopeGlyph('scope.module.response')).toBe('tabler:first-aid-kit')
  })

  it('passes through existing Iconify and local icon identifiers', () => {
    expect(resolveScopeGlyph('tabler:search')).toBe('tabler:search')
    expect(resolveScopeGlyph('svg-icon:logo')).toBe('svg-icon:logo')
  })

  it('uses only installed Tabler glyphs', () => {
    const installedGlyphs = new Set(Object.keys(tablerCollection.icons))

    expect(Object.values(scopeGlyphMap).every((icon) => icon.startsWith('tabler:'))).toBe(true)
    expect(
      Object.values(scopeGlyphMap).filter(
        (icon) => !installedGlyphs.has(icon.replace('tabler:', ''))
      )
    ).toEqual([])
  })
})
