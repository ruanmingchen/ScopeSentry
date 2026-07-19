<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ElButton, ElForm } from 'element-plus'
import { Icon } from '@/components/Icon'
import { useI18n } from '@/hooks/web/useI18n'

const props = withDefaults(
  defineProps<{
    model: Record<string, unknown>
    hint?: string
    gridClass?: string
    advancedOpen?: boolean
  }>(),
  {
    hint: '',
    gridClass: 'traffic-query-grid--primary',
    advancedOpen: false
  }
)

const { t } = useI18n()
const advancedVisible = ref(props.advancedOpen)

watch(
  () => props.advancedOpen,
  (open) => {
    advancedVisible.value = open
  }
)

const hasAppliedValue = (value: unknown): boolean => {
  if (value === '' || value === null || value === undefined) return false
  if (Array.isArray(value)) return value.length > 0
  if (typeof value === 'object') return Object.keys(value).length > 0
  return true
}

const appliedConditionCount = computed(
  () => Object.values(props.model).filter(hasAppliedValue).length
)

const toggleAdvanced = () => {
  advancedVisible.value = !advancedVisible.value
}
</script>

<template>
  <section
    class="traffic-query-card"
    role="search"
    :aria-label="hint || t('common.query')"
    data-testid="traffic-query-bar"
  >
    <div v-if="hint || $slots.hint" class="traffic-query-hint">
      <slot name="hint">
        <Icon v-if="hint" icon="scope.utility.info" :size="16" />
        <span>{{ hint }}</span>
      </slot>
    </div>
    <ElForm class="traffic-query-form" :model="model" label-position="top" size="default">
      <div class="traffic-query-grid" :class="gridClass">
        <slot name="primary"></slot>
        <div v-if="$slots.actions || $slots.advanced" class="traffic-query-actions">
          <slot name="actions"></slot>
          <ElButton
            v-if="$slots.advanced"
            text
            :aria-expanded="advancedVisible"
            data-testid="traffic-query-toggle"
            @click="toggleAdvanced"
          >
            <Icon
              :icon="advancedVisible ? 'scope.action.collapse' : 'scope.action.expand'"
              :size="16"
            />
            {{ t(advancedVisible ? 'common.shrink' : 'common.expand') }}
            <span
              v-if="appliedConditionCount > 0"
              class="traffic-query-condition-count"
              data-testid="traffic-applied-count"
            >
              {{ appliedConditionCount }}
            </span>
          </ElButton>
        </div>
      </div>
      <div
        v-if="$slots.advanced"
        v-show="advancedVisible"
        class="traffic-query-advanced-panel"
        :class="
          advancedVisible
            ? 'traffic-query-advanced-panel--expanded'
            : 'traffic-query-advanced-panel--collapsed'
        "
      >
        <div class="traffic-query-grid traffic-query-grid--advanced">
          <slot name="advanced"></slot>
        </div>
      </div>
    </ElForm>
  </section>
</template>

<style lang="less" scoped>
.traffic-query-card {
  padding: var(--tg-space-3);
  margin-bottom: var(--tg-space-4);
  background: var(--tg-surface-bg);
  border: 1px solid var(--tg-border-default);
  border-radius: var(--tg-radius-panel);
}

.traffic-query-hint {
  display: flex;
  align-items: flex-start;
  gap: var(--tg-space-2);
  margin-bottom: var(--tg-space-3);
  font-size: 13px;
  line-height: 20px;
  color: var(--tg-text-secondary);
}

.traffic-query-grid {
  gap: var(--tg-space-3);
}

.traffic-query-form {
  :deep(.el-form-item) {
    margin-bottom: 0;
  }

  :deep(.el-form-item__label) {
    height: auto;
    padding-bottom: var(--tg-space-1);
    font-size: 13px;
    font-weight: 600;
    line-height: 20px;
    color: var(--tg-text-secondary);
  }

  :deep(.el-input__wrapper),
  :deep(.el-select__wrapper),
  :deep(.el-date-editor.el-input__wrapper),
  :deep(.el-button) {
    min-height: var(--tg-control-height);
    border-radius: var(--tg-radius-control);
  }

  :deep(.el-input__wrapper:focus-within),
  :deep(.el-select__wrapper:focus-within),
  :deep(.el-date-editor.el-input__wrapper:focus-within) {
    box-shadow:
      0 0 0 1px var(--tg-brand-primary) inset,
      0 0 0 2px var(--tg-brand-subtle);
  }

  :deep(.el-button:focus-visible) {
    outline: 2px solid var(--tg-brand-primary);
    outline-offset: 2px;
  }
}

.traffic-query-actions {
  gap: var(--tg-space-2);
  padding-bottom: 0;
}

.traffic-query-advanced-panel--expanded {
  padding-top: var(--tg-space-3);
  margin-top: var(--tg-space-3);
  border-top-color: var(--tg-divider);
}

.traffic-query-condition-count {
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

@media (width <= 767px) {
  .traffic-query-grid {
    grid-template-columns: 1fr;
  }

  .traffic-query-grid > *,
  .traffic-query-actions {
    grid-column: 1;
  }

  .traffic-query-actions {
    justify-content: flex-start;
  }
}
</style>
