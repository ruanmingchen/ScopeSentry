import { mount } from '@vue/test-utils'
import { ElDatePicker } from 'element-plus'
import { defineComponent, h, nextTick, onMounted, reactive } from 'vue'
import type { PropType, VNode } from 'vue'
import { describe, expect, it, vi } from 'vitest'
import TrafficQueryBar from '@/views/Traffic/components/TrafficQueryBar.vue'
import TrafficTimeRangePicker from '@/views/Traffic/components/TrafficTimeRangePicker.vue'
import type { FormSchema } from '@/components/Form'
import Search from './Search.vue'
;(globalThis as typeof globalThis & { React?: unknown }).React = {
  createElement: (
    type: string | ReturnType<typeof defineComponent>,
    props: Recordable,
    ...children: unknown[]
  ) => {
    const normalizedChildren = children.flatMap((child) =>
      typeof child === 'function' && typeof type === 'string' ? child() : child
    )
    if (typeof type === 'string') {
      return h(
        type,
        props,
        normalizedChildren.length === 1 ? normalizedChildren[0] : normalizedChildren
      )
    }
    return h(
      type,
      props,
      normalizedChildren.length ? { default: () => normalizedChildren } : undefined
    )
  }
}

type FormHarness = {
  formModel: Recordable
  resetFields: ReturnType<typeof vi.fn>
  schema: () => FormSchema[]
}

let activeForm: FormHarness | undefined

const FormStub = defineComponent({
  name: 'Form',
  props: {
    model: {
      type: Object as PropType<Recordable>,
      default: () => ({})
    },
    schema: {
      type: Array as PropType<FormSchema[]>,
      default: () => []
    }
  },
  emits: ['register'],
  setup(props, { emit }) {
    const initialModel = { ...props.model }
    const formModel = reactive<Recordable>({ ...props.model })
    const resetFields = vi.fn(() => {
      Object.keys(formModel).forEach((key) => delete formModel[key])
      Object.assign(formModel, initialModel)
    })
    const formExpose = {
      formModel,
      setValues: (values: Recordable) => Object.assign(formModel, values),
      setProps: vi.fn(),
      setSchema: vi.fn(),
      delSchema: vi.fn(),
      addSchema: vi.fn()
    }
    const elFormExpose = {
      validate: vi.fn((callback: (valid: boolean) => void) => callback(true)),
      resetFields
    }

    activeForm = {
      formModel,
      resetFields,
      schema: () => props.schema
    }

    onMounted(() => emit('register', formExpose, elFormExpose))

    return () =>
      h(
        'form',
        {
          'data-testid': 'form-stub',
          onSubmit: (event: Event) => event.preventDefault()
        },
        props.schema.map((item) => {
          const defaultSlot = item.formItemProps?.slots?.default
          return h('label', { 'data-field': item.field, hidden: item.hidden }, [
            item.label,
            defaultSlot ? defaultSlot(formModel) : h('input', { name: item.field })
          ])
        })
      )
  }
})

const BaseButtonStub = defineComponent({
  name: 'BaseButton',
  inheritAttrs: false,
  props: {
    disabled: Boolean,
    nativeType: {
      type: String as PropType<'button' | 'submit' | 'reset'>,
      default: 'button'
    }
  },
  emits: ['click'],
  setup(props, { emit, slots }) {
    return () =>
      h(
        'button',
        {
          type: props.nativeType,
          disabled: props.disabled,
          onClick: () => emit('click')
        },
        slots.default?.()
      )
  }
})

const mountSearch = (options: {
  schema: FormSchema[]
  model?: Recordable
  showExpand?: boolean
  expandField?: string
}) =>
  mount(Search, {
    props: options,
    global: {
      stubs: {
        Form: FormStub,
        BaseButton: BaseButtonStub
      }
    }
  })

describe('Search behavior contract', () => {
  it('emits the existing field names and model values while removing only empty values', async () => {
    const wrapper = mountSearch({
      schema: [
        { field: 'keyword', label: '关键字', component: 'Input' },
        { field: 'severity', label: '严重程度', component: 'Select' },
        { field: 'empty', label: '空值', component: 'Input' },
        { field: 'count', label: '数量', component: 'InputNumber' },
        { field: 'enabled', label: '启用', component: 'Switch' }
      ],
      model: {
        keyword: 'asset.example',
        severity: 'high',
        empty: '',
        count: 0,
        enabled: false
      }
    })

    await nextTick()
    await wrapper.findAll('button')[0].trigger('click')

    await vi.waitFor(() => {
      expect(wrapper.emitted('search')).toEqual([
        [
          {
            keyword: 'asset.example',
            severity: 'high',
            count: 0,
            enabled: false
          }
        ]
      ])
    })
  })

  it('resets through the existing form API and emits the reset model', async () => {
    const wrapper = mountSearch({
      schema: [{ field: 'keyword', label: '关键字', component: 'Input' }],
      model: { keyword: 'baseline' }
    })

    await nextTick()
    await (wrapper.vm as unknown as { setValues: (data: Recordable) => Promise<void> }).setValues({
      keyword: 'changed'
    })
    await wrapper.findAll('button')[1].trigger('click')

    expect(activeForm?.resetFields).toHaveBeenCalledOnce()
    await vi.waitFor(() => {
      expect(wrapper.emitted('reset')).toEqual([[{ keyword: 'baseline' }]])
    })
  })

  it('keeps the existing Enter behavior by preventing native submit without emitting search', async () => {
    const wrapper = mountSearch({
      schema: [{ field: 'keyword', label: '关键字', component: 'Input' }],
      model: { keyword: 'asset.example' }
    })

    await wrapper.get('[data-testid="form-stub"]').trigger('submit')

    expect(wrapper.emitted('search')).toBeUndefined()
  })

  it('starts expanded, collapses from expandField onward, and retains advanced values', async () => {
    const wrapper = mountSearch({
      schema: [
        { field: 'keyword', label: '关键字', component: 'Input' },
        { field: 'sid', label: 'SID', component: 'Input' },
        { field: 'sourceIp', label: '源 IP', component: 'Input' }
      ],
      model: { keyword: 'scan', sid: '1001', sourceIp: '10.0.0.1' },
      showExpand: true,
      expandField: 'sid'
    })

    await nextTick()
    expect(activeForm?.schema().find((item) => item.field === 'sid')?.hidden).not.toBe(true)

    await wrapper.findAll('button')[2].trigger('click')
    await nextTick()

    expect(activeForm?.schema().find((item) => item.field === 'keyword')?.hidden).not.toBe(true)
    expect(activeForm?.schema().find((item) => item.field === 'sid')?.hidden).toBe(true)
    expect(activeForm?.schema().find((item) => item.field === 'sourceIp')?.hidden).toBe(true)

    await wrapper.findAll('button')[0].trigger('click')
    await vi.waitFor(() => {
      expect(wrapper.emitted('search')?.[0]).toEqual([
        { keyword: 'scan', sid: '1001', sourceIp: '10.0.0.1' }
      ])
    })
  })

  it('exposes the TrustGrid query-bar surface and visible applied advanced-condition count', async () => {
    const wrapper = mountSearch({
      schema: [
        { field: 'keyword', label: '关键字', component: 'Input' },
        { field: 'sid', label: 'SID', component: 'Input' },
        { field: 'sourceIp', label: '源 IP', component: 'Input' }
      ],
      model: { keyword: 'scan', sid: '1001', sourceIp: '' },
      showExpand: true,
      expandField: 'sid'
    })

    await nextTick()

    expect(wrapper.get('[data-testid="trustgrid-search"]').attributes('role')).toBe('search')
    expect(wrapper.get('[data-testid="search-applied-count"]').text()).toBe('1')
  })

  it('does not count empty advanced collections while preserving emitted model values', async () => {
    const wrapper = mountSearch({
      schema: [
        { field: 'keyword', label: '关键字', component: 'Input' },
        { field: 'sid', label: 'SID', component: 'Input' },
        { field: 'tags', label: '标签', component: 'Select' },
        { field: 'metadata', label: '元数据', component: 'Input' }
      ],
      model: {
        keyword: 'scan',
        sid: '1001',
        tags: [],
        metadata: {}
      },
      showExpand: true,
      expandField: 'sid'
    })

    await nextTick()

    expect(wrapper.get('[data-testid="search-applied-count"]').text()).toBe('1')

    await wrapper.findAll('button')[0].trigger('click')
    await vi.waitFor(() => {
      expect(wrapper.emitted('search')?.[0]).toEqual([{ keyword: 'scan', sid: '1001', tags: [] }])
    })
  })
})

describe('Traffic query presentation contract', () => {
  it('keeps the time-range v-model values and update event unchanged', async () => {
    const wrapper = mount(TrafficTimeRangePicker, {
      props: { modelValue: ['2026-07-19 10:00:00', '2026-07-19 11:00:00'] }
    })

    wrapper
      .getComponent(ElDatePicker)
      .vm.$emit('update:modelValue', ['2026-07-19 09:00:00', '2026-07-19 12:00:00'])
    await nextTick()

    expect(wrapper.emitted('update:modelValue')).toEqual([
      [['2026-07-19 09:00:00', '2026-07-19 12:00:00']]
    ])
  })

  it('toggles advanced filters locally and shows a count derived from the current model', async () => {
    const wrapper = mount(TrafficQueryBar, {
      props: {
        model: {
          timeRange: ['2026-07-19 10:00:00', '2026-07-19 11:00:00'],
          severity: '',
          sid: '1001'
        },
        advancedOpen: true
      },
      slots: {
        primary: '<label>时间范围</label>',
        advanced: '<label data-testid="traffic-advanced-field">SID</label>'
      }
    })

    expect(wrapper.get('[data-testid="traffic-applied-count"]').text()).toBe('2')
    expect(wrapper.get('[data-testid="traffic-advanced-field"]').isVisible()).toBe(true)

    await wrapper.get('[data-testid="traffic-query-toggle"]').trigger('click')

    expect(wrapper.get('[data-testid="traffic-query-toggle"]').attributes('aria-expanded')).toBe(
      'false'
    )
    expect(wrapper.get('.traffic-query-advanced-panel').attributes('style')).toContain(
      'display: none'
    )
  })
})

describe('Form disabled-reason presentation hooks', () => {
  it('renders optional disabled reasons without changing option values', async () => {
    const { useRenderSelect } = await import('@/components/Form/src/components/useRenderSelect')
    const [option] =
      useRenderSelect().renderSelectOptions({
        field: 'severity',
        component: 'Select',
        componentProps: {
          options: [
            {
              label: '严重',
              value: 'high',
              disabled: true,
              disabledReason: '当前数据源不支持此条件'
            }
          ]
        }
      }) ?? []
    const renderedSlots = (option.children as { default: () => unknown }).default()
    const optionSlots = Array.isArray(renderedSlots) ? renderedSlots[0] : renderedSlots
    const slotContent = (optionSlots as { default: () => unknown }).default()
    const contentWrapper = mount(
      defineComponent({
        setup: () => () => h('div', [slotContent as VNode])
      })
    )

    expect(option.props?.value).toBe('high')
    expect(option.props).not.toHaveProperty('disabledReason')
    expect(contentWrapper.text()).toContain('当前数据源不支持此条件')
  })

  it('strips canonical and aliased disabled reasons without changing option props', async () => {
    const { useRenderSelect } = await import('@/components/Form/src/components/useRenderSelect')
    const [option] =
      useRenderSelect().renderSelectOptions({
        field: 'severity',
        component: 'Select',
        componentProps: {
          props: {
            disabledReason: 'unavailableReason'
          },
          options: [
            {
              label: '严重',
              value: 'high',
              disabled: true,
              disabledReason: '默认禁用原因',
              unavailableReason: '当前数据源不支持此条件'
            }
          ]
        }
      }) ?? []

    expect(option.props?.label).toBe('严重')
    expect(option.props?.value).toBe('high')
    expect(option.props?.disabled).toBe(true)
    expect(option.props).not.toHaveProperty('disabledReason')
    expect(option.props).not.toHaveProperty('unavailableReason')
  })
})
