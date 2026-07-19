<script setup lang="ts">
import { computed } from 'vue'
import { ElDatePicker } from 'element-plus'

import { normalizeTrafficTimeRange } from '../utils/timeWindow'
import type { TrafficTimeRange } from '../utils/timeWindow'

const props = defineProps<{
  modelValue: TrafficTimeRange
}>()

const emit = defineEmits<{
  (event: 'update:modelValue', value: TrafficTimeRange): void
}>()

const shortcuts = [
  { text: '最近 1 小时', value: () => rangeFromNow(60 * 60 * 1000) },
  { text: '最近 24 小时', value: () => rangeFromNow(24 * 60 * 60 * 1000) },
  { text: '最近 7 天', value: () => rangeFromNow(7 * 24 * 60 * 60 * 1000) }
]

const innerValue = computed<[string, string]>({
  get: (): [string, string] => [props.modelValue[0], props.modelValue[1]],
  set: (value) => emit('update:modelValue', normalizeTrafficTimeRange(value))
})

function rangeFromNow(durationMs: number): Date[] {
  const end = new Date()
  return [new Date(end.getTime() - durationMs), end]
}

const disabledDate = (date: Date): boolean => date.getTime() > Date.now()
</script>

<template>
  <ElDatePicker
    v-model="innerValue"
    class="traffic-time-range-picker"
    size="default"
    type="datetimerange"
    format="YYYY-MM-DD HH:mm:ss"
    value-format="YYYY-MM-DD HH:mm:ss"
    range-separator="至"
    start-placeholder="开始时间"
    end-placeholder="结束时间"
    :shortcuts="shortcuts"
    :disabled-date="disabledDate"
    :clearable="false"
  />
</template>

<style lang="less" scoped>
.traffic-time-range-picker {
  width: 100% !important;
  min-height: var(--tg-control-height);
  border-radius: var(--tg-radius-control);

  &:focus-within {
    box-shadow:
      0 0 0 1px var(--tg-brand-primary) inset,
      0 0 0 2px var(--tg-brand-subtle);
  }

  :deep(.el-range-input) {
    color: var(--tg-text-primary);
  }

  :deep(.el-range-separator),
  :deep(.el-input__icon) {
    color: var(--tg-text-tertiary);
  }
}
</style>
