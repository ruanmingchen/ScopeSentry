import type { TechnicalContentOptions } from '../types'

export const setIndex = (reserveIndex: boolean, index: number, size: number, current: number) => {
  const newIndex = index + 1
  if (reserveIndex) {
    return size * (current - 1) + newIndex
  } else {
    return newIndex
  }
}

export const getTechnicalContentClasses = (options: TechnicalContentOptions) => {
  return [
    'tg-technical-content',
    options.mono ? 'tg-technical-content--mono' : '',
    options.ellipsis ? 'tg-technical-content--ellipsis' : '',
    options.tooltip ? 'tg-technical-content--tooltip' : '',
    options.copyable ? 'tg-technical-content--copyable' : ''
  ].filter(Boolean)
}
