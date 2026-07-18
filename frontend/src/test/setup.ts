import { config } from '@vue/test-utils'

class ResizeObserverStub implements ResizeObserver {
  disconnect(): void {}

  observe(): void {}

  unobserve(): void {}
}

Object.defineProperty(globalThis, 'ResizeObserver', {
  configurable: true,
  value: ResizeObserverStub
})

config.global.stubs = {
  ...config.global.stubs,
  transition: true,
  'transition-group': true
}
