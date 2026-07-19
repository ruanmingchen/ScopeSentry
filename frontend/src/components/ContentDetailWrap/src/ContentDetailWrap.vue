<script setup lang="ts">
import { ElCard } from 'element-plus'
import { propTypes } from '@/utils/propTypes'
import { useDesign } from '@/hooks/web/useDesign'

const { getPrefixCls } = useDesign()

const prefixCls = getPrefixCls('content-detail-wrap')

defineProps({
  title: propTypes.string.def(''),
  message: propTypes.string.def('')
})
</script>

<template>
  <div :class="[`${prefixCls}-container`, 'trustgrid-content-detail relative']">
    <ElCard :class="[`${prefixCls}-body`, 'trustgrid-content-detail__body mb-20px']" shadow="never">
      <div :class="[`${prefixCls}-header`, 'trustgrid-content-detail__header']">
        <slot name="header"></slot>
      </div>
      <slot></slot>
    </ElCard>
  </div>
</template>

<style lang="less" scoped>
.trustgrid-content-detail {
  min-width: 0;

  &__body {
    color: var(--tg-text-primary);
    background: var(--tg-surface-bg);
    border-color: var(--tg-border-default);
    border-radius: var(--tg-radius-panel);
  }

  &__header {
    padding-bottom: var(--tg-space-4);
    margin-bottom: var(--tg-space-4);
    border-bottom: 1px solid var(--tg-divider);
  }

  :deep(.tg-technical-content) {
    min-width: 0;
    color: inherit;
    overflow-wrap: anywhere;
  }

  :deep(.tg-technical-content--mono) {
    font-family: var(--tg-font-mono);
    font-variant-numeric: tabular-nums;
  }

  :deep(.tg-technical-content--ellipsis) {
    display: block;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}
</style>
