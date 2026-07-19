import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import LocaleDropdown from './LocaleDropdown.vue'
import SizeDropdown from '@/components/SizeDropdown/src/SizeDropdown.vue'
import { Icon } from '@/components/Icon'

const mountDropdown = (component: typeof LocaleDropdown | typeof SizeDropdown) =>
  mount(component, {
    global: {
      components: { Icon }
    }
  })

describe('header dropdown accessibility', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('puts the locale accessible name on the focusable trigger button', () => {
    const wrapper = mountDropdown(LocaleDropdown)

    expect(wrapper.get('button[aria-label="setting.localeIcon"]')).toBeTruthy()
  })

  it('puts the density accessible name on the focusable trigger button', () => {
    const wrapper = mountDropdown(SizeDropdown)

    expect(wrapper.get('button[aria-label="common.size"]')).toBeTruthy()
  })
})
