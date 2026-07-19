<script lang="tsx">
import { ElCollapseTransition, ElTooltip, ElRow, ElCol } from 'element-plus'
import { useDesign } from '@/hooks/web/useDesign'
import { propTypes } from '@/utils/propTypes'
import { ref, unref, PropType, computed, defineComponent } from 'vue'
import type { VNodeChild } from 'vue'
import { useAppStore } from '@/store/modules/app'
import type { DescriptionsSchema, DescriptionsTechnicalContentOptions } from './types'
import { Icon } from '@/components/Icon'
import { get } from 'lodash-es'
import { useClipboard } from '@/hooks/web/useClipboard'
import { useI18n } from '@/hooks/web/useI18n'
import { getTechnicalContentClasses } from '@/components/Table/src/helper'

const appStore = useAppStore()

const mobile = computed(() => appStore.getMobile)

const { getPrefixCls } = useDesign()

const prefixCls = getPrefixCls('descriptions')

const defaultData = '-'

export default defineComponent({
  name: 'Descriptions',
  props: {
    title: propTypes.string.def(''),
    message: propTypes.string.def(''),
    collapse: propTypes.bool.def(true),
    border: propTypes.bool.def(true),
    column: propTypes.number.def(2),
    size: propTypes.oneOf(['large', 'default', 'small']).def('default'),
    direction: propTypes.oneOf(['horizontal', 'vertical']).def('horizontal'),
    extra: propTypes.string.def(''),
    schema: {
      type: Array as PropType<DescriptionsSchema[]>,
      default: () => []
    },
    data: {
      type: Object as PropType<any>,
      default: () => ({})
    }
  },
  setup(props, { attrs }) {
    const { copy } = useClipboard()
    const { t } = useI18n()

    const getBindValue = computed((): any => {
      const delArr: string[] = ['title', 'message', 'collapse', 'schema', 'data', 'class']
      const obj = { ...attrs, ...props }
      for (const key in obj) {
        if (delArr.indexOf(key) !== -1) {
          delete obj[key]
        }
      }
      if (unref(mobile)) {
        obj.direction = 'vertical'
      }
      return obj
    })

    const getBindItemValue = (item: DescriptionsSchema) => {
      const delArr: string[] = ['field', 'slots', 'technicalContent']
      const obj = { ...item }
      for (const key in obj) {
        if (delArr.indexOf(key) !== -1) {
          delete obj[key]
        }
      }
      return {
        labelClassName: `${prefixCls}-label`,
        ...obj
      }
    }

    const renderTechnicalContent = (
      rawValue: unknown,
      content: VNodeChild,
      options: DescriptionsTechnicalContentOptions
    ) => {
      const text = rawValue == null ? '' : String(rawValue)
      const value = <span class={getTechnicalContentClasses(options)}>{content}</span>
      const valueWithTooltip = options.tooltip ? (
        <ElTooltip content={text} placement="top" showAfter={300}>
          <span class="tg-technical-content__tooltip">{value}</span>
        </ElTooltip>
      ) : (
        value
      )

      return (
        <span class="tg-technical-content__container">
          {valueWithTooltip}
          {options.copyable ? (
            <button
              type="button"
              class="tg-technical-content__copy"
              aria-label={t('common.copy')}
              onClick={(event: MouseEvent) => {
                event.stopPropagation()
                copy(text)
              }}
            >
              {t('common.copy')}
            </button>
          ) : null}
        </span>
      )
    }

    const renderItemContent = (item: DescriptionsSchema) => {
      const rawValue = get(props.data, item.field)
      const content = item.slots?.default ? item.slots.default(props.data) : rawValue ?? defaultData

      return item.technicalContent
        ? renderTechnicalContent(rawValue, content, item.technicalContent)
        : content
    }

    // 折叠
    const show = ref(true)

    const toggleClick = () => {
      if (props.collapse) {
        show.value = !unref(show)
      }
    }

    return () => {
      return (
        <div
          class={[
            prefixCls,
            'bg-[var(--el-color-white)] dark:bg-[var(--el-bg-color)] dark:border-[var(--el-border-color)] dark:border-1px'
          ]}
        >
          {props.title ? (
            <div
              class={[
                `${prefixCls}-header`,
                'relative h-50px flex justify-between items-center layout-border__bottom px-10px cursor-pointer'
              ]}
              onClick={toggleClick}
            >
              <div class={[`${prefixCls}-header__title`, 'relative font-18px font-bold ml-10px']}>
                <div class="flex items-center">
                  {props.title}
                  {props.message ? (
                    <ElTooltip content={props.message} placement="right">
                      <Icon
                        icon="scope.utility.help"
                        class="ml-5px"
                        size={14}
                        label={props.message}
                        decorative={false}
                      />
                    </ElTooltip>
                  ) : null}
                </div>
              </div>
              {props.collapse ? (
                <Icon
                  icon={
                    show.value
                      ? 'scope.utility.description-expand'
                      : 'scope.utility.description-collapse'
                  }
                />
              ) : null}
            </div>
          ) : null}

          <ElCollapseTransition>
            <div v-show={unref(show)} class={[`${prefixCls}-content`, 'p-20px']}>
              <ElRow
                gutter={0}
                {...unref(getBindValue)}
                class="outline-1px outline-[var(--el-border-color-lighter)] outline-solid"
              >
                {props.schema.map((item) => {
                  return (
                    <ElCol
                      key={item.field}
                      span={item.span || 24 / props.column}
                      class="flex items-stretch"
                    >
                      {props.direction === 'horizontal' ? (
                        <div class="flex items-stretch bg-[var(--el-fill-color-light)] outline-1px outline-[var(--el-border-color-lighter)] outline-solid flex-1">
                          <div
                            {...getBindItemValue(item)}
                            class="w-120px text-left px-8px py-11px font-700 color-[var(--el-text-color-regular)] border-r-1px border-r-[var(--el-border-color-lighter)] border-r-solid "
                          >
                            {item.label}
                          </div>
                          <div class="flex-1 px-8px py-11px bg-[var(--el-bg-color)] color-[var(--el-text-color-primary)] text-size-14px">
                            {renderItemContent(item)}
                          </div>
                        </div>
                      ) : (
                        <div class="bg-[var(--el-fill-color-light)] outline-1px outline-[var(--el-border-color-lighter)] outline-solid flex-1">
                          <div
                            {...getBindItemValue(item)}
                            class="text-left px-8px py-11px font-700 color-[var(--el-text-color-regular)] border-b-1px border-b-[var(--el-border-color-lighter)] border-b-solid"
                          >
                            {item.label}
                          </div>
                          <div class="flex-1 px-8px py-11px bg-[var(--el-bg-color)] color-[var(--el-text-color-primary)] text-size-14px">
                            {renderItemContent(item)}
                          </div>
                        </div>
                      )}
                    </ElCol>
                  )
                })}
              </ElRow>
            </div>
          </ElCollapseTransition>
        </div>
      )
    }
  }
})
</script>

<style lang="less" scoped>
@prefix-cls: ~'@{namespace}-descriptions';

:deep(.@{elNamespace}-descriptions__header) {
  display: none !important;
}

.@{prefix-cls}-header {
  color: var(--tg-text-primary);
  background: var(--tg-surface-bg);
  border-color: var(--tg-divider);

  &__title {
    &::after {
      position: absolute;
      top: 3px;
      left: -10px;
      width: 4px;
      height: 70%;
      background: var(--el-color-primary);
      content: '';
    }
  }
}

:deep(.@{prefix-cls}-label) {
  width: 150px !important;
}

.tg-technical-content {
  min-width: 0;
  color: inherit;
  overflow-wrap: anywhere;

  &__container {
    display: inline-flex;
    max-width: 100%;
    min-width: 0;
    align-items: center;
    gap: var(--tg-space-1);
  }

  &__tooltip {
    min-width: 0;
    overflow: hidden;
  }

  &__copy {
    flex: none;
    padding: 0 var(--tg-space-1);
    font: inherit;
    color: var(--tg-brand-primary);
    cursor: pointer;
    background: transparent;
    border: 0;
    border-radius: var(--tg-radius-compact);

    &:hover,
    &:focus-visible {
      color: var(--tg-brand-hover);
      background: var(--tg-brand-subtle);
      outline: none;
    }
  }

  &--mono {
    font-family: var(--tg-font-mono);
    font-variant-numeric: tabular-nums;
  }

  &--ellipsis {
    display: block;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}

// .@{prefix-cls}-content {
//   :deep(.@{elNamespace}-descriptions__cell) {
//     width: 0;
//   }
// }
</style>
