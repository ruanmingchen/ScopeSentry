<script lang="tsx">
import { defineComponent, unref, computed, PropType } from 'vue'
import { ElTooltip, ElDropdown, ElDropdownMenu, ElDropdownItem } from 'element-plus'
import type { ComponentSize } from 'element-plus'
import { Icon } from '@/components/Icon'
import { useI18n } from '@/hooks/web/useI18n'
import { useAppStore } from '@/store/modules/app'
import type { TableColumn } from '../types'

const appStore = useAppStore()
const sizeMap = computed(() => appStore.sizeMap)

const { t } = useI18n()

export default defineComponent({
  name: 'TableActions',
  props: {
    columns: {
      type: Array as PropType<TableColumn[]>,
      default: () => []
    }
  },
  emits: ['refresh', 'changSize'],
  setup(_, { emit }) {
    const refresh = () => {
      emit('refresh')
    }

    const changSize = (size: ComponentSize) => {
      emit('changSize', size)
    }

    return () => (
      <>
        <div class="trustgrid-table-actions">
          <ElTooltip content={t('common.refresh')} placement="top">
            <button
              type="button"
              class="trustgrid-table-actions__button"
              aria-label={t('common.refresh')}
              onClick={refresh}
            >
              <Icon
                icon="scope.action.refresh"
                hover-color="var(--el-color-primary)"
                label={t('common.refresh')}
                decorative={false}
              />
            </button>
          </ElTooltip>

          <ElTooltip content={t('common.size')} placement="top">
            <ElDropdown trigger="click" onCommand={changSize}>
              {{
                default: () => {
                  return (
                    <button
                      type="button"
                      class="trustgrid-table-actions__button"
                      aria-label={t('common.size')}
                    >
                      <Icon
                        icon="scope.utility.density"
                        hover-color="var(--el-color-primary)"
                        label={t('common.size')}
                        decorative={false}
                      />
                    </button>
                  )
                },
                dropdown: () => {
                  return (
                    <ElDropdownMenu>
                      {{
                        default: () => {
                          return unref(sizeMap).map((v) => {
                            return (
                              <ElDropdownItem key={v} command={v}>
                                {t(`size.${v}`)}
                              </ElDropdownItem>
                            )
                          })
                        }
                      }}
                    </ElDropdownMenu>
                  )
                }
              }}
            </ElDropdown>
          </ElTooltip>
        </div>
      </>
    )
  }
})
</script>

<style lang="less" scoped>
.trustgrid-table-actions {
  display: flex;
  min-height: 32px;
  align-items: center;
  justify-content: flex-end;
  gap: var(--tg-space-1);

  &__button {
    display: inline-flex;
    width: 28px;
    height: 28px;
    align-items: center;
    justify-content: center;
    padding: 0;
    color: var(--tg-text-secondary);
    cursor: pointer;
    background: transparent;
    border: 0;
    border-radius: var(--tg-radius-control);

    &:hover,
    &:focus-visible {
      color: var(--tg-brand-primary);
      background: var(--tg-brand-subtle);
      outline: none;
    }
  }
}
</style>
