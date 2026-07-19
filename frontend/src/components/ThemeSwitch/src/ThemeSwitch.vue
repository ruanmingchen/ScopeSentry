<script setup lang="ts">
import { computed } from 'vue'
import { useAppStore } from '@/store/modules/app'
import { ElSwitch, ElTooltip } from 'element-plus'
import { useIcon } from '@/hooks/web/useIcon'
import { useDesign } from '@/hooks/web/useDesign'
import { getCssVar } from '@/utils'
import { useI18n } from '@/hooks/web/useI18n'

const { getPrefixCls } = useDesign()

const prefixCls = getPrefixCls('theme-switch')

const { t } = useI18n()

const themeLabel = t('setting.theme')

const Sun = useIcon({ icon: 'scope.utility.theme-light' })

const CrescentMoon = useIcon({ icon: 'scope.utility.theme-dark' })

const appStore = useAppStore()

// 初始化获取是否是暗黑主题
const isDark = computed({
  get() {
    return appStore.getIsDark
  },
  set(val: boolean) {
    appStore.setIsDark(val)
    const color = getCssVar('--el-bg-color')
    appStore.setMenuTheme(color)
    appStore.setHeaderTheme(color)
  }
})

// 设置switch的背景颜色
const blackColor = 'var(--el-color-black)'
</script>

<template>
  <ElTooltip :content="themeLabel" placement="bottom">
    <ElSwitch
      :class="prefixCls"
      v-model="isDark"
      inline-prompt
      :aria-label="themeLabel"
      :border-color="blackColor"
      :inactive-color="blackColor"
      :active-color="blackColor"
      :active-icon="Sun"
      :inactive-icon="CrescentMoon"
    />
  </ElTooltip>
</template>

<style lang="less" scoped>
:deep(.el-switch__core .el-switch__inner .is-icon) {
  overflow: visible;
}
</style>
