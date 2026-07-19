import type { RouteMeta } from 'vue-router'
import { ElTooltip } from 'element-plus'
import { Icon } from '@/components/Icon'
import { useI18n } from '@/hooks/web/useI18n'
import { getMenuLabel } from '../helper'

type MenuTitleOptions = {
  collapse?: boolean
}

export const useRenderMenuTitle = () => {
  const renderMenuTitle = (meta: RouteMeta, options: MenuTitleOptions = {}) => {
    const { t } = useI18n()
    const title = t(getMenuLabel({ meta }))
    const icon = meta.icon

    if (options.collapse) {
      return [
        <ElTooltip content={title} placement="right">
          <Icon
            icon={icon || 'scope.utility.info'}
            size={20}
            decorative={false}
            label={title}
            aria-label={title}
            data-menu-title-trigger
          ></Icon>
        </ElTooltip>,
        <span class="v-menu__title" aria-hidden="true">
          {title}
        </span>
      ]
    }

    return [
      icon ? <Icon icon={icon} size={20}></Icon> : undefined,
      <span class="v-menu__title">{title}</span>
    ]
  }

  return {
    renderMenuTitle
  }
}
