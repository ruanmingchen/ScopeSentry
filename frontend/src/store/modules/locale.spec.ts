import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import { useLocaleStore } from './locale'

describe('locale store', () => {
  beforeEach(() => {
    localStorage.clear()
    setActivePinia(createPinia())
  })

  it('provides localized Element Plus close labels', () => {
    const localeStore = useLocaleStore()

    expect(localeStore.currentLocale.elLocale?.el?.drawer?.close).toBe('关闭此对话框')
    expect(localeStore.currentLocale.elLocale?.el?.dialog?.close).toBe('关闭此对话框')

    localeStore.setCurrentLocale({ lang: 'en', name: 'English' })

    expect(localeStore.currentLocale.elLocale?.el?.drawer?.close).toBe('Close this dialog')
    expect(localeStore.currentLocale.elLocale?.el?.dialog?.close).toBe('Close this dialog')
  })
})
