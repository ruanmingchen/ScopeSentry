<script setup lang="ts">
import { computed, unref } from 'vue'
import { ElIcon } from 'element-plus'
import { propTypes } from '@/utils/propTypes'
import { useDesign } from '@/hooks/web/useDesign'
import { Icon as IconifyIcon } from '@iconify/vue'
import { resolveScopeGlyph } from './scopeGlyph'

const { getPrefixCls } = useDesign()

const prefixCls = getPrefixCls('icon')

const props = defineProps({
  // icon name
  icon: propTypes.string,
  // icon color
  color: propTypes.string,
  // icon size
  size: propTypes.number.def(16),
  hoverColor: propTypes.string,
  label: propTypes.string.def(''),
  decorative: propTypes.bool.def(true)
})

const isLocal = computed(() => props.icon.startsWith('svg-icon:'))

const resolvedIcon = computed(() => resolveScopeGlyph(props.icon))

const symbolId = computed(() => {
  return unref(isLocal) ? `#icon-${props.icon.split('svg-icon:')[1]}` : props.icon
})

const getIconifyStyle = computed(() => {
  const { color, size } = props
  return {
    fontSize: `${size}px`,
    color
  }
})
</script>

<template>
  <ElIcon :class="prefixCls" :size="size" :color="color">
    <svg
      v-if="isLocal"
      :aria-hidden="decorative ? 'true' : undefined"
      :role="decorative ? undefined : 'img'"
      :aria-label="decorative ? undefined : label"
    >
      <use :xlink:href="symbolId" />
    </svg>

    <IconifyIcon
      v-else
      :icon="resolvedIcon"
      :style="getIconifyStyle"
      :aria-hidden="decorative ? 'true' : undefined"
      :role="decorative ? undefined : 'img'"
      :aria-label="decorative ? undefined : label"
    />
  </ElIcon>
</template>

<style lang="less" scoped>
@prefix-cls: ~'@{namespace}-icon';

.@{prefix-cls},
.iconify {
  &:hover {
    :deep(svg) {
      // stylelint-disable-next-line
      color: v-bind(hoverColor) !important;
    }
  }
}
</style>
