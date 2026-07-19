import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import { useAppStore } from '@/store/modules/app'
import LayoutRadioPicker from './LayoutRadioPicker.vue'

describe('LayoutRadioPicker', () => {
  beforeEach(() => {
    localStorage.clear()
    setActivePinia(createPinia())
  })

  it('selects the cutMenu layout from its fourth control', async () => {
    const appStore = useAppStore()
    const wrapper = mount(LayoutRadioPicker)

    await wrapper.get('button[aria-label="cutMenu"]').trigger('click')

    expect(appStore.getLayout).toBe('cutMenu')
    expect(wrapper.get('button[aria-label="cutMenu"]').attributes('aria-pressed')).toBe('true')
  })
})
