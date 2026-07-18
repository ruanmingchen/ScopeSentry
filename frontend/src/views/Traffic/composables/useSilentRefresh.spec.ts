import { KeepAlive, defineComponent, h, nextTick, ref } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { useSilentRefresh } from './useSilentRefresh'
import type { RefreshMode, SilentRefreshState } from './useSilentRefresh'

const deferred = () => {
  let resolve!: () => void
  const promise = new Promise<void>((done) => {
    resolve = done
  })
  return { promise, resolve }
}

const mountRefresh = (task: (mode: RefreshMode) => Promise<void>) => {
  let state!: SilentRefreshState
  const Harness = defineComponent({
    setup() {
      state = useSilentRefresh({ task })
      return () => h('div')
    }
  })
  const wrapper = mount(Harness)
  return { wrapper, getState: () => state }
}

describe('useSilentRefresh', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    Object.defineProperty(document, 'hidden', { configurable: true, value: false })
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('tracks initial and manual loading independently', async () => {
    const initial = deferred()
    const manual = deferred()
    const task = vi
      .fn<[RefreshMode], Promise<void>>()
      .mockReturnValueOnce(initial.promise)
      .mockReturnValueOnce(manual.promise)
    const { wrapper, getState } = mountRefresh(task)

    await nextTick()
    expect(task).toHaveBeenCalledWith('initial')
    expect(getState().initialLoading.value).toBe(true)
    initial.resolve()
    await flushPromises()
    expect(getState().initialLoading.value).toBe(false)

    const refreshing = getState().refresh()
    expect(task).toHaveBeenLastCalledWith('manual')
    expect(getState().manualRefreshing.value).toBe(true)
    manual.resolve()
    await refreshing
    expect(getState().manualRefreshing.value).toBe(false)

    wrapper.unmount()
  })

  it('runs silently after 60 seconds and schedules again only after completion', async () => {
    const silent = deferred()
    const task = vi
      .fn<[RefreshMode], Promise<void>>()
      .mockResolvedValueOnce(undefined)
      .mockReturnValueOnce(silent.promise)
    const { wrapper, getState } = mountRefresh(task)
    await flushPromises()

    expect(vi.getTimerCount()).toBe(1)
    await vi.advanceTimersByTimeAsync(60_000)
    expect(task).toHaveBeenLastCalledWith('silent')
    expect(getState().silentRefreshing.value).toBe(true)
    expect(vi.getTimerCount()).toBe(0)

    void getState().refresh()
    expect(task).toHaveBeenCalledTimes(2)

    silent.resolve()
    await flushPromises()
    expect(getState().silentRefreshing.value).toBe(false)
    expect(vi.getTimerCount()).toBe(1)

    wrapper.unmount()
  })

  it('clears the timer while hidden and refreshes immediately when visible', async () => {
    const task = vi.fn<[RefreshMode], Promise<void>>().mockResolvedValue(undefined)
    const { wrapper } = mountRefresh(task)
    await flushPromises()
    expect(vi.getTimerCount()).toBe(1)

    Object.defineProperty(document, 'hidden', { configurable: true, value: true })
    document.dispatchEvent(new Event('visibilitychange'))
    expect(vi.getTimerCount()).toBe(0)

    Object.defineProperty(document, 'hidden', { configurable: true, value: false })
    document.dispatchEvent(new Event('visibilitychange'))
    await flushPromises()
    expect(task).toHaveBeenLastCalledWith('silent')
    expect(task).toHaveBeenCalledTimes(2)
    expect(vi.getTimerCount()).toBe(1)

    wrapper.unmount()
  })

  it('pauses on deactivation and refreshes when activated again', async () => {
    const task = vi.fn<[RefreshMode], Promise<void>>().mockResolvedValue(undefined)
    const show = ref(true)
    const Child = defineComponent({
      setup() {
        useSilentRefresh({ task })
        return () => h('div', 'traffic')
      }
    })
    const Parent = defineComponent({
      setup: () => () => h(KeepAlive, null, [show.value ? h(Child) : h('span')])
    })
    const wrapper = mount(Parent)
    await flushPromises()
    expect(task).toHaveBeenCalledTimes(1)
    expect(vi.getTimerCount()).toBe(1)

    show.value = false
    await nextTick()
    expect(vi.getTimerCount()).toBe(0)

    show.value = true
    await nextTick()
    await flushPromises()
    expect(task).toHaveBeenLastCalledWith('silent')
    expect(task).toHaveBeenCalledTimes(2)
    expect(vi.getTimerCount()).toBe(1)

    wrapper.unmount()
  })

  it('cleans up on unmount and ignores later visibility events', async () => {
    const task = vi.fn<[RefreshMode], Promise<void>>().mockResolvedValue(undefined)
    const { wrapper } = mountRefresh(task)
    await flushPromises()
    wrapper.unmount()
    expect(vi.getTimerCount()).toBe(0)

    document.dispatchEvent(new Event('visibilitychange'))
    await flushPromises()
    expect(task).toHaveBeenCalledTimes(1)
  })
})
