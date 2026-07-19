<script lang="tsx">
import {
  ElTable,
  ElTableColumn,
  ElPagination,
  ElImage,
  ElEmpty,
  ElCard,
  ElTooltip
} from 'element-plus'
import type { ComponentSize, ElTooltipProps } from 'element-plus'
import { defineComponent, PropType, ref, computed, unref, watch, onMounted } from 'vue'
import { propTypes } from '@/utils/propTypes'
import { getTechnicalContentClasses, setIndex } from './helper'
import type {
  TableProps,
  TableColumn,
  Pagination,
  TableSetProps,
  TableDensity,
  TechnicalContentOptions
} from './types'
import { set, get } from 'lodash-es'
import type { CSSProperties, VNodeChild } from 'vue'
import { getSlot } from '@/utils/tsxHelper'
import TableActions from './components/TableActions.vue'
import { isImgPath } from '@/utils/is'
import { createVideoViewer } from '@/components/VideoPlayer'
import { Icon } from '@/components/Icon'
import { BaseButton } from '@/components/Button'
import { useClipboard } from '@/hooks/web/useClipboard'
import { useI18n } from '@/hooks/web/useI18n'

export default defineComponent({
  name: 'Table',
  props: {
    pageSize: propTypes.number.def(10),
    currentPage: propTypes.number.def(1),
    // 是否展示表格的工具栏
    showAction: propTypes.bool.def(false),
    // 是否所有的超出隐藏，优先级低于schema中的showOverflowTooltip,
    showOverflowTooltip: propTypes.bool.def(true),
    // 表头
    columns: {
      type: Array as PropType<TableColumn[]>,
      default: () => []
    },
    // 是否展示分页
    pagination: {
      type: Object as PropType<Pagination>,
      default: (): Pagination | undefined => undefined
    },
    // 仅对 type=selection 的列有效，类型为 Boolean，为 true 则会在数据更新之后保留之前选中的数据（需指定 row-key）
    reserveSelection: propTypes.bool.def(false),
    // 加载状态
    loading: propTypes.bool.def(false),
    // 是否叠加索引
    reserveIndex: propTypes.bool.def(false),
    // 对齐方式
    align: propTypes.string
      .validate((v: string) => ['left', 'center', 'right'].includes(v))
      .def('left'),
    // 表头对齐方式
    headerAlign: propTypes.string
      .validate((v: string) => ['left', 'center', 'right'].includes(v))
      .def('left'),
    data: {
      type: Array as PropType<Recordable[]>,
      default: () => []
    },
    // 是否自动预览
    preview: {
      type: Array as PropType<string[]>,
      default: () => []
    },
    height: propTypes.oneOfType([Number, String]),
    maxHeight: propTypes.oneOfType([Number, String]),
    stripe: propTypes.bool.def(false),
    border: propTypes.bool.def(false),
    density: {
      type: String as PropType<TableDensity>,
      validator: (value: TableDensity) => ['default', 'compact'].includes(value),
      default: 'default'
    },
    size: {
      type: String as PropType<ComponentSize>,
      validator: (v: ComponentSize) => ['medium', 'small', 'mini'].includes(v)
    },
    fit: propTypes.bool.def(true),
    showHeader: propTypes.bool.def(true),
    highlightCurrentRow: propTypes.bool.def(false),
    currentRowKey: propTypes.oneOfType([Number, String]),
    // row-class-name, 类型为 (row: Recordable, rowIndex: number) => string | string
    rowClassName: {
      type: [Function, String] as PropType<(row: Recordable, rowIndex: number) => string | string>,
      default: ''
    },
    rowStyle: {
      type: [Function, Object] as PropType<
        (row: Recordable, rowIndex: number) => Recordable | CSSProperties
      >,
      default: () => undefined
    },
    cellClassName: {
      type: [Function, String] as PropType<
        (row: Recordable, column: any, rowIndex: number) => string | string
      >,
      default: ''
    },
    cellStyle: {
      type: [Function, Object] as PropType<
        (row: Recordable, column: any, rowIndex: number) => Recordable | CSSProperties
      >,
      default: () => undefined
    },
    headerRowClassName: {
      type: [Function, String] as PropType<(row: Recordable, rowIndex: number) => string | string>,
      default: ''
    },
    headerRowStyle: {
      type: [Function, Object] as PropType<
        (row: Recordable, rowIndex: number) => Recordable | CSSProperties
      >,
      default: () => undefined
    },
    headerCellClassName: {
      type: [Function, String] as PropType<
        (row: Recordable, column: any, rowIndex: number) => string | string
      >,
      default: ''
    },
    headerCellStyle: {
      type: [Function, Object] as PropType<
        (row: Recordable, column: any, rowIndex: number) => Recordable | CSSProperties
      >,
      default: () => undefined
    },
    rowKey: propTypes.string.def('id'),
    emptyText: propTypes.string.def('No Data'),
    defaultExpandAll: propTypes.bool.def(false),
    expandRowKeys: {
      type: Array as PropType<string[]>,
      default: () => []
    },
    defaultSort: {
      type: Object as PropType<{ prop: string; order: string }>,
      default: () => ({})
    },
    tooltipEffect: {
      type: String as PropType<'dark' | 'light'>,
      default: 'dark'
    },
    tooltipOptions: {
      type: Object as PropType<
        Pick<
          ElTooltipProps,
          | 'effect'
          | 'enterable'
          | 'hideAfter'
          | 'offset'
          | 'placement'
          | 'popperClass'
          | 'popperOptions'
          | 'showAfter'
          | 'showArrow'
          | 'disabled'
        >
      >,
      default: () => ({
        enterable: true,
        placement: 'top',
        showArrow: true,
        hideAfter: 200,
        popperOptions: { strategy: 'fixed' }
      })
    },
    showSummary: propTypes.bool.def(false),
    sumText: propTypes.string.def('Sum'),
    summaryMethod: {
      type: Function as PropType<(param: { columns: any[]; data: any[] }) => any[]>,
      default: () => undefined
    },
    spanMethod: {
      type: Function as PropType<
        (param: { row: any; column: any; rowIndex: number; columnIndex: number }) => any[]
      >,
      default: () => undefined
    },
    selectOnIndeterminate: propTypes.bool.def(true),
    indent: propTypes.number.def(16),
    lazy: propTypes.bool.def(false),
    load: {
      type: Function as PropType<(row: Recordable, treeNode: any, resolve: Function) => void>,
      default: () => undefined
    },
    treeProps: {
      type: Object as PropType<{ hasChildren?: string; children?: string; label?: string }>,
      default: () => ({ hasChildren: 'hasChildren', children: 'children', label: 'label' })
    },
    tableLayout: {
      type: String as PropType<'auto' | 'fixed'>,
      default: 'fixed'
    },
    scrollbarAlwaysOn: propTypes.bool.def(false),
    flexible: propTypes.bool.def(false),
    // 自定义内容
    customContent: propTypes.bool.def(false),
    cardBodyStyle: {
      type: Object as PropType<CSSProperties>,
      default: () => ({})
    },
    cardBodyClass: {
      type: String as PropType<string>,
      default: ''
    },
    cardWrapStyle: {
      type: Object as PropType<CSSProperties>,
      default: () => ({})
    },
    cardWrapClass: {
      type: String as PropType<string>,
      default: ''
    }
  },
  emits: ['update:pageSize', 'update:currentPage', 'register', 'refresh'],
  setup(props, { attrs, emit, slots, expose }) {
    const { copy } = useClipboard()
    const { t } = useI18n()
    const elTableRef = ref<ComponentRef<typeof ElTable>>()

    // 注册
    onMounted(() => {
      const tableRef = unref(elTableRef)
      emit('register', tableRef?.$parent, elTableRef)
    })

    const pageSizeRef = ref(props.pageSize)

    const currentPageRef = ref(props.currentPage)

    // useTable传入的props
    const outsideProps = ref<TableProps>({})

    const mergeProps = ref<TableProps>({})

    const getProps = computed(() => {
      const propsObj = { ...props }
      Object.assign(propsObj, unref(mergeProps))
      return propsObj
    })

    const setProps = (props: TableProps = {}) => {
      mergeProps.value = Object.assign(unref(mergeProps), props)
      outsideProps.value = { ...props } as any
    }

    const setColumn = (columnProps: TableSetProps[], columnsChildren?: TableColumn[]) => {
      const { columns } = unref(getProps)
      for (const v of columnsChildren || columns) {
        for (const item of columnProps) {
          if (v.field === item.field) {
            set(v, item.path, item.value)
          } else if (v.children?.length) {
            setColumn(columnProps, v.children)
          }
        }
      }
    }

    const addColumn = (column: TableColumn, index?: number) => {
      const { columns } = unref(getProps)
      if (index !== void 0) {
        columns.splice(index, 0, column)
      } else {
        columns.push(column)
      }
    }

    const delColumn = (field: string) => {
      const { columns } = unref(getProps)
      const index = columns.findIndex((item) => item.field === field)
      if (index > -1) {
        columns.splice(index, 1)
      }
    }

    const refresh = () => {
      emit('refresh')
    }

    const changSize = (size: ComponentSize) => {
      setProps({ size })
    }

    expose({
      setProps,
      setColumn,
      delColumn,
      addColumn,
      elTableRef
    })

    const pagination = computed(() => {
      return Object.assign(
        {
          small: false,
          background: false,
          pagerCount: 7,
          layout: 'sizes, prev, pager, next, jumper, ->, total',
          pageSizes: [10, 20, 30, 40, 50, 100],
          disabled: false,
          hideOnSinglePage: false,
          total: 10
        },
        unref(getProps).pagination
      )
    })

    watch(
      () => unref(getProps).pageSize,
      (val: number) => {
        pageSizeRef.value = val
      }
    )

    watch(
      () => unref(getProps).currentPage,
      (val: number) => {
        currentPageRef.value = val
      }
    )

    watch(
      () => pageSizeRef.value,
      (val: number) => {
        emit('update:pageSize', val)
      }
    )

    watch(
      () => currentPageRef.value,
      (val: number) => {
        emit('update:currentPage', val)
      }
    )

    const getBindValue = computed(() => {
      const bindValue: Recordable = { ...attrs, ...unref(getProps) }
      delete bindValue.columns
      delete bindValue.data
      delete bindValue.density
      return bindValue
    })

    const getTableStyle = computed(
      (): CSSProperties =>
        ({
          '--tg-table-row-height':
            unref(getProps).density === 'compact'
              ? 'var(--tg-density-table-row-compact)'
              : 'var(--tg-density-table-row)',
          '--tg-table-header-height': '38px',
          '--tg-table-pagination-height': '48px'
        }) as CSSProperties
    )

    const renderTechnicalContent = (
      rawValue: unknown,
      content: VNodeChild,
      options: TechnicalContentOptions
    ) => {
      const text = rawValue == null ? '' : String(rawValue)
      const value = (
        <span class={getTechnicalContentClasses(options)} data-testid="technical-content-value">
          {content}
        </span>
      )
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
              data-testid="technical-content-copy"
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

    const renderTreeTableColumn = (columnsChildren: TableColumn[]) => {
      const { align, headerAlign, showOverflowTooltip, preview } = unref(getProps)
      return columnsChildren.map((v) => {
        if (v.hidden) return null
        const props = { ...v } as any
        if (props.children) delete props.children
        delete props.technicalContent

        const children = v.children

        const slots = {
          default: (...args: any[]) => {
            const data = args[0]
            let isImageUrl = false
            if (preview.length) {
              isImageUrl = preview.some((item) => (item as string) === v.field)
            }

            const content =
              children && children.length
                ? renderTreeTableColumn(children)
                : props?.slots?.default
                  ? props.slots.default(...args)
                  : v?.formatter
                    ? v?.formatter?.(data.row, data.column, get(data.row, v.field), data.$index)
                    : isImageUrl
                      ? renderPreview(get(data.row, v.field))
                      : get(data.row, v.field)

            return v.technicalContent
              ? renderTechnicalContent(get(data.row, v.field), content, v.technicalContent)
              : content
          }
        }
        if (props?.slots?.header) {
          slots['header'] = (...args: any[]) => props.slots.header(...args)
        }

        return (
          <ElTableColumn
            showOverflowTooltip={showOverflowTooltip}
            align={align}
            headerAlign={headerAlign}
            {...props}
            prop={v.field}
          >
            {slots}
          </ElTableColumn>
        )
      })
    }

    const renderPreview = (url: string) => {
      return (
        <div class="flex items-center">
          {isImgPath(url) ? (
            <ElImage
              src={url}
              fit="cover"
              class="w-[100%]"
              lazy
              preview-src-list={[url]}
              preview-teleported
            />
          ) : (
            <BaseButton
              type="primary"
              icon={<Icon icon="scope.action.search" />}
              onClick={() => {
                createVideoViewer({
                  url
                })
              }}
            >
              预览
            </BaseButton>
          )}
        </div>
      )
    }

    const renderTableColumn = (columnsChildren?: TableColumn[]) => {
      const {
        columns,
        reserveIndex,
        pageSize,
        currentPage,
        align,
        headerAlign,
        showOverflowTooltip,
        reserveSelection,
        preview
      } = unref(getProps)

      return (columnsChildren || columns).map((v) => {
        if (v.hidden) return null
        if (v.type === 'index') {
          return (
            <ElTableColumn
              type="index"
              index={
                v.index ? v.index : (index) => setIndex(reserveIndex, index, pageSize, currentPage)
              }
              align={v.align || align}
              headerAlign={v.headerAlign || headerAlign}
              label={v.label}
              width="65px"
            ></ElTableColumn>
          )
        } else if (v.type === 'selection') {
          return (
            <ElTableColumn
              type="selection"
              reserveSelection={reserveSelection}
              align={align}
              headerAlign={headerAlign}
              selectable={v.selectable}
              width="50"
            ></ElTableColumn>
          )
        } else {
          const props = { ...v } as any
          if (props.children) delete props.children
          delete props.technicalContent

          const children = v.children

          const slots = {
            default: (...args: any[]) => {
              const data = args[0]

              let isImageUrl = false
              if (preview.length) {
                isImageUrl = preview.some((item) => (item as string) === v.field)
              }

              const content =
                children && children.length
                  ? renderTreeTableColumn(children)
                  : props?.slots?.default
                    ? props.slots.default(...args)
                    : v?.formatter
                      ? v?.formatter?.(data.row, data.column, get(data.row, v.field), data.$index)
                      : isImageUrl
                        ? renderPreview(get(data.row, v.field))
                        : get(data.row, v.field)

              return v.technicalContent
                ? renderTechnicalContent(get(data.row, v.field), content, v.technicalContent)
                : content
            }
          }
          if (props?.slots?.header) {
            slots['header'] = (...args: any[]) => props.slots.header(...args)
          }

          return (
            <ElTableColumn
              showOverflowTooltip={showOverflowTooltip}
              align={align}
              headerAlign={headerAlign}
              {...props}
              prop={v.field}
            >
              {slots}
            </ElTableColumn>
          )
        }
      })
    }

    return () => {
      const renderEmpty = (...args: any[]) => {
        return getSlot(slots, 'empty') ? (
          getSlot(slots, 'empty', args)
        ) : (
          <div class="trustgrid-table__empty" data-testid="trustgrid-table-empty">
            <ElEmpty description={unref(getProps).emptyText} />
          </div>
        )
      }
      const tableSlots = {
        empty: renderEmpty
      }
      if (getSlot(slots, 'append')) {
        tableSlots['append'] = (...args: any[]) => getSlot(slots, 'append', args)
      }

      return (
        <div
          v-loading={unref(getProps).loading}
          class={[
            'trustgrid-table',
            unref(getProps).density === 'compact' ? 'trustgrid-table--compact' : ''
          ]}
          style={unref(getTableStyle)}
          data-density={unref(getProps).density}
          data-testid="trustgrid-table"
        >
          {unref(getProps).customContent ? (
            <div class="flex flex-wrap">
              {unref(getProps)?.data?.length
                ? unref(getProps)?.data.map((item) => {
                    const cardSlots = {
                      default: () => {
                        return getSlot(slots, 'content', item)
                      }
                    }
                    if (getSlot(slots, 'content-header')) {
                      cardSlots['header'] = () => {
                        return getSlot(slots, 'content-header', item)
                      }
                    }
                    if (getSlot(slots, 'content-footer')) {
                      cardSlots['footer'] = () => {
                        return getSlot(slots, 'content-footer', item)
                      }
                    }
                    return (
                      <ElCard
                        shadow="always"
                        class={unref(getProps).cardWrapClass}
                        style={unref(getProps).cardWrapStyle}
                        bodyClass={unref(getProps).cardBodyClass}
                        bodyStyle={unref(getProps).cardBodyStyle}
                      >
                        {cardSlots}
                      </ElCard>
                    )
                  })
                : renderEmpty()}
            </div>
          ) : (
            <>
              {unref(getProps).showAction ? (
                <TableActions
                  columns={unref(getProps).columns}
                  onChangSize={changSize}
                  onRefresh={refresh}
                />
              ) : null}
              <ElTable ref={elTableRef} data={unref(getProps).data} {...unref(getBindValue)}>
                {{
                  default: () => renderTableColumn(),
                  ...tableSlots
                }}
              </ElTable>
            </>
          )}
          {unref(getProps).pagination ? (
            <div class="trustgrid-table__pagination" data-testid="trustgrid-table-pagination">
              <ElPagination
                pageSize={pageSizeRef.value}
                currentPage={currentPageRef.value}
                onUpdate:page-size={(value: number) => (pageSizeRef.value = value)}
                onUpdate:current-page={(value: number) => (currentPageRef.value = value)}
                class="trustgrid-table__pagination-control"
                {...unref(pagination)}
              ></ElPagination>
            </div>
          ) : undefined}
        </div>
      )
    }
  }
})
</script>

<style lang="less" scoped>
.trustgrid-table {
  width: 100%;
  min-width: 0;
  color: var(--tg-text-primary);
  background: var(--tg-surface-bg);

  :deep(.el-table) {
    --el-table-bg-color: var(--tg-surface-bg);
    --el-table-border-color: var(--tg-divider);
    --el-table-header-bg-color: var(--tg-surface-subtle);
    --el-table-header-text-color: var(--tg-text-secondary);
    --el-table-row-hover-bg-color: var(--tg-surface-subtle);
    --el-table-current-row-bg-color: var(--tg-brand-subtle);

    color: var(--tg-text-primary);
  }

  :deep(.el-table th.el-table__cell) {
    height: var(--tg-table-header-height);
    padding: 0;
    font-weight: 600;
    background: var(--tg-surface-subtle);
    border-bottom: 1px solid var(--tg-border-default);
  }

  :deep(.el-table td.el-table__cell) {
    height: var(--tg-table-row-height);
    padding: 0;
    border-bottom: 1px solid var(--tg-divider);
  }

  :deep(.el-table__body tr:hover > td.el-table__cell) {
    background: var(--tg-surface-subtle);
  }

  :deep(.el-table__body tr.current-row > td.el-table__cell),
  :deep(.el-table__body tr.is-selected > td.el-table__cell),
  :deep(.el-table__body tr.el-table__row--selected > td.el-table__cell) {
    background: var(--tg-brand-subtle);
  }

  &__empty {
    display: flex;
    min-height: 160px;
    align-items: center;
    justify-content: center;
    color: var(--tg-text-tertiary);
  }

  &__pagination {
    display: flex;
    min-height: var(--tg-table-pagination-height);
    align-items: center;
    justify-content: flex-end;
    padding: 0 var(--tg-space-2);
    border-top: 1px solid var(--tg-divider);
  }

  &__pagination-control {
    margin: 0;
  }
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
</style>
