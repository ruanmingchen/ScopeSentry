import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import Icon from './Icon.vue'

describe('Icon', () => {
  it('resolves a semantic glyph and exposes a supplied accessible name', () => {
    const wrapper = mount(Icon, {
      props: { icon: 'scope.action.refresh', label: '刷新数据', decorative: false }
    })

    const icon = wrapper.get('[role="img"]')
    expect(icon.attributes('aria-label')).toBe('刷新数据')
  })

  it('hides decorative icons from assistive technology', () => {
    const wrapper = mount(Icon, {
      props: { icon: 'scope.module.overview', decorative: true }
    })

    expect(wrapper.get('svg').attributes('aria-hidden')).toBe('true')
  })

  it('keeps local SVG icon rendering intact', () => {
    const wrapper = mount(Icon, {
      props: { icon: 'svg-icon:logo', decorative: true }
    })

    expect(wrapper.get('use').element.getAttributeNS('http://www.w3.org/1999/xlink', 'href')).toBe(
      '#icon-logo'
    )
    expect(wrapper.get('svg').attributes('aria-hidden')).toBe('true')
  })
})
