<script lang="tsx">
import { computed, defineComponent, unref, PropType } from 'vue'
import { ElMenu, ElScrollbar } from 'element-plus'
import { useAppStore } from '@/store/modules/app'
import { usePermissionStore } from '@/store/modules/permission'
import { useRenderMenuItem } from './components/useRenderMenuItem'
import { useRouter } from 'vue-router'
import { isUrl } from '@/utils/is'
import { useDesign } from '@/hooks/web/useDesign'
import { resolveActiveMenu, resolveMenuCollapse } from './helper'

const { getPrefixCls } = useDesign()

const prefixCls = getPrefixCls('menu')

export default defineComponent({
  name: 'Menu',
  props: {
    menuSelect: {
      type: Function as PropType<(index: string) => void>,
      default: undefined
    }
  },
  setup(props) {
    const appStore = useAppStore()

    const layout = computed(() => appStore.getLayout)
    const { push, currentRoute } = useRouter()

    const permissionStore = usePermissionStore()

    const menuMode = computed((): 'vertical' | 'horizontal' => {
      // 竖
      const vertical: LayoutType[] = ['classic', 'topLeft', 'cutMenu']

      if (vertical.includes(unref(layout))) {
        return 'vertical'
      } else {
        return 'horizontal'
      }
    })

    const routers = computed(() =>
      unref(layout) === 'cutMenu' ? permissionStore.getMenuTabRouters : permissionStore.getRouters
    )

    const collapse = computed(() => appStore.getCollapse)

    const effectiveCollapse = computed(() => resolveMenuCollapse(unref(layout), unref(collapse)))

    const uniqueOpened = computed(() => appStore.getUniqueOpened)

    const activeMenu = computed(() => {
      return resolveActiveMenu(unref(currentRoute))
    })

    const menuSelect = (index: string) => {
      if (props.menuSelect) {
        props.menuSelect(index)
      }
      // 自定义事件
      if (isUrl(index)) {
        window.open(index)
      } else {
        push(index)
      }
    }

    const renderMenuWrap = () => {
      if (unref(layout) === 'top') {
        return renderMenu()
      } else {
        return <ElScrollbar>{renderMenu()}</ElScrollbar>
      }
    }

    const renderMenu = () => {
      return (
        <ElMenu
          defaultActive={unref(activeMenu)}
          mode={unref(menuMode)}
          collapse={unref(effectiveCollapse)}
          uniqueOpened={unref(layout) === 'top' ? false : unref(uniqueOpened)}
          textColor="var(--left-menu-text-color)"
          activeTextColor="var(--left-menu-text-active-color)"
          onSelect={menuSelect}
        >
          {{
            default: () => {
              const { renderMenuItem } = useRenderMenuItem(
                unref(menuMode),
                unref(effectiveCollapse)
              )
              return renderMenuItem(unref(routers))
            }
          }}
        </ElMenu>
      )
    }

    return () => (
      <div
        id={prefixCls}
        class={[
          `${prefixCls} ${prefixCls}__${unref(menuMode)}`,
          'h-[100%] overflow-hidden flex-col bg-[var(--left-menu-bg-color)]',
          {
            'w-[var(--left-menu-min-width)]': unref(collapse) && unref(layout) !== 'cutMenu',
            'w-[var(--left-menu-max-width)]': !unref(collapse) && unref(layout) !== 'cutMenu'
          }
        ]}
      >
        {renderMenuWrap()}
      </div>
    )
  }
})
</script>

<style lang="less" scoped>
@prefix-cls: ~'@{namespace}-menu';

// .is-active--after {
//   position: absolute;
//   top: 0;
//   right: 0;
//   width: 4px;
//   height: 100%;
//   background-color: var(--el-color-primary);
//   content: '';
// }

.@{prefix-cls} {
  position: relative;
  transition: width var(--transition-time-02);

  :deep(.@{elNamespace}-menu) {
    width: 100%;
    border-right: none;

    .is-active {
      & > .@{elNamespace}-sub-menu__title {
        color: var(--left-menu-text-active-color) !important;
      }
    }

    .@{elNamespace}-sub-menu__title,
    .@{elNamespace}-menu-item {
      border-radius: var(--tg-radius-compact);

      &:hover {
        color: var(--left-menu-text-active-color) !important;
        background-color: rgb(255 255 255 / 6%) !important;
      }

      &:focus-visible {
        outline: 2px solid var(--tg-brand-primary);
        outline-offset: -2px;
      }
    }

    .@{elNamespace}-menu-item.is-active {
      position: relative;
      color: var(--left-menu-text-active-color) !important;
      background-color: rgb(36 107 206 / 28%) !important;

      &:hover {
        background-color: rgb(36 107 206 / 36%) !important;
      }

      &::before {
        position: absolute;
        top: 8px;
        bottom: 8px;
        left: 0;
        width: 3px;
        background-color: var(--tg-brand-primary);
        border-radius: 0 var(--tg-radius-compact) var(--tg-radius-compact) 0;
        content: '';
      }
    }

    .@{elNamespace}-sub-menu.is-active > .@{elNamespace}-sub-menu__title {
      position: relative;
      background-color: rgb(36 107 206 / 28%) !important;

      &::before {
        position: absolute;
        top: 8px;
        bottom: 8px;
        left: 0;
        width: 3px;
        background-color: var(--tg-brand-primary);
        border-radius: 0 var(--tg-radius-compact) var(--tg-radius-compact) 0;
        content: '';
      }
    }

    .@{elNamespace}-menu {
      .@{elNamespace}-sub-menu__title,
      .@{elNamespace}-menu-item:not(.is-active) {
        background-color: rgb(255 255 255 / 3%) !important;
      }
    }
  }

  :deep(.@{elNamespace}-menu--collapse) {
    width: var(--left-menu-min-width);

    & > .is-active,
    & > .is-active > .@{elNamespace}-sub-menu__title {
      position: relative;
      background-color: rgb(36 107 206 / 28%) !important;
    }
  }

  :deep(.horizontal-collapse-transition) {
    .@{prefix-cls}__title {
      display: none;
    }
  }

  &__horizontal {
    height: calc(~'var(--top-tool-height)') !important;
    :deep(.@{elNamespace}-menu--horizontal) {
      width: 120% !important;
      height: calc(~'var(--top-tool-height)');
      border-bottom: none;
      & > .@{elNamespace}-sub-menu.is-active {
        .@{elNamespace}-sub-menu__title {
          border-bottom-color: var(--el-color-primary) !important;
        }
      }

      .@{elNamespace}-menu-item.is-active {
        position: relative;

        &::after {
          display: none !important;
        }
      }

      .@{prefix-cls}__title {
        /* stylelint-disable-next-line */
        max-height: calc(~'var(--top-tool-height) - 2px') !important;
        /* stylelint-disable-next-line */
        line-height: calc(~'var(--top-tool-height) - 2px');
      }
    }
  }
}
</style>

<style lang="less">
@prefix-cls: ~'@{namespace}-menu-popper';

// .is-active--after {
//   position: absolute;
//   top: 0;
//   right: 0;
//   width: 4px;
//   height: 100%;
//   background-color: var(--el-color-primary);
//   content: '';
// }
.@{prefix-cls}--vertical,
.@{prefix-cls}--horizontal {
  .is-active {
    & > .el-sub-menu__title {
      color: var(--left-menu-text-active-color) !important;
    }
  }

  .el-sub-menu__title,
  .el-menu-item {
    border-radius: var(--tg-radius-compact);

    &:hover {
      color: var(--left-menu-text-active-color) !important;
      background-color: rgb(255 255 255 / 6%) !important;
    }

    &:focus-visible {
      outline: 2px solid var(--tg-brand-primary);
      outline-offset: -2px;
    }
  }

  .el-menu-item.is-active {
    position: relative;
    background-color: rgb(36 107 206 / 28%) !important;

    &:hover {
      background-color: rgb(36 107 206 / 36%) !important;
    }

    &::before {
      position: absolute;
      top: 8px;
      bottom: 8px;
      left: 0;
      width: 3px;
      background-color: var(--tg-brand-primary);
      border-radius: 0 var(--tg-radius-compact) var(--tg-radius-compact) 0;
      content: '';
    }
  }

  .el-sub-menu.is-active > .el-sub-menu__title {
    position: relative;
    background-color: rgb(36 107 206 / 28%) !important;

    &::before {
      position: absolute;
      top: 8px;
      bottom: 8px;
      left: 0;
      width: 3px;
      background-color: var(--tg-brand-primary);
      border-radius: 0 var(--tg-radius-compact) var(--tg-radius-compact) 0;
      content: '';
    }
  }
}
</style>
