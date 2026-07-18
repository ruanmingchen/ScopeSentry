<script setup lang="ts">
import { computed } from 'vue'
import { ElTag } from 'element-plus'

import type { ControlResult } from '@/api/traffic/types/control'
import { applyStatusView } from '../utils/control'

const props = defineProps<{
  result: ControlResult
}>()

const view = computed(() => applyStatusView(props.result.applyStatus))
</script>

<template>
  <div class="traffic-apply-status">
    <ElTag :type="view.type">{{ view.label }}</ElTag>
    <span>{{ result.desiredStatus }} → {{ result.appliedStatus }}</span>
    <span v-if="result.message">{{ result.message }}</span>
    <code>{{ result.requestId }}</code>
  </div>
</template>

<style scoped lang="less">
.traffic-apply-status {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  font-size: 12px;
}
</style>
