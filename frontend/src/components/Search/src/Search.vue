<script setup lang="tsx">
import { Form, FormSchema, FormSetProps } from '@/components/Form'
import { PropType, computed, unref, ref, watch, onMounted } from 'vue'
import { propTypes } from '@/utils/propTypes'
import { useForm } from '@/hooks/web/useForm'
import { useDesign } from '@/hooks/web/useDesign'
import { useI18n } from '@/hooks/web/useI18n'
import { findIndex } from '@/utils'
import { cloneDeep, get, set } from 'lodash-es'
import { initModel } from '@/components/Form/src/helper'
import ActionButton from './components/ActionButton.vue'
import { SearchProps } from './types'
import { FormItemProp } from 'element-plus'
import { isEmpty, isObject, isEmptyVal } from '@/utils/is'

const props = defineProps({
  // 生成Form的布局结构数组
  schema: {
    type: Array as PropType<FormSchema[]>,
    default: () => []
  },
  // 是否需要栅格布局
  isCol: propTypes.bool.def(false),
  // 表单label宽度
  labelWidth: propTypes.oneOfType([String, Number]).def('auto'),
  // 操作按钮风格位置
  layout: propTypes.string.validate((v: string) => ['inline', 'bottom'].includes(v)).def('inline'),
  // 底部按钮的对齐方式
  buttonPosition: propTypes.string
    .validate((v: string) => ['left', 'center', 'right'].includes(v))
    .def('center'),
  showSearch: propTypes.bool.def(true),
  showReset: propTypes.bool.def(true),
  // 是否显示伸缩
  showExpand: propTypes.bool.def(false),
  // 伸缩的界限字段
  expandField: propTypes.string.def(''),
  inline: propTypes.bool.def(true),
  // 是否去除空值项
  removeNoValueItem: propTypes.bool.def(true),
  model: {
    type: Object as PropType<Recordable>,
    default: () => ({})
  },
  searchLoading: propTypes.bool.def(false),
  resetLoading: propTypes.bool.def(false)
})

const emit = defineEmits(['search', 'reset', 'register', 'validate'])

const { getPrefixCls } = useDesign()
const { t } = useI18n()

const prefixCls = getPrefixCls('search')
const visible = ref(true)
const appliedConditionCount = ref(0)

// 表单数据
const formModel = ref<Recordable>(props.model)

const newSchema = computed(() => {
  const propsComputed = unref(getProps)
  let schema: FormSchema[] = cloneDeep(propsComputed.schema)
  if (propsComputed.showExpand && propsComputed.expandField && !unref(visible)) {
    const index = findIndex(schema, (v: FormSchema) => v.field === propsComputed.expandField)
    schema.map((v, i) => {
      if (i >= index) {
        v.hidden = true
      } else {
        v.hidden = false
      }
      return v
    })
  }
  if (propsComputed.layout === 'inline') {
    schema = schema.concat([
      {
        field: 'action',
        formItemProps: {
          labelWidth: '0px',
          slots: {
            default: () => {
              return (
                <div>
                  <ActionButton
                    showSearch={propsComputed.showSearch}
                    showReset={propsComputed.showReset}
                    showExpand={propsComputed.showExpand}
                    searchLoading={propsComputed.searchLoading}
                    resetLoading={propsComputed.resetLoading}
                    visible={visible.value}
                    appliedConditionCount={appliedConditionCount.value}
                    onExpand={setVisible}
                    onReset={reset}
                    onSearch={search}
                  />
                </div>
              )
            },
            label: () => {
              return <span>&nbsp;</span>
            }
          }
        }
      }
    ])
  }
  return schema
})

const { formRegister, formMethods } = useForm()
const { getElFormExpose, getFormData, getFormExpose } = formMethods

// useSearch传入的props
const outsideProps = ref<SearchProps>({})

const mergeProps = ref<SearchProps>({})

const getProps = computed(() => {
  const propsObj = { ...props }
  Object.assign(propsObj, unref(mergeProps))
  return propsObj
})

const setProps = (props: SearchProps = {}) => {
  mergeProps.value = Object.assign(unref(mergeProps), props)
  // @ts-ignore
  outsideProps.value = props
}

const schemaRef = ref<FormSchema[]>([])

// 监听表单结构化数组，重新生成formModel
watch(
  () => unref(newSchema),
  async (schema = []) => {
    formModel.value = initModel(schema, unref(formModel))
    schemaRef.value = schema
  },
  {
    immediate: true,
    deep: true
  }
)

const filterModel = async () => {
  const model = await getFormData()
  if (unref(getProps).removeNoValueItem) {
    // 使用reduce过滤空值，并返回一个新对象
    return Object.keys(model).reduce((prev, next) => {
      const value = model[next]
      if (!isEmptyVal(value)) {
        if (isObject(value)) {
          if (Object.keys(value).length > 0) {
            prev[next] = value
          }
        } else {
          prev[next] = value
        }
      }
      return prev
    }, {})
  }
  return model
}

const hasAppliedValue = (value: unknown) => {
  if (isEmptyVal(value)) return false
  if (isEmpty(value)) return false
  if (isObject(value)) return Object.keys(value).length > 0
  return true
}

const getAdvancedConditionCount = (model: Recordable) => {
  const propsComputed = unref(getProps)
  if (!propsComputed.showExpand || !propsComputed.expandField) return 0

  const index = findIndex(
    propsComputed.schema || [],
    (item: FormSchema) => item.field === propsComputed.expandField
  )
  if (index < 0) return 0

  return (propsComputed.schema || [])
    .slice(index)
    .filter(
      (item) =>
        !item.remove && item.component !== 'Divider' && hasAppliedValue(get(model, item.field))
    ).length
}

const updateAppliedConditionCount = (model: Recordable) => {
  appliedConditionCount.value = getAdvancedConditionCount(model)
}

const search = async () => {
  const elFormExpose = await getElFormExpose()
  await elFormExpose?.validate(async (isValid) => {
    if (isValid) {
      const model = await filterModel()
      updateAppliedConditionCount(model)
      emit('search', model)
    }
  })
}

const reset = async () => {
  const elFormExpose = await getElFormExpose()
  elFormExpose?.resetFields()
  const model = await filterModel()
  updateAppliedConditionCount(model)
  emit('reset', model)
}

const bottomButtonStyle = computed(() => {
  return {
    textAlign: unref(getProps).buttonPosition as unknown as 'left' | 'center' | 'right'
  }
})

const setVisible = async () => {
  const model = await getFormData()
  updateAppliedConditionCount(model)
  visible.value = !unref(visible)
}

const setSchema = (schemaProps: FormSetProps[]) => {
  const { schema } = unref(getProps)
  for (const v of schema) {
    for (const item of schemaProps) {
      if (v.field === item.field) {
        set(v, item.path, item.value)
      }
    }
  }
}

// 对表单赋值
const setValues = async (data: Recordable = {}) => {
  formModel.value = Object.assign(props.model, unref(formModel), data)
  const formExpose = await getFormExpose()
  formExpose?.setValues(data)
}

const delSchema = (field: string) => {
  const { schema } = unref(getProps)

  const index = findIndex(schema, (v: FormSchema) => v.field === field)
  if (index > -1) {
    schema.splice(index, 1)
  }
}

const addSchema = (formSchema: FormSchema, index?: number) => {
  const { schema } = unref(getProps)
  if (index !== void 0) {
    schema.splice(index, 0, formSchema)
    return
  }
  schema.push(formSchema)
}

const defaultExpose = {
  getElFormExpose,
  setProps,
  setSchema,
  setValues,
  delSchema,
  addSchema
}

onMounted(() => {
  updateAppliedConditionCount(unref(formModel))
  emit('register', defaultExpose)
})

defineExpose(defaultExpose)

const onFormValidate = (prop: FormItemProp, isValid: boolean, message: string) => {
  emit('validate', prop, isValid, message)
}
</script>

<template>
  <div
    :class="prefixCls"
    role="search"
    :aria-label="t('common.query')"
    data-testid="trustgrid-search"
  >
    <Form
      :model="formModel"
      :is-custom="false"
      :label-width="getProps.labelWidth"
      hide-required-asterisk
      :inline="getProps.inline"
      :is-col="getProps.isCol"
      :schema="schemaRef"
      size="default"
      @register="formRegister"
      @validate="onFormValidate"
    />
    <template v-if="layout === 'bottom'">
      <div :class="`${prefixCls}__bottom-actions`" :style="bottomButtonStyle">
        <ActionButton
          :show-reset="getProps.showReset"
          :show-search="getProps.showSearch"
          :show-expand="getProps.showExpand"
          :search-loading="getProps.searchLoading"
          :reset-loading="getProps.resetLoading"
          :visible="visible"
          :applied-condition-count="appliedConditionCount"
          @expand="setVisible"
          @reset="reset"
          @search="search"
        />
      </div>
    </template>
  </div>
</template>

<style lang="less" scoped>
@prefix-cls: ~'@{namespace}-search';

.@{prefix-cls} {
  padding: var(--tg-space-3);
  background: var(--tg-surface-bg);
  border: 1px solid var(--tg-border-default);
  border-radius: var(--tg-radius-panel);

  :deep(.@{elNamespace}-form-item) {
    margin-right: var(--tg-space-3);
    margin-bottom: var(--tg-space-3);
  }

  :deep(.@{elNamespace}-form-item__label) {
    font-size: 13px;
    font-weight: 600;
    color: var(--tg-text-secondary);
  }

  :deep(.@{elNamespace}-input__wrapper),
  :deep(.@{elNamespace}-select__wrapper),
  :deep(.@{elNamespace}-date-editor.@{elNamespace}-input__wrapper),
  :deep(.@{elNamespace}-button) {
    min-height: var(--tg-control-height);
    border-radius: var(--tg-radius-control);
  }

  :deep(.@{elNamespace}-input__wrapper:focus-within),
  :deep(.@{elNamespace}-select__wrapper:focus-within),
  :deep(.@{elNamespace}-date-editor.@{elNamespace}-input__wrapper:focus-within) {
    box-shadow:
      0 0 0 1px var(--tg-brand-primary) inset,
      0 0 0 2px var(--tg-brand-subtle);
  }

  :deep(.@{elNamespace}-button:focus-visible) {
    outline: 2px solid var(--tg-brand-primary);
    outline-offset: 2px;
  }
}

.@{prefix-cls}__bottom-actions {
  padding-top: var(--tg-space-1);
  border-top: 1px solid var(--tg-divider);
}
</style>
