import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import ThemeSwitch from './ThemeSwitch.vue'

describe('ThemeSwitch accessibility', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('labels the focusable switch control', () => {
    const wrapper = mount(ThemeSwitch)

    expect(wrapper.get('input[role="switch"]').attributes('aria-label')).toBe('setting.theme')
  })
})
