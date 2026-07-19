<script lang="ts">
export const getViewportLayoutState = (
  width: number,
  layout: LayoutType
): { mobile: boolean; layout: LayoutType; leftMenuMinWidth: string } => {
  const mobile = width < 768

  return {
    mobile,
    layout: mobile ? 'classic' : layout,
    leftMenuMinWidth: mobile ? '0' : '64px'
  }
}
</script>

<script setup lang="ts">
import { provide, computed, watch, onMounted } from 'vue'
import { propTypes } from '@/utils/propTypes'
import { ComponentSize, ElConfigProvider } from 'element-plus'
import { useLocaleStore } from '@/store/modules/locale'
import { useWindowSize } from '@vueuse/core'
import { useAppStore } from '@/store/modules/app'
import { setCssVar } from '@/utils'
import { useDesign } from '@/hooks/web/useDesign'

const { variables } = useDesign()

const appStore = useAppStore()

const props = defineProps({
  size: propTypes.oneOf<ComponentSize>(['default', 'small', 'large']).def('default')
})

provide('configGlobal', props)

// 初始化所有主题色
onMounted(() => {
  appStore.setCssVarTheme()
})

const { width } = useWindowSize()

// 监听窗口变化
watch(
  () => width.value,
  (width: number) => {
    const viewport = getViewportLayoutState(width, appStore.getLayout)

    if (viewport.mobile) {
      !appStore.getMobile ? appStore.setMobile(true) : undefined
      setCssVar('--left-menu-min-width', viewport.leftMenuMinWidth)
      appStore.setCollapse(true)
      appStore.getLayout !== viewport.layout ? appStore.setLayout(viewport.layout) : undefined
    } else {
      appStore.getMobile ? appStore.setMobile(false) : undefined
      setCssVar('--left-menu-min-width', viewport.leftMenuMinWidth)
    }
  },
  {
    immediate: true
  }
)

// 多语言相关
const localeStore = useLocaleStore()

const currentLocale = computed(() => localeStore.currentLocale)
</script>

<template>
  <ElConfigProvider
    :namespace="variables.elNamespace"
    :locale="currentLocale.elLocale"
    :message="{ max: 1 }"
    :size="size"
  >
    <slot></slot>
  </ElConfigProvider>
</template>
