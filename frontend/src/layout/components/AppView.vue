<script lang="ts">
import type { RouteLocationNormalizedLoaded } from 'vue-router'

export const getRouteViewKey = (
  route: Pick<RouteLocationNormalizedLoaded, 'name' | 'path' | 'fullPath'>
) => (route.name === 'Asset-Information' ? route.path : route.fullPath)
</script>

<script setup lang="ts">
import { useTagsViewStore } from '@/store/modules/tagsView'
import { useAppStore } from '@/store/modules/app'
import { Footer } from '@/components/Footer'
import { computed } from 'vue'

const appStore = useAppStore()

const layout = computed(() => appStore.getLayout)

const fixedHeader = computed(() => appStore.getFixedHeader)

const footer = computed(() => appStore.getFooter)

const tagsViewStore = useTagsViewStore()

const getCaches = computed((): string[] => {
  return tagsViewStore.getCachedViews
})

const tagsView = computed(() => appStore.getTagsView)
</script>

<template>
  <section
    :class="[
      'v-app-view p-[var(--tg-shell-gutter)] w-[calc(100%-var(--tg-shell-gutter)-var(--tg-shell-gutter))] bg-[var(--app-content-bg-color)] dark:bg-[var(--el-bg-color)]',
      {
        '!min-h-[calc(100%-var(--tg-shell-gutter)-var(--tg-shell-gutter)-var(--app-footer-height))]':
          (fixedHeader &&
            (layout === 'classic' || layout === 'topLeft' || layout === 'top') &&
            footer) ||
          (!tagsView && layout === 'top' && footer),

        '!min-h-[calc(100%-var(--tg-shell-gutter)-var(--tg-shell-gutter)-var(--app-footer-height)-var(--tags-view-height))]':
          tagsView && layout === 'top' && footer,

        '!min-h-[calc(100%-var(--tags-view-height)-var(--tg-shell-gutter)-var(--tg-shell-gutter)-var(--top-tool-height)-var(--app-footer-height))]':
          !fixedHeader && layout === 'classic' && footer,

        '!min-h-[calc(100%-var(--tags-view-height)-var(--tg-shell-gutter)-var(--tg-shell-gutter)-var(--app-footer-height))]':
          !fixedHeader && layout === 'topLeft' && footer,

        // '!min-h-[calc(100%-var(--tg-shell-gutter)-var(--tg-shell-gutter)-var(--app-footer-height)-var(--tags-view-height)-var(--top-tool-height))]':
        //   !fixedHeader && layout === 'top' && footer,

        '!min-h-[calc(100%-var(--app-footer-height)-var(--tg-shell-gutter)-var(--tg-shell-gutter))]':
          fixedHeader && layout === 'cutMenu' && footer,

        '!min-h-[calc(100%-var(--app-footer-height)-var(--tg-shell-gutter)-var(--tg-shell-gutter)-var(--tags-view-height))]':
          !fixedHeader && layout === 'cutMenu' && footer
      }
    ]"
  >
    <router-view>
      <template #default="{ Component, route }">
        <keep-alive :include="getCaches">
          <component :is="Component" :key="getRouteViewKey(route)" />
        </keep-alive>
      </template>
    </router-view>
  </section>
  <Footer v-if="footer" />
</template>

<style lang="less" scoped>
.v-app-view {
  background-color: var(--tg-canvas-bg);
}
</style>
