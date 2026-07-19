<script lang="tsx">
import { ElBreadcrumb, ElBreadcrumbItem } from 'element-plus'
import { ref, watch, computed, unref, defineComponent } from 'vue'
import { useRouter } from 'vue-router'
import { usePermissionStore } from '@/store/modules/permission'
import { filterBreadcrumb, getBreadcrumbItemNavigation } from './helper'
import { filter, treeToList } from '@/utils/tree'
import type { RouteLocationNormalizedLoaded } from 'vue-router'
import { useI18n } from '@/hooks/web/useI18n'
import { Icon } from '@/components/Icon'
import { useAppStore } from '@/store/modules/app'
import { useDesign } from '@/hooks/web/useDesign'

const { getPrefixCls } = useDesign()

const prefixCls = getPrefixCls('breadcrumb')

const appStore = useAppStore()

// 面包屑图标
const breadcrumbIcon = computed(() => appStore.getBreadcrumbIcon)

export default defineComponent({
  name: 'Breadcrumb',
  setup() {
    const { currentRoute } = useRouter()

    const { t } = useI18n()

    const levelList = ref<AppRouteRecordRaw[]>([])

    const permissionStore = usePermissionStore()

    const menuRouters = computed(() => {
      const routers = permissionStore.getRouters
      return filterBreadcrumb(routers)
    })

    const getBreadcrumb = () => {
      const currentPath = currentRoute.value.matched.slice(-1)[0].path
      levelList.value = filter<AppRouteRecordRaw>(unref(menuRouters), (node: AppRouteRecordRaw) => {
        return node.path === currentPath
      })
    }

    const renderBreadcrumb = () => {
      const breadcrumbList = treeToList<AppRouteRecordRaw[]>(unref(levelList))
      return breadcrumbList.map((v) => {
        const { to } = getBreadcrumbItemNavigation(v)
        const meta = v.meta
        return (
          <ElBreadcrumbItem to={to} key={v.name}>
            {meta?.icon && breadcrumbIcon.value ? (
              <>
                <Icon icon={meta.icon} size={20} class="v-breadcrumb__icon"></Icon>
                <span class="v-breadcrumb__label">{t(v?.meta?.title || '')}</span>
              </>
            ) : (
              <span class="v-breadcrumb__label">{t(v?.meta?.title || '')}</span>
            )}
          </ElBreadcrumbItem>
        )
      })
    }

    watch(
      () => currentRoute.value,
      (route: RouteLocationNormalizedLoaded) => {
        if (route.path.startsWith('/redirect/')) {
          return
        }
        getBreadcrumb()
      },
      {
        immediate: true
      }
    )

    return () => (
      <ElBreadcrumb
        separator="/"
        class={`${prefixCls} flex items-center h-full ml-[var(--tg-space-2)]`}
      >
        {renderBreadcrumb()}
      </ElBreadcrumb>
    )
  }
})
</script>

<style lang="less" scoped>
@prefix-cls: ~'@{elNamespace}-breadcrumb';

.@{prefix-cls} {
  :deep(&__item) {
    display: flex;
    .@{prefix-cls}__inner {
      display: inline-flex;
      align-items: center;
      max-width: 240px;
      padding: 2px 4px;
      overflow: hidden;
      color: var(--top-header-text-color);
      text-overflow: ellipsis;
      white-space: nowrap;
      border-radius: var(--tg-radius-compact);

      &:hover {
        color: var(--el-color-primary);
      }

      &:focus-visible {
        outline: 2px solid var(--tg-brand-primary);
        outline-offset: 2px;
      }
    }
  }

  :deep(&__item):not(:last-child) {
    .@{prefix-cls}__inner {
      color: var(--top-header-text-color);

      &:hover {
        color: var(--el-color-primary);
      }
    }
  }

  :deep(&__item):last-child {
    .@{prefix-cls}__inner {
      color: var(--el-text-color-placeholder);

      &:hover {
        color: var(--el-text-color-placeholder);
      }
    }
  }

  :deep(&__separator) {
    margin: 0 var(--tg-space-2);
    color: var(--tg-text-tertiary);
  }

  :deep(.v-breadcrumb__icon) {
    flex: 0 0 auto;
    margin-right: var(--tg-space-1);
  }

  :deep(.v-breadcrumb__label) {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}
</style>
