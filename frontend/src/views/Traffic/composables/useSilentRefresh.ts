import { onActivated, onBeforeUnmount, onDeactivated, onMounted, readonly, ref } from 'vue'
import type { Ref } from 'vue'

export type RefreshMode = 'initial' | 'manual' | 'silent'

export interface SilentRefreshOptions {
  task: (mode: RefreshMode) => Promise<void> | void
  intervalMs?: number
}

export interface SilentRefreshState {
  initialLoading: Readonly<Ref<boolean>>
  manualRefreshing: Readonly<Ref<boolean>>
  silentRefreshing: Readonly<Ref<boolean>>
  refresh: () => Promise<void>
}

export const useSilentRefresh = ({
  task,
  intervalMs = 60_000
}: SilentRefreshOptions): SilentRefreshState => {
  const initialLoading = ref(false)
  const manualRefreshing = ref(false)
  const silentRefreshing = ref(false)
  let active = false
  let running = false
  let mounted = false
  let wasDeactivated = false
  let timer: number | undefined

  const clearTimer = () => {
    if (timer === undefined) return
    window.clearTimeout(timer)
    timer = undefined
  }

  const setLoading = (mode: RefreshMode, value: boolean) => {
    if (mode === 'initial') initialLoading.value = value
    if (mode === 'manual') manualRefreshing.value = value
    if (mode === 'silent') silentRefreshing.value = value
  }

  const schedule = () => {
    clearTimer()
    if (!active || document.hidden) return
    timer = window.setTimeout(() => {
      timer = undefined
      void execute('silent').catch(() => undefined)
    }, intervalMs)
  }

  const execute = async (mode: RefreshMode): Promise<void> => {
    if (running) return
    running = true
    setLoading(mode, true)
    try {
      await task(mode)
    } finally {
      setLoading(mode, false)
      running = false
      schedule()
    }
  }

  const stop = () => {
    active = false
    clearTimer()
  }

  const start = (mode: RefreshMode) => {
    active = true
    if (document.hidden && mode !== 'initial') {
      clearTimer()
      return
    }
    void execute(mode).catch(() => undefined)
  }

  const handleVisibilityChange = () => {
    if (!active) return
    if (document.hidden) {
      clearTimer()
      return
    }
    start('silent')
  }

  onMounted(() => {
    mounted = true
    document.addEventListener('visibilitychange', handleVisibilityChange)
    start('initial')
  })

  onActivated(() => {
    active = true
    if (mounted && wasDeactivated) {
      wasDeactivated = false
      start('silent')
    }
  })

  onDeactivated(() => {
    wasDeactivated = true
    stop()
  })

  onBeforeUnmount(() => {
    mounted = false
    stop()
    document.removeEventListener('visibilitychange', handleVisibilityChange)
  })

  return {
    initialLoading: readonly(initialLoading),
    manualRefreshing: readonly(manualRefreshing),
    silentRefreshing: readonly(silentRefreshing),
    refresh: () => execute('manual')
  }
}
