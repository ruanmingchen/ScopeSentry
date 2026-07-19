<script setup lang="ts">
import { computed, unref } from 'vue'
import { useAppStore } from '@/store/modules/app'
import { propTypes } from '@/utils/propTypes'
import { useDesign } from '@/hooks/web/useDesign'
import { useI18n } from '@/hooks/web/useI18n'
import { ElTooltip } from 'element-plus'

const { getPrefixCls } = useDesign()

const prefixCls = getPrefixCls('collapse')

const { t } = useI18n()

defineProps({
  color: propTypes.string.def('')
})

const appStore = useAppStore()

const collapse = computed(() => appStore.getCollapse)

const collapseLabel = computed(() => (unref(collapse) ? t('common.expand') : t('common.shrink')))

const toggleCollapse = () => {
  const collapsed = unref(collapse)
  appStore.setCollapse(!collapsed)
}
</script>

<template>
  <ElTooltip :content="collapseLabel" placement="bottom">
    <span
      :class="prefixCls"
      role="button"
      tabindex="0"
      :aria-label="collapseLabel"
      @click="toggleCollapse"
      @keydown.enter.prevent="toggleCollapse"
      @keydown.space.prevent="toggleCollapse"
    >
      <Icon
        :size="18"
        :icon="collapse ? 'scope.navigation.sidebar-expand' : 'scope.navigation.sidebar-collapse'"
        :color="color"
        class="cursor-pointer"
      />
    </span>
  </ElTooltip>
</template>
