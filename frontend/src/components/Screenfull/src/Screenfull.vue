<script setup lang="ts">
import { Icon } from '@/components/Icon'
import { useFullscreen } from '@vueuse/core'
import { propTypes } from '@/utils/propTypes'
import { useDesign } from '@/hooks/web/useDesign'
import { computed, unref } from 'vue'
import { ElTooltip } from 'element-plus'
import { useI18n } from '@/hooks/web/useI18n'

const { getPrefixCls } = useDesign()

const prefixCls = getPrefixCls('screenfull')

const { t } = useI18n()

defineProps({
  color: propTypes.string.def('')
})

const { toggle, isFullscreen } = useFullscreen()

const fullscreenLabel = computed(() => (unref(isFullscreen) ? '退出全屏' : t('common.fullscreen')))

const toggleFullscreen = () => {
  toggle()
}
</script>

<template>
  <ElTooltip :content="fullscreenLabel" placement="bottom">
    <span
      :class="prefixCls"
      role="button"
      tabindex="0"
      :aria-label="fullscreenLabel"
      @click="toggleFullscreen"
      @keydown.enter.prevent="toggleFullscreen"
      @keydown.space.prevent="toggleFullscreen"
    >
      <Icon
        :size="18"
        :icon="isFullscreen ? 'scope.utility.fullscreen-exit' : 'scope.utility.fullscreen-enter'"
        :color="color"
      />
    </span>
  </ElTooltip>
</template>
