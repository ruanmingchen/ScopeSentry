<script setup lang="ts">
import { InfoFilled } from '@element-plus/icons-vue'
import { ElCard, ElForm, ElIcon } from 'element-plus'

withDefaults(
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
</script>

<template>
  <ElCard class="traffic-query-card" shadow="never">
    <div v-if="hint || $slots.hint" class="traffic-query-hint">
      <slot name="hint">
        <ElIcon v-if="hint"><InfoFilled /></ElIcon>
        <span>{{ hint }}</span>
      </slot>
    </div>
    <ElForm class="traffic-query-form" :model="model" label-position="top" size="small">
      <div class="traffic-query-grid" :class="gridClass">
        <slot name="primary"></slot>
        <div v-if="$slots.actions" class="traffic-query-actions">
          <slot name="actions"></slot>
        </div>
      </div>
      <div
        v-if="$slots.advanced"
        class="traffic-query-advanced-panel"
        :class="
          advancedOpen
            ? 'traffic-query-advanced-panel--expanded'
            : 'traffic-query-advanced-panel--collapsed'
        "
      >
        <div class="traffic-query-grid traffic-query-grid--advanced">
          <slot name="advanced"></slot>
        </div>
      </div>
    </ElForm>
  </ElCard>
</template>
