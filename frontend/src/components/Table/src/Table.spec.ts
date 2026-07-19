import { mount } from '@vue/test-utils'
import { computed, defineComponent, Fragment, h, inject, isVNode, nextTick, provide } from 'vue'
import type { PropType, Ref } from 'vue'
import { describe, expect, it, vi } from 'vitest'
import type { TableColumn } from './types'
import Table from './Table.vue'
import TableActions from './components/TableActions.vue'
;(globalThis as typeof globalThis & { React?: unknown }).React = {
  Fragment,
  createElement: (
    type: string | ReturnType<typeof defineComponent> | typeof Fragment,
    props: Recordable,
    ...children: unknown[]
  ) => {
    const normalizedChildren = children.flatMap((child) =>
      typeof child === 'function' && typeof type === 'string' ? child() : child
    )
    if (typeof type === 'string' || type === Fragment) {
      return h(
        type,
        props,
        normalizedChildren.length === 1 ? normalizedChildren[0] : normalizedChildren
      )
    }
    const [firstChild] = normalizedChildren
    const componentChildren =
      normalizedChildren.length === 1 &&
      firstChild &&
      typeof firstChild === 'object' &&
      !Array.isArray(firstChild) &&
      !isVNode(firstChild)
        ? (firstChild as Record<string, () => unknown>)
        : normalizedChildren.length
          ? { default: () => normalizedChildren }
          : undefined
    return h(type, props, componentChildren)
  }
}

vi.mock('@/store/modules/app', () => ({
  useAppStore: () => ({ sizeMap: ['default', 'small', 'mini'] })
}))

vi.mock('@/hooks/web/useI18n', () => ({
  useI18n: () => ({
    t: (key: string) =>
      ({
        'common.refresh': '刷新',
        'common.size': '密度',
        'common.copy': '复制'
      })[key] ?? key
  })
}))

const tableDataKey = Symbol('table-data')

const ElTableStub = defineComponent({
  name: 'ElTable',
  inheritAttrs: false,
  props: {
    data: {
      type: Array as PropType<Recordable[]>,
      default: () => []
    },
    border: Boolean,
    rowKey: String,
    reserveSelection: Boolean,
    emptyText: String,
    defaultSort: Object
  },
  emits: ['selection-change', 'sort-change', 'filter-change'],
  setup(props, { attrs, emit, expose, slots }) {
    const selectedRows = new Set<unknown>()
    const getRowIdentity = (row: Recordable) =>
      props.reserveSelection && props.rowKey ? row[props.rowKey] : row
    const getSelectionRows = () => props.data.filter((row) => selectedRows.has(getRowIdentity(row)))
    const toggleRowSelection = (row: Recordable, selected: boolean) => {
      const identity = getRowIdentity(row)
      if (selected) {
        selectedRows.add(identity)
      } else {
        selectedRows.delete(identity)
      }
      emit('selection-change', getSelectionRows())
    }

    expose({ getSelectionRows, toggleRowSelection })
    provide(
      tableDataKey,
      computed(() => props.data)
    )
    return () =>
      h(
        'section',
        {
          ...attrs,
          'data-testid': 'el-table-stub',
          'data-border': String(props.border)
        },
        [
          slots.default?.(),
          props.data.length
            ? null
            : slots.empty?.() ?? h('div', { 'data-testid': 'native-empty' }, props.emptyText),
          slots.append?.()
        ]
      )
  }
})

const ElTableColumnStub = defineComponent({
  name: 'ElTableColumn',
  props: {
    type: String,
    prop: String,
    label: String,
    width: [String, Number],
    reserveSelection: Boolean,
    selectable: Function,
    sortable: [String, Boolean],
    columnKey: String,
    filters: Array,
    filterMethod: Function,
    showOverflowTooltip: Boolean,
    index: Function
  },
  setup(props, { slots }) {
    const rows = inject<Ref<Recordable[]>>(tableDataKey)
    return () =>
      h(
        'div',
        {
          'data-testid': 'el-table-column-stub',
          'data-field': props.prop,
          'data-type': props.type
        },
        rows?.value[0]
          ? slots.default?.({ row: rows.value[0], column: props, $index: 0 })
          : undefined
      )
  }
})

const ElPaginationStub = defineComponent({
  name: 'ElPagination',
  props: {
    pageSize: Number,
    currentPage: Number,
    small: Boolean,
    background: Boolean,
    pagerCount: Number,
    layout: String,
    pageSizes: Array,
    disabled: Boolean,
    hideOnSinglePage: Boolean,
    total: Number
  },
  emits: ['update:page-size', 'update:current-page'],
  setup: () => () => h('nav', { 'data-testid': 'el-pagination-stub' })
})

const ElEmptyStub = defineComponent({
  name: 'ElEmpty',
  props: { description: String },
  setup: (props) => () => h('div', { 'data-testid': 'el-empty-stub' }, props.description)
})

const ElTooltipStub = defineComponent({
  name: 'ElTooltip',
  props: { content: String },
  setup:
    (_, { slots }) =>
    () =>
      h('div', { 'data-testid': 'el-tooltip-stub' }, slots.default?.())
})

const ElCardStub = defineComponent({
  name: 'ElCard',
  setup:
    (_, { slots }) =>
    () =>
      h('article', slots.default?.())
})

const TableActionsStub = defineComponent({
  name: 'TableActions',
  props: {
    columns: {
      type: Array as PropType<TableColumn[]>,
      default: () => []
    }
  },
  emits: ['refresh', 'changSize'],
  setup(_, { emit }) {
    return () =>
      h('div', { 'data-testid': 'table-actions-stub' }, [
        h('button', { 'data-testid': 'refresh-action', onClick: () => emit('refresh') }, 'refresh'),
        h(
          'button',
          { 'data-testid': 'size-action', onClick: () => emit('changSize', 'small') },
          'size'
        )
      ])
  }
})

const mountTable = (options: Parameters<typeof mount>[1] = {}) =>
  mount(Table, {
    ...options,
    global: {
      ...options.global,
      directives: {
        loading: {
          mounted(element, binding) {
            element.setAttribute('data-loading', String(binding.value))
          },
          updated(element, binding) {
            element.setAttribute('data-loading', String(binding.value))
          }
        },
        ...options.global?.directives
      },
      stubs: {
        ElTable: ElTableStub,
        ElTableColumn: ElTableColumnStub,
        ElPagination: ElPaginationStub,
        ElEmpty: ElEmptyStub,
        ElTooltip: ElTooltipStub,
        ElCard: ElCardStub,
        TableActions: TableActionsStub,
        ...options.global?.stubs
      }
    }
  })

describe('Table compatibility contract', () => {
  it('preserves data, field keys, selection, action slots, sort, and filter column props', () => {
    const rows = [
      {
        assetId: 'asset-1',
        network: { sourceIp: '10.0.0.1' },
        action: 'inspect'
      }
    ]
    const filterMethod = vi.fn(() => true)
    const selectable = vi.fn(() => true)
    const columns: TableColumn[] = [
      { field: 'selected', type: 'selection', selectable },
      {
        field: 'network.sourceIp',
        label: '源 IP',
        sortable: 'custom',
        columnKey: 'sourceIp',
        filters: [{ text: '内网', value: 'private' }],
        filterMethod
      },
      {
        field: 'action',
        label: '操作',
        slots: {
          default: ({ row }) => h('button', { 'data-testid': 'row-action' }, `查看 ${row.assetId}`)
        }
      }
    ]

    const wrapper = mountTable({
      props: {
        columns,
        data: rows,
        rowKey: 'assetId',
        reserveSelection: true,
        defaultSort: { prop: 'network.sourceIp', order: 'ascending' }
      }
    })

    const table = wrapper.getComponent(ElTableStub)
    expect(table.props('data')).toEqual(rows)
    expect(table.props('rowKey')).toBe('assetId')
    expect(table.props('defaultSort')).toEqual({
      prop: 'network.sourceIp',
      order: 'ascending'
    })

    const renderedColumns = wrapper.findAllComponents(ElTableColumnStub)
    expect(renderedColumns[0].props('type')).toBe('selection')
    expect(renderedColumns[0].props('reserveSelection')).toBe(true)
    expect(renderedColumns[0].props('selectable')).toBe(selectable)
    expect(renderedColumns[1].props('prop')).toBe('network.sourceIp')
    expect(renderedColumns[1].props('sortable')).toBe('custom')
    expect(renderedColumns[1].props('columnKey')).toBe('sourceIp')
    expect(renderedColumns[1].props('filters')).toEqual([{ text: '内网', value: 'private' }])
    expect(renderedColumns[1].props('filterMethod')).toBe(filterMethod)
    expect(wrapper.get('[data-testid="row-action"]').text()).toBe('查看 asset-1')
  })

  it('forwards selection, sort, and filter events without changing their payloads', () => {
    const onSelectionChange = vi.fn()
    const onSortChange = vi.fn()
    const onFilterChange = vi.fn()
    const wrapper = mountTable({
      props: {
        columns: [{ field: 'id' }],
        data: [{ id: 'row-1' }]
      },
      attrs: {
        onSelectionChange,
        onSortChange,
        onFilterChange
      }
    })
    const table = wrapper.getComponent(ElTableStub)
    const selection = [{ id: 'row-1' }]
    const sort = { prop: 'id', order: 'descending' }
    const filters = { status: ['active'] }

    table.vm.$emit('selection-change', selection)
    table.vm.$emit('sort-change', sort)
    table.vm.$emit('filter-change', filters)

    expect(onSelectionChange).toHaveBeenCalledWith(selection)
    expect(onSortChange).toHaveBeenCalledWith(sort)
    expect(onFilterChange).toHaveBeenCalledWith(filters)
  })

  it('preserves selected rows across data refreshes when row keys stay stable', async () => {
    const initialRows = [
      { id: 'row-1', name: 'first version' },
      { id: 'row-2', name: 'second row' }
    ]
    const wrapper = mountTable({
      props: {
        columns: [{ field: 'selected', type: 'selection' }, { field: 'name' }],
        data: initialRows,
        rowKey: 'id',
        reserveSelection: true
      }
    })
    const table = wrapper.getComponent(ElTableStub)
    const tableVm = table.vm.$.exposed as {
      toggleRowSelection?: (row: Recordable, selected: boolean) => void
      getSelectionRows?: () => Recordable[]
    }

    expect(tableVm.toggleRowSelection).toBeTypeOf('function')
    expect(tableVm.getSelectionRows).toBeTypeOf('function')
    tableVm.toggleRowSelection?.(initialRows[0], true)
    expect(tableVm.getSelectionRows?.()).toEqual([initialRows[0]])

    const refreshedRows = [
      { id: 'row-1', name: 'refreshed version' },
      { id: 'row-3', name: 'new row' }
    ]
    await wrapper.setProps({ data: refreshedRows })
    await nextTick()

    expect(tableVm.getSelectionRows?.()).toEqual([refreshedRows[0]])
  })

  it('preserves the pagination shape and current page-size emissions', async () => {
    const wrapper = mountTable({
      props: {
        pageSize: 20,
        currentPage: 3,
        pagination: {
          total: 57,
          layout: 'prev, pager, next, total',
          pageSizes: [20, 50]
        }
      }
    })
    const pagination = wrapper.getComponent(ElPaginationStub)

    expect(pagination.props()).toMatchObject({
      total: 57,
      layout: 'prev, pager, next, total',
      pageSizes: [20, 50],
      pagerCount: 7,
      small: false,
      background: false,
      disabled: false,
      hideOnSinglePage: false
    })
    expect(wrapper.props('pageSize')).toBe(20)
    expect(wrapper.props('currentPage')).toBe(3)

    pagination.vm.$emit('update:page-size', 50)
    pagination.vm.$emit('update:current-page', 4)
    await nextTick()

    expect(wrapper.emitted('update:pageSize')).toEqual([[50]])
    expect(wrapper.emitted('update:currentPage')).toEqual([[4]])
    expect(wrapper.emitted('update:pageSize')).toHaveLength(1)
    expect(wrapper.emitted('update:currentPage')).toHaveLength(1)
    expect(pagination.props('pageSize')).toBe(50)
    expect(pagination.props('currentPage')).toBe(4)
  })

  it('keeps loading and the caller-provided empty slot explicit', () => {
    const wrapper = mountTable({
      props: {
        loading: true,
        data: [],
        emptyText: '暂无匹配数据'
      },
      slots: {
        empty: () => h('p', { 'data-testid': 'caller-empty' }, '自定义空态')
      }
    })

    expect(wrapper.attributes('v-loading')).toBe('true')
    expect(wrapper.get('[data-testid="caller-empty"]').text()).toBe('自定义空态')
    expect(wrapper.find('[data-testid="native-empty"]').exists()).toBe(false)
  })

  it('renders the existing action toolbar only when requested and preserves its commands', async () => {
    const columns: TableColumn[] = [{ field: 'id' }]
    const wrapper = mountTable({ props: { columns, showAction: true } })
    const toolbar = wrapper.getComponent(TableActionsStub)

    expect(toolbar.props('columns')).toEqual(columns)
    await wrapper.get('[data-testid="refresh-action"]').trigger('click')
    expect(wrapper.emitted('refresh')).toEqual([[]])

    await wrapper.get('[data-testid="size-action"]').trigger('click')
    await nextTick()
    expect(wrapper.getComponent(ElTableStub).attributes('size')).toBe('small')

    const hidden = mountTable({ props: { columns, showAction: false } })
    expect(hidden.find('[data-testid="table-actions-stub"]').exists()).toBe(false)
  })
})

describe('TrustGrid table presentation contract', () => {
  it('defaults to standard density, supports compact density, and retains explicit grid borders', () => {
    const standard = mountTable()
    const compact = mountTable({ props: { density: 'compact' } })
    const bordered = mountTable({ props: { border: true } })

    expect(standard.get('[data-testid="trustgrid-table"]').attributes('data-density')).toBe(
      'default'
    )
    expect(standard.getComponent(ElTableStub).props('border')).toBe(false)
    expect(compact.get('[data-testid="trustgrid-table"]').classes()).toContain(
      'trustgrid-table--compact'
    )
    expect(bordered.getComponent(ElTableStub).props('border')).toBe(true)
  })

  it('uses token rows, a 38px header, and a 48px pagination region', () => {
    const wrapper = mountTable({ props: { pagination: { total: 1 } } })
    const table = wrapper.get('[data-testid="trustgrid-table"]')

    expect(table.attributes('style')).toContain(
      '--tg-table-row-height: var(--tg-density-table-row)'
    )
    expect(table.attributes('style')).toContain('--tg-table-header-height: 38px')
    expect(table.attributes('style')).toContain('--tg-table-pagination-height: 48px')
    expect(wrapper.find('[data-testid="trustgrid-table-pagination"]').exists()).toBe(true)
  })

  it('provides the same predictable empty slot for table and custom-content modes', () => {
    const standard = mountTable({ props: { data: [], emptyText: '暂无匹配数据' } })
    const custom = mountTable({
      props: { data: [], customContent: true },
      slots: {
        empty: () => h('p', { 'data-testid': 'shared-empty-slot' }, '统一空态')
      }
    })

    expect(standard.get('[data-testid="trustgrid-table-empty"]').text()).toContain('暂无匹配数据')
    expect(custom.get('[data-testid="shared-empty-slot"]').text()).toBe('统一空态')
  })

  it('opts technical values into mono, ellipsis, tooltip, and copy without changing raw text', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined)
    Object.defineProperty(navigator, 'clipboard', {
      configurable: true,
      value: { writeText }
    })
    const rawValue = '2001:db8::1/asset/0123456789abcdef'
    const wrapper = mountTable({
      props: {
        data: [{ id: 'row-1', endpoint: rawValue }],
        columns: [
          {
            field: 'endpoint',
            technicalContent: {
              mono: true,
              ellipsis: true,
              tooltip: true,
              copyable: true
            }
          }
        ]
      }
    })
    const value = wrapper.get('[data-testid="technical-content-value"]')

    expect(value.text()).toBe(rawValue)
    expect(value.classes()).toContain('tg-technical-content--mono')
    expect(value.classes()).toContain('tg-technical-content--ellipsis')
    expect(wrapper.getComponent(ElTooltipStub).props('content')).toBe(rawValue)

    await wrapper.get('[data-testid="technical-content-copy"]').trigger('click')
    expect(writeText).toHaveBeenCalledWith(rawValue)
  })

  it('uses existing ScopeGlyph semantics for shared table actions', () => {
    const IconStub = defineComponent({
      name: 'Icon',
      props: {
        icon: String,
        label: String,
        decorative: Boolean
      },
      setup: (props) => () => h('i', { 'data-icon': props.icon, 'aria-label': props.label })
    })
    const wrapper = mount(TableActions, {
      global: {
        stubs: {
          ElTooltip: ElTooltipStub,
          ElDropdown: defineComponent({
            name: 'ElDropdown',
            setup:
              (_, { slots }) =>
              () =>
                h('div', slots.default?.())
          }),
          ElDropdownMenu: true,
          ElDropdownItem: true,
          Icon: IconStub
        }
      }
    })

    expect(wrapper.find('[data-icon="scope.action.refresh"]').exists()).toBe(true)
    expect(wrapper.find('[data-icon="scope.utility.density"]').exists()).toBe(true)
  })
})
