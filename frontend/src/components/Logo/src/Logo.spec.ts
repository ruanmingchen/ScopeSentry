import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import { useAppStore } from '@/store/modules/app'
import Logo from './Logo.vue'

describe('Logo accessibility', () => {
  beforeEach(() => {
    localStorage.clear()
    setActivePinia(createPinia())
  })

  it('keeps the collapsed home link named without repeating the decorative image', () => {
    const appStore = useAppStore()
    appStore.setLayout('classic')
    appStore.setCollapse(true)

    const wrapper = mount(Logo, {
      global: {
        stubs: {
          RouterLink: {
            props: ['to'],
            template: '<a><slot /></a>'
          }
        }
      }
    })

    expect(wrapper.get('a').attributes('aria-label')).toBe(appStore.getTitle)
    expect(wrapper.get('img').attributes('alt')).toBe('')
  })
})
