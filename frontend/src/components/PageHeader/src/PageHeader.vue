<script setup lang="ts">
import { useDesign } from '@/hooks/web/useDesign'

type PageHeaderProps = {
  title: string
  description?: string
  meta?: string
  bordered?: boolean
}

const { getPrefixCls } = useDesign()

const prefixCls = getPrefixCls('page-header')

withDefaults(defineProps<PageHeaderProps>(), {
  description: '',
  meta: '',
  bordered: false
})
</script>

<template>
  <header :class="[prefixCls, { [`${prefixCls}--bordered`]: bordered }]">
    <div v-if="$slots.breadcrumb" :class="`${prefixCls}__breadcrumb`">
      <slot name="breadcrumb"></slot>
    </div>

    <div :class="`${prefixCls}__main`">
      <div :class="`${prefixCls}__content`">
        <h1 :class="`${prefixCls}__title`">{{ title }}</h1>
        <p v-if="description" :class="`${prefixCls}__description`">{{ description }}</p>
        <div v-if="meta" :class="`${prefixCls}__meta`">{{ meta }}</div>
        <div v-if="$slots.default" :class="`${prefixCls}__supporting`">
          <slot></slot>
        </div>
      </div>

      <div v-if="$slots.actions" :class="`${prefixCls}__actions`">
        <slot name="actions"></slot>
      </div>
    </div>
  </header>
</template>

<style lang="less" scoped>
@prefix-cls: ~'@{namespace}-page-header';

.@{prefix-cls} {
  display: flex;
  flex-direction: column;
  gap: var(--tg-space-2);
  width: 100%;
  padding-block-end: var(--tg-space-4);
  color: var(--tg-text-primary);
  background: transparent;
  box-shadow: none;

  &--bordered {
    border-bottom: 1px solid var(--tg-border-default);
  }

  &__breadcrumb {
    min-width: 0;
    color: var(--tg-text-tertiary);
  }

  &__main {
    display: flex;
    flex-wrap: wrap;
    gap: var(--tg-space-4);
    align-items: flex-start;
    justify-content: space-between;
    min-width: 0;
  }

  &__content {
    flex: 1 1 320px;
    min-width: 0;
  }

  &__title {
    margin: 0;
    overflow-wrap: anywhere;
    font-size: 20px;
    font-weight: 700;
    line-height: 28px;
    color: var(--tg-text-primary);
  }

  &__description {
    margin: var(--tg-space-1) 0 0;
    font-size: 14px;
    line-height: 22px;
    color: var(--tg-text-secondary);
  }

  &__meta {
    margin-top: var(--tg-space-1);
    font-size: 12px;
    line-height: 20px;
    color: var(--tg-text-tertiary);
  }

  &__supporting {
    display: flex;
    flex-wrap: wrap;
    gap: var(--tg-space-2);
    align-items: center;
    margin-top: var(--tg-space-2);
  }

  &__actions {
    display: flex;
    flex: 0 1 auto;
    flex-wrap: wrap;
    gap: var(--tg-space-2);
    align-items: center;
    justify-content: flex-end;
    min-width: 0;
    margin-left: auto;
  }
}

@media (width <= 767px) {
  .@{prefix-cls} {
    &__content,
    &__actions {
      flex-basis: 100%;
    }

    &__actions {
      margin-left: 0;
    }
  }
}
</style>
