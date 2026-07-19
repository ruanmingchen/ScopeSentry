import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'

const css = readFileSync(resolve(__dirname, 'trustgrid.tokens.css'), 'utf8')

describe('TrustGrid tokens', () => {
  it('defines the approved light and dark foundations', () => {
    expect(css).toContain('--tg-shell-bg: #132238')
    expect(css).toContain('--tg-canvas-bg: #f4f7fa')
    expect(css).toContain('--tg-brand-primary: #246bce')
    expect(css).toContain('--tg-radius-control: 6px')
    expect(css).toContain('--tg-density-table-row: 40px')
    expect(css).toContain('.dark {')
    expect(css).toContain('--tg-shell-bg: #0b1422')
    expect(css).toContain('--tg-surface-bg: #152232')
  })
})
