<script setup lang="ts">
import { computed } from 'vue'
import { ElDropdown, ElDropdownMenu, ElDropdownItem, ElTooltip, ComponentSize } from 'element-plus'
import { useAppStore } from '@/store/modules/app'
import { useI18n } from '@/hooks/web/useI18n'
import { propTypes } from '@/utils/propTypes'
import { useDesign } from '@/hooks/web/useDesign'

const { getPrefixCls } = useDesign()

const prefixCls = getPrefixCls('size-dropdown')

defineProps({
  color: propTypes.string.def('')
})

const { t } = useI18n()

const sizeLabel = t('common.size')

const appStore = useAppStore()

const sizeMap = computed(() => appStore.sizeMap)

const setCurrentSize = (size: ComponentSize) => {
  appStore.setCurrentSize(size)
}
</script>

<template>
  <ElTooltip :content="sizeLabel" placement="bottom">
    <ElDropdown
      :class="prefixCls"
      trigger="click"
      :aria-label="sizeLabel"
      @command="setCurrentSize"
    >
      <Icon :size="18" icon="scope.utility.density" :color="color" class="cursor-pointer" />
      <template #dropdown>
        <ElDropdownMenu>
          <ElDropdownItem v-for="item in sizeMap" :key="item" :command="item">
            {{ t(`size.${item}`) }}
          </ElDropdownItem>
        </ElDropdownMenu>
      </template>
    </ElDropdown>
  </ElTooltip>
</template>
