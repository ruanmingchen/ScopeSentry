<script setup lang="ts">
import { ElDropdown, ElDropdownMenu, ElDropdownItem } from 'element-plus'
import { PropType, ref } from 'vue'
import { useI18n } from '@/hooks/web/useI18n'
import { useDesign } from '@/hooks/web/useDesign'
import { Icon } from '@/components/Icon'
import type { RouteLocationNormalizedLoaded } from 'vue-router'
import { ContextMenuSchema } from './types'
const { getPrefixCls } = useDesign()

const prefixCls = getPrefixCls('context-menu')

const { t } = useI18n()

const emit = defineEmits(['visibleChange'])

const props = defineProps({
  schema: {
    type: Array as PropType<ContextMenuSchema[]>,
    default: () => []
  },
  trigger: {
    type: String as PropType<'click' | 'hover' | 'focus' | 'contextmenu'>,
    default: 'contextmenu'
  },
  tagItem: {
    type: Object as PropType<RouteLocationNormalizedLoaded>,
    default: () => ({})
  },
  id: {
    type: String,
    default: ''
  }
})

const command = (item: ContextMenuSchema) => {
  item.command && item.command(item)
}

const visibleChange = (visible: boolean) => {
  emit('visibleChange', visible, props.tagItem, props.id)
}

const elDropdownMenuRef = ref<ComponentRef<typeof ElDropdown>>()

defineExpose({
  elDropdownMenuRef,
  tagItem: props.tagItem,
  id: props.id
})
</script>

<template>
  <ElDropdown
    ref="elDropdownMenuRef"
    :class="prefixCls"
    :trigger="trigger"
    placement="bottom-start"
    @command="command"
    @visible-change="visibleChange"
    popper-class="v-context-menu-popper"
  >
    <slot></slot>
    <template #dropdown>
      <ElDropdownMenu>
        <ElDropdownItem
          v-for="(item, index) in schema"
          :key="`dropdown${index}`"
          :divided="item.divided"
          :disabled="item.disabled"
          :command="item"
        >
          <Icon :icon="item.icon" />
          <span class="v-context-menu__label">{{ t(item.label) }}</span>
        </ElDropdownItem>
      </ElDropdownMenu>
    </template>
  </ElDropdown>
</template>

<style scoped lang="less">
:global(.v-context-menu-popper) {
  padding: var(--tg-space-1) !important;
  overflow: hidden;
  background: var(--tg-surface-raised) !important;
  border: 1px solid var(--tg-border-default) !important;
  border-radius: var(--tg-radius-panel) !important;
  box-shadow: var(--el-box-shadow-light);
  transition:
    opacity var(--tg-motion-fast) ease,
    transform var(--tg-motion-fast) ease;
}

:global(.v-context-menu-popper .el-dropdown-menu) {
  padding: 0;
  background: transparent;
}

:global(.v-context-menu-popper .el-dropdown-menu__item) {
  min-height: var(--tg-control-height);
  padding: 0 var(--tg-space-2);
  color: var(--tg-text-primary);
  border-radius: var(--tg-radius-compact);
  transition:
    color var(--tg-motion-fast) ease,
    background-color var(--tg-motion-fast) ease;
}

:global(.v-context-menu-popper .el-dropdown-menu__item:not(.is-disabled):focus),
:global(.v-context-menu-popper .el-dropdown-menu__item:not(.is-disabled):hover) {
  color: var(--tg-brand-primary);
  background: var(--tg-brand-subtle);
}

.v-context-menu__label {
  margin-left: var(--tg-space-2);
  white-space: nowrap;
}
</style>
