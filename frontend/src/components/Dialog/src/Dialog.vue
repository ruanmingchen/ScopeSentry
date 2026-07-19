<script setup lang="ts">
import { ElDialog, ElScrollbar, ElTooltip } from 'element-plus'
import { propTypes } from '@/utils/propTypes'
import { computed, useAttrs, ref, unref, useSlots, watch, nextTick } from 'vue'
import { isNumber } from '@/utils/is'
import { useI18n } from '@/hooks/web/useI18n'
import { Icon } from '@/components/Icon'

const slots = useSlots()
const { t } = useI18n()

const props = defineProps({
  modelValue: propTypes.bool.def(false),
  title: propTypes.string.def('Dialog'),
  fullscreen: propTypes.bool.def(false),
  maxHeight: propTypes.oneOfType([String, Number]).def('600px')
})

const getBindValue = computed(() => {
  const delArr: string[] = ['fullscreen', 'title', 'maxHeight']
  const attrs = useAttrs()
  const obj = { ...attrs, ...props }
  for (const key in obj) {
    if (delArr.indexOf(key) !== -1) {
      delete obj[key]
    }
  }
  return obj
})

const isFullscreen = ref(false)

const fullscreenLabel = computed(() => (unref(isFullscreen) ? '退出全屏' : t('common.fullscreen')))

const closeLabel = computed(() => t('common.off'))

const toggleFull = () => {
  isFullscreen.value = !unref(isFullscreen)
}

const openingTrigger = ref<HTMLElement | null>(null)

const restoreOpeningTrigger = async () => {
  const trigger = openingTrigger.value
  openingTrigger.value = null
  await nextTick()
  if (trigger?.isConnected) {
    trigger.focus({ preventScroll: true })
  }
}

watch(
  () => props.modelValue,
  (visible, wasVisible) => {
    if (visible && !wasVisible) {
      openingTrigger.value =
        document.activeElement instanceof HTMLElement ? document.activeElement : null
    } else if (!visible && wasVisible) {
      void restoreOpeningTrigger()
    }
  }
)

const dialogHeight = ref(isNumber(props.maxHeight) ? `${props.maxHeight}px` : props.maxHeight)

const dialogBodyMaxHeight = computed(() =>
  slots.footer
    ? 'calc(100dvh - var(--top-tool-height) - var(--tg-control-height) - var(--tg-space-6) - var(--tg-space-8))'
    : 'calc(100dvh - var(--top-tool-height) - var(--tg-space-8))'
)

watch(
  () => isFullscreen.value,
  async (val: boolean) => {
    await nextTick()
    if (val) {
      dialogHeight.value = '100%'
    } else {
      dialogHeight.value = isNumber(props.maxHeight) ? `${props.maxHeight}px` : props.maxHeight
    }
  },
  {
    immediate: true
  }
)

const dialogStyle = computed(() => {
  return {
    height: unref(dialogHeight),
    maxHeight: unref(isFullscreen) ? '100%' : unref(dialogBodyMaxHeight)
  }
})
</script>

<template>
  <ElDialog
    v-bind="getBindValue"
    :fullscreen="isFullscreen"
    destroy-on-close
    lock-scroll
    draggable
    top="0"
    :close-on-click-modal="false"
    :show-close="false"
    class="tg-dialog"
  >
    <template #header="{ close, titleId, titleClass }">
      <div class="tg-dialog__header-content">
        <div :id="titleId" :class="[titleClass, 'tg-dialog__title']">
          <slot name="title">
            {{ title }}
          </slot>
        </div>
        <div class="tg-dialog__header-actions">
          <ElTooltip v-if="fullscreen" :content="fullscreenLabel" placement="bottom">
            <button
              class="tg-dialog__icon-button"
              type="button"
              :aria-label="fullscreenLabel"
              @click="toggleFull"
            >
              <Icon
                :icon="
                  isFullscreen ? 'scope.utility.fullscreen-exit' : 'scope.utility.fullscreen-enter'
                "
                :size="18"
              />
            </button>
          </ElTooltip>
          <ElTooltip :content="closeLabel" placement="bottom">
            <button
              class="tg-dialog__icon-button"
              type="button"
              :aria-label="closeLabel"
              @click="close"
            >
              <Icon icon="scope.action.close" :size="18" />
            </button>
          </ElTooltip>
        </div>
      </div>
    </template>

    <ElScrollbar class="tg-dialog__scrollbar" :style="dialogStyle">
      <slot></slot>
    </ElScrollbar>

    <template v-if="slots.footer" #footer>
      <slot name="footer"></slot>
    </template>
  </ElDialog>
</template>

<style lang="less">
.@{elNamespace}-overlay-dialog {
  display: flex;
  justify-content: center;
  align-items: center;
}

.@{elNamespace}-dialog {
  margin: 0 !important;

  &.tg-dialog {
    display: flex;
    flex-direction: column;
    max-width: calc(100vw - var(--tg-space-8));
    max-height: calc(100dvh - var(--tg-space-8));
    overflow: hidden;
    background: var(--tg-surface-raised);
    border: 1px solid var(--tg-border-default);
    border-radius: var(--tg-radius-panel);
    box-shadow: var(--el-box-shadow-dark);
    transition:
      transform var(--tg-motion-overlay) ease,
      opacity var(--tg-motion-overlay) ease;

    &.is-fullscreen {
      max-width: none;
      max-height: none;
      border: 0;
      border-radius: 0;
    }
  }

  &__header {
    flex: 0 0 var(--top-tool-height);
    height: var(--top-tool-height);
    padding: 0;
    margin-right: 0 !important;
    border-bottom: 1px solid var(--tg-divider);
  }

  &__body {
    flex: 1 1 auto;
    min-height: 0;
    padding: var(--tg-space-4) !important;
    overflow: hidden;
  }

  &__footer {
    flex: 0 0 auto;
    min-height: calc(var(--tg-control-height) + var(--tg-space-6));
    padding: var(--tg-space-3) var(--tg-space-4);
    border-top: 1px solid var(--tg-divider);
  }

  &__headerbtn {
    top: 0;
  }
}

.tg-dialog {
  &__header-content {
    display: flex;
    align-items: center;
    justify-content: space-between;
    height: 100%;
    padding: 0 var(--tg-space-4);
  }

  &__title {
    min-width: 0;
    overflow: hidden;
    font-size: 16px;
    font-weight: 600;
    line-height: 24px;
    color: var(--tg-text-primary);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  &__header-actions {
    display: flex;
    flex: 0 0 auto;
    align-items: center;
    gap: var(--tg-space-1);
    margin-left: var(--tg-space-3);
  }

  &__icon-button {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: var(--tg-control-height);
    height: var(--tg-control-height);
    padding: 0;
    color: var(--tg-text-secondary);
    cursor: pointer;
    background: transparent;
    border: 0;
    border-radius: var(--tg-radius-control);
    transition:
      color var(--tg-motion-fast) ease,
      background-color var(--tg-motion-fast) ease;

    &:hover {
      color: var(--tg-brand-primary);
      background: var(--tg-brand-subtle);
    }

    &:focus-visible {
      outline: 2px solid var(--tg-brand-primary);
      outline-offset: 1px;
    }
  }

  &__scrollbar {
    max-width: 100%;
  }
}

@media (width <= 767px) {
  .@{elNamespace}-dialog.tg-dialog:not(.is-fullscreen) {
    width: calc(100vw - var(--tg-space-4)) !important;
    max-width: calc(100vw - var(--tg-space-4));
    max-height: calc(100dvh - var(--tg-space-4));
  }
}
</style>
