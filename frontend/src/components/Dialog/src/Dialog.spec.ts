import { mount } from '@vue/test-utils'
import { defineComponent, h, nextTick } from 'vue'
import type { PropType } from 'vue'
import { describe, expect, it, vi } from 'vitest'
import Dialog from './Dialog.vue'

vi.mock('@/hooks/web/useI18n', () => ({
  useI18n: () => ({
    t: (key: string) =>
      ({
        'common.fullscreen': '全屏',
        'common.off': '关闭'
      })[key] ?? key
  })
}))

const ElDialogStub = defineComponent({
  name: 'ElDialog',
  props: {
    modelValue: Boolean,
    fullscreen: Boolean,
    draggable: Boolean,
    destroyOnClose: Boolean,
    lockScroll: Boolean,
    closeOnClickModal: Boolean,
    closeOnPressEscape: {
      type: Boolean,
      default: true
    },
    showClose: Boolean,
    top: String
  },
  emits: ['update:modelValue'],
  setup(props, { emit, slots }) {
    const close = () => emit('update:modelValue', false)
    return () =>
      h(
        'section',
        {
          'data-testid': 'el-dialog-stub',
          'data-visible': String(props.modelValue),
          'data-fullscreen': String(props.fullscreen)
        },
        [
          slots.header?.({ close, titleId: 'dialog-title', titleClass: 'dialog-title' }),
          slots.default?.(),
          slots.footer?.()
        ]
      )
  }
})

const ElScrollbarStub = defineComponent({
  name: 'ElScrollbar',
  setup:
    (_, { slots }) =>
    () =>
      h('div', { 'data-testid': 'dialog-scrollbar' }, slots.default?.())
})

const ElTooltipStub = defineComponent({
  name: 'ElTooltip',
  props: { content: String, placement: String },
  setup:
    (props, { slots }) =>
    () =>
      h('span', { 'data-tooltip': props.content }, slots.default?.())
})

const IconStub = defineComponent({
  name: 'Icon',
  inheritAttrs: false,
  props: {
    icon: String,
    label: String,
    decorative: Boolean,
    size: [String, Number] as PropType<string | number>
  },
  setup: (props) => () =>
    h('i', {
      'data-icon': props.icon,
      'data-decorative': String(props.decorative)
    })
})

const mountDialog = (options: Parameters<typeof mount<typeof Dialog>>[1] = {}) =>
  mount(Dialog, {
    ...options,
    global: {
      ...options.global,
      stubs: {
        ElDialog: ElDialogStub,
        ElScrollbar: ElScrollbarStub,
        ElTooltip: ElTooltipStub,
        Icon: IconStub,
        ...options.global?.stubs
      }
    }
  })

describe('Dialog compatibility contract', () => {
  it('preserves dialog props, Escape behavior, content slots, and caller-owned actions', async () => {
    const cancel = vi.fn()
    const confirm = vi.fn()
    const wrapper = mountDialog({
      props: {
        modelValue: true,
        title: '默认标题',
        fullscreen: true,
        maxHeight: 480
      },
      slots: {
        title: () => h('strong', { 'data-testid': 'dialog-title' }, '自定义标题'),
        default: () => h('p', { 'data-testid': 'dialog-content' }, '对话框内容'),
        footer: () => [
          h('button', { 'data-testid': 'cancel', onClick: () => cancel('cancel-payload') }, '取消'),
          h(
            'button',
            { 'data-testid': 'confirm', onClick: () => confirm('confirm-payload') },
            '确定'
          )
        ]
      }
    })
    const dialog = wrapper.getComponent(ElDialogStub)

    expect(dialog.props()).toMatchObject({
      modelValue: true,
      fullscreen: false,
      draggable: true,
      destroyOnClose: true,
      lockScroll: true,
      closeOnClickModal: false,
      closeOnPressEscape: true,
      showClose: false,
      top: '0'
    })
    expect(wrapper.get('[data-testid="dialog-title"]').text()).toBe('自定义标题')
    expect(wrapper.get('[data-testid="dialog-content"]').text()).toBe('对话框内容')

    await wrapper.get('[data-testid="cancel"]').trigger('click')
    await wrapper.get('[data-testid="confirm"]').trigger('click')

    expect(cancel).toHaveBeenCalledWith('cancel-payload')
    expect(confirm).toHaveBeenCalledWith('confirm-payload')
  })

  it('names the fullscreen control and preserves two-way fullscreen behavior', async () => {
    const wrapper = mountDialog({
      props: { modelValue: true, fullscreen: true }
    })
    const dialog = wrapper.getComponent(ElDialogStub)
    const enterButton = wrapper.get('button[aria-label="全屏"]')

    expect(enterButton.attributes('type')).toBe('button')
    expect(wrapper.find('[data-tooltip="全屏"]').exists()).toBe(true)
    expect(enterButton.find('[data-icon="scope.utility.fullscreen-enter"]').exists()).toBe(true)

    await enterButton.trigger('click')
    expect(dialog.props('fullscreen')).toBe(true)

    const exitButton = wrapper.get('button[aria-label="退出全屏"]')
    expect(wrapper.find('[data-tooltip="退出全屏"]').exists()).toBe(true)
    expect(exitButton.find('[data-icon="scope.utility.fullscreen-exit"]').exists()).toBe(true)

    await exitButton.trigger('click')
    expect(dialog.props('fullscreen')).toBe(false)
  })

  it('emits the existing close update and restores focus to the opening trigger', async () => {
    const trigger = document.createElement('button')
    trigger.textContent = '打开对话框'
    document.body.appendChild(trigger)
    trigger.focus()
    const updateModelValue = vi.fn()
    const wrapper = mountDialog({
      attachTo: document.body,
      props: { modelValue: false },
      attrs: { 'onUpdate:modelValue': updateModelValue }
    })

    await wrapper.setProps({ modelValue: true })
    const closeButton = wrapper.get('button[aria-label="关闭"]')
    expect(closeButton.attributes('type')).toBe('button')
    expect(wrapper.find('[data-tooltip="关闭"]').exists()).toBe(true)
    expect(closeButton.find('[data-icon="scope.action.close"]').exists()).toBe(true)
    ;(closeButton.element as HTMLElement).focus()
    expect(document.activeElement).toBe(closeButton.element)
    await closeButton.trigger('click')

    expect(updateModelValue).toHaveBeenCalledWith(false)
    await wrapper.setProps({ modelValue: false })
    await nextTick()
    expect(document.activeElement).toBe(trigger)

    wrapper.unmount()
    trigger.remove()
  })
})
