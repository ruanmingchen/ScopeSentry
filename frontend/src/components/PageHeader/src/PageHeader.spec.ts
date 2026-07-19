import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import ContentWrap from '../../ContentWrap/src/ContentWrap.vue'
import PageHeader from './PageHeader.vue'

describe('PageHeader', () => {
  it('renders the title as the page heading with optional supporting metadata', () => {
    const wrapper = mount(PageHeader, {
      props: {
        title: '流量威胁告警',
        description: '审查当前设备检测到的网络事件',
        meta: '最后更新 12:30'
      }
    })

    expect(wrapper.get('h1').text()).toBe('流量威胁告警')
    expect(wrapper.get('[class$="page-header__description"]').text()).toBe(
      '审查当前设备检测到的网络事件'
    )
    expect(wrapper.get('[class$="page-header__meta"]').text()).toBe('最后更新 12:30')
  })

  it('omits optional supporting metadata when it is not provided', () => {
    const wrapper = mount(PageHeader, {
      props: { title: '统一资产中心' }
    })

    expect(wrapper.find('[class$="page-header__description"]').exists()).toBe(false)
    expect(wrapper.find('[class$="page-header__meta"]').exists()).toBe(false)
  })

  it('keeps breadcrumb and supporting content before the right-aligned actions', () => {
    const wrapper = mount(PageHeader, {
      props: { title: '扫描任务' },
      slots: {
        breadcrumb: '<nav data-slot="breadcrumb">资产 / 扫描</nav>',
        default: '<span data-slot="default">项目 A</span>',
        actions: '<button data-slot="actions">新建任务</button>'
      }
    })

    const slotOrder = wrapper
      .findAll('[data-slot]')
      .map((slotWrapper) => slotWrapper.attributes('data-slot'))

    expect(slotOrder).toEqual(['breadcrumb', 'default', 'actions'])
    expect(
      wrapper
        .get('[class$="page-header__actions"]')
        .classes()
        .some((className) => className.endsWith('page-header__actions'))
    ).toBe(true)
  })

  it('uses a flat header surface by default and makes the divider opt-in', () => {
    const flat = mount(PageHeader, {
      props: { title: '运营概览' }
    })
    const bordered = mount(PageHeader, {
      props: { title: '运营概览', bordered: true }
    })

    expect(flat.element.tagName).toBe('HEADER')
    expect(flat.find('.el-card').exists()).toBe(false)
    expect(flat.classes().some((className) => className.endsWith('page-header--bordered'))).toBe(
      false
    )
    expect(flat.attributes('style') ?? '').not.toContain('box-shadow')
    expect(
      bordered.classes().some((className) => className.endsWith('page-header--bordered'))
    ).toBe(true)
  })

  it('adapts the existing ContentWrap page API without dropping its slots', () => {
    const wrapper = mount(ContentWrap, {
      props: {
        title: '策略白名单',
        message: '管理不参与检测的信任条件'
      },
      slots: {
        header: '<button data-slot="legacy-actions">新建白名单</button>',
        default: '<div data-slot="legacy-body">白名单表格</div>'
      }
    })

    expect(wrapper.get('h1').text()).toBe('策略白名单')
    expect(wrapper.get('[class$="page-header__description"]').text()).toBe(
      '管理不参与检测的信任条件'
    )
    expect(wrapper.get('[class$="page-header__actions"] [data-slot="legacy-actions"]').text()).toBe(
      '新建白名单'
    )
    expect(wrapper.get('[data-slot="legacy-body"]').text()).toBe('白名单表格')
  })

  it('keeps titleless ContentWrap usage in its existing card container', () => {
    const wrapper = mount(ContentWrap, {
      slots: {
        default: '<div data-slot="legacy-body">扫描结果</div>'
      }
    })

    expect(wrapper.find('.el-card').exists()).toBe(true)
    expect(wrapper.get('[data-slot="legacy-body"]').text()).toBe('扫描结果')
  })
})
