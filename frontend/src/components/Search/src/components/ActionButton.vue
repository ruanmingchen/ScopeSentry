<script setup lang="ts">
import { useIcon } from '@/hooks/web/useIcon'
import { propTypes } from '@/utils/propTypes'
import { useI18n } from '@/hooks/web/useI18n'
import { useDesign } from '@/hooks/web/useDesign'

const emit = defineEmits(['search', 'reset', 'expand'])

const { t } = useI18n()
const { getPrefixCls } = useDesign()

const prefixCls = getPrefixCls('search-action')

defineProps({
  showSearch: propTypes.bool.def(true),
  showReset: propTypes.bool.def(true),
  showExpand: propTypes.bool.def(false),
  visible: propTypes.bool.def(true),
  appliedConditionCount: propTypes.number.def(0),
  searchLoading: propTypes.bool.def(false),
  resetLoading: propTypes.bool.def(false)
})

const onSearch = () => {
  emit('search')
}

const onReset = () => {
  emit('reset')
}

const onExpand = () => {
  emit('expand')
}
</script>

<template>
  <div :class="prefixCls">
    <BaseButton
      v-if="showSearch"
      type="primary"
      :loading="searchLoading"
      :icon="useIcon({ icon: 'scope.action.search' })"
      @click="onSearch"
    >
      {{ t('common.query') }}
    </BaseButton>
    <BaseButton
      v-if="showReset"
      :loading="resetLoading"
      plain
      :icon="useIcon({ icon: 'scope.action.refresh' })"
      @click="onReset"
    >
      {{ t('common.reset') }}
    </BaseButton>
    <BaseButton
      v-if="showExpand"
      :icon="useIcon({ icon: visible ? 'scope.action.collapse' : 'scope.action.expand' })"
      :aria-expanded="visible"
      text
      @click="onExpand"
    >
      {{ t(visible ? 'common.shrink' : 'common.expand') }}
      <span
        v-if="appliedConditionCount > 0"
        :class="`${prefixCls}__condition-count`"
        data-testid="search-applied-count"
      >
        {{ appliedConditionCount }}
      </span>
    </BaseButton>
  </div>
</template>

<style lang="less" scoped>
@prefix-cls: ~'@{namespace}-search-action';

.@{prefix-cls} {
  display: inline-flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--tg-space-2);

  :deep(.@{elNamespace}-button) {
    min-height: var(--tg-control-height);
    margin-left: 0;
    border-radius: var(--tg-radius-control);
  }

  :deep(.@{elNamespace}-button:focus-visible) {
    outline: 2px solid var(--tg-brand-primary);
    outline-offset: 2px;
  }
}

.@{prefix-cls}__condition-count {
  display: inline-flex;
  height: 18px;
  min-width: 18px;
  align-items: center;
  justify-content: center;
  padding: 0 var(--tg-space-1);
  margin-left: var(--tg-space-1);
  font-size: 12px;
  line-height: 16px;
  color: var(--tg-text-secondary);
  background: var(--tg-surface-subtle);
  border: 1px solid var(--tg-border-default);
  border-radius: var(--tg-radius-compact);
}
</style>
