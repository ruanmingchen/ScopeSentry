import { ElOption, ElOptionGroup } from 'element-plus'
import { FormSchema, SelectComponentProps, SelectOption } from '../types'

export const useRenderSelect = () => {
  // 渲染 select options
  const renderSelectOptions = (item: FormSchema) => {
    const componentsProps = item?.componentProps as SelectComponentProps
    const optionGroupDefaultSlot = componentsProps?.slots?.optionGroupDefault
    // 如果有别名，就取别名
    const labelAlias = componentsProps?.props?.label
    const keyAlias = componentsProps?.props?.key
    return componentsProps?.options?.map((option) => {
      if (option?.options?.length) {
        return optionGroupDefaultSlot ? (
          optionGroupDefaultSlot(option)
        ) : (
          <ElOptionGroup label={option[labelAlias || 'label']} key={option[keyAlias || 'key']}>
            {{
              default: () =>
                option?.options?.map((v) => {
                  return renderSelectOptionItem(item, v)
                })
            }}
          </ElOptionGroup>
        )
      } else {
        return renderSelectOptionItem(item, option)
      }
    })
  }

  // 渲染 select option item
  const renderSelectOptionItem = (item: FormSchema, option: SelectOption) => {
    // 如果有别名，就取别名
    const componentsProps = item.componentProps as SelectComponentProps
    const labelAlias = componentsProps?.props?.label
    const valueAlias = componentsProps?.props?.value
    const keyAlias = componentsProps?.props?.key
    const disabledReasonAlias = componentsProps?.props?.disabledReason || 'disabledReason'
    const optionDefaultSlot = componentsProps.slots?.optionDefault
    const disabledReason = option[disabledReasonAlias] as string | undefined
    const optionProps = { ...option }
    delete optionProps.disabledReason
    delete optionProps[disabledReasonAlias]

    return (
      <ElOption
        {...optionProps}
        key={option[keyAlias || 'key']}
        label={option[labelAlias || 'label']}
        value={option[valueAlias || 'value']}
      >
        {{
          default: () => (
            <span class="tg-form-option">
              <span class="tg-form-option__label">
                {optionDefaultSlot
                  ? optionDefaultSlot(option)
                  : String(option[labelAlias || 'label'] ?? '')}
              </span>
              {disabledReason ? (
                <span class="tg-form-option__disabled-reason">{disabledReason}</span>
              ) : undefined}
            </span>
          )
        }}
      </ElOption>
    )
  }

  return {
    renderSelectOptions
  }
}
