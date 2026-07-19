import { FormSchema, ComponentNameEnum, CheckboxGroupComponentProps } from '../types'
import { ElCheckbox, ElCheckboxButton } from 'element-plus'
import { defineComponent } from 'vue'

export const useRenderCheckbox = () => {
  const renderCheckboxOptions = (item: FormSchema) => {
    // 如果有别名，就取别名
    const componentProps = item?.componentProps as CheckboxGroupComponentProps
    const valueAlias = componentProps?.props?.value || 'value'
    const labelAlias = componentProps?.props?.label || 'label'
    const disabledAlias = componentProps?.props?.disabled || 'disabled'
    const disabledReasonAlias = componentProps?.props?.disabledReason || 'disabledReason'
    const Com = (
      item.component === ComponentNameEnum.CHECKBOX_GROUP ? ElCheckbox : ElCheckboxButton
    ) as ReturnType<typeof defineComponent>
    return componentProps?.options?.map((option) => {
      const { value, ...other } = option
      const disabledReason = option[disabledReasonAlias] as string | undefined
      delete other[disabledReasonAlias]
      delete other.disabledReason
      return (
        <Com
          {...other}
          disabled={option[disabledAlias || 'disabled']}
          label={option[valueAlias || 'value']}
        >
          <span class="tg-form-option__label">{option[labelAlias || 'label']}</span>
          {disabledReason ? (
            <span class="tg-form-option__disabled-reason">{disabledReason}</span>
          ) : undefined}
        </Com>
      )
    })
  }

  return {
    renderCheckboxOptions
  }
}
