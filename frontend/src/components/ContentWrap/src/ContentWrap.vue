<script setup lang="ts">
import { ElCard } from 'element-plus'
import { PageHeader } from '@/components/PageHeader'
import { propTypes } from '@/utils/propTypes'
import { useDesign } from '@/hooks/web/useDesign'

const { getPrefixCls } = useDesign()

const prefixCls = getPrefixCls('content-wrap')

defineProps({
  title: propTypes.string.def(''),
  message: propTypes.string.def('')
})
</script>

<template>
  <div v-if="title" :class="[prefixCls, `${prefixCls}--page`]">
    <PageHeader :title="title" :description="message">
      <template v-if="$slots.header" #actions>
        <slot name="header"></slot>
      </template>
    </PageHeader>

    <ElCard :class="`${prefixCls}__body`" shadow="never">
      <div>
        <slot></slot>
      </div>
    </ElCard>
  </div>

  <ElCard v-else :class="[prefixCls]" shadow="never">
    <div>
      <slot></slot>
    </div>
  </ElCard>
</template>

<style lang="less" scoped>
@prefix-cls: ~'@{namespace}-content-wrap';

.@{prefix-cls} {
  &--page {
    display: flex;
    flex-direction: column;
  }

  &__body {
    background-color: var(--tg-surface-bg);
    border-color: var(--tg-border-default);
    border-radius: var(--tg-radius-panel);
  }
}
</style>
