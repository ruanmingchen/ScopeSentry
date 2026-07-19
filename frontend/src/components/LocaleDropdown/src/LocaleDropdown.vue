<script setup lang="ts">
import { computed, unref } from 'vue'
import { ElDropdown, ElDropdownMenu, ElDropdownItem, ElTooltip } from 'element-plus'
import { useLocaleStore } from '@/store/modules/locale'
import { useLocale } from '@/hooks/web/useLocale'
import { propTypes } from '@/utils/propTypes'
import { useDesign } from '@/hooks/web/useDesign'
import { useI18n } from '@/hooks/web/useI18n'

const { getPrefixCls } = useDesign()

const prefixCls = getPrefixCls('locale-dropdown')

const { t } = useI18n()

const localeLabel = t('setting.localeIcon')

defineProps({
  color: propTypes.string.def('')
})

const localeStore = useLocaleStore()

const langMap = computed(() => localeStore.getLocaleMap)

const currentLang = computed(() => localeStore.getCurrentLocale)

const setLang = (lang: LocaleType) => {
  if (lang === unref(currentLang).lang) return
  // 需要重新加载页面让整个语言多初始化
  window.location.reload()
  localeStore.setCurrentLocale({
    lang
  })
  const { changeLocale } = useLocale()
  changeLocale(lang)
}
</script>

<template>
  <ElTooltip :content="localeLabel" placement="bottom">
    <ElDropdown :class="prefixCls" trigger="click" @command="setLang">
      <button
        type="button"
        class="flex items-center justify-center cursor-pointer border-0 bg-transparent p-0 text-inherit"
        :class="$attrs.class"
        :aria-label="localeLabel"
      >
        <Icon :size="18" icon="scope.utility.language" :color="color" />
      </button>
      <template #dropdown>
        <ElDropdownMenu>
          <ElDropdownItem v-for="item in langMap" :key="item.lang" :command="item.lang">
            {{ item.name }}
          </ElDropdownItem>
        </ElDropdownMenu>
      </template>
    </ElDropdown>
  </ElTooltip>
</template>
