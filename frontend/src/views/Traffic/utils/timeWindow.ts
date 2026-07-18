export type TrafficTimeRange = readonly [string, string]

const MAX_RANGE_MS = 7 * 24 * 60 * 60 * 1000
const LOCAL_TIME_PATTERN = /^(\d{4})-(\d{2})-(\d{2}) (\d{2}):(\d{2}):(\d{2})$/

const pad = (value: number) => String(value).padStart(2, '0')

const formatLocalTime = (date: Date): string =>
  `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(
    date.getHours()
  )}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`

const parseLocalTime = (value: string): Date | null => {
  const match = LOCAL_TIME_PATTERN.exec(value)
  if (!match) return null

  const [, year, month, day, hour, minute, second] = match.map(Number)
  const parsed = new Date(year, month - 1, day, hour, minute, second)
  if (
    parsed.getFullYear() !== year ||
    parsed.getMonth() !== month - 1 ||
    parsed.getDate() !== day ||
    parsed.getHours() !== hour ||
    parsed.getMinutes() !== minute ||
    parsed.getSeconds() !== second
  ) {
    return null
  }
  return parsed
}

const defaultRange = (now: Date): TrafficTimeRange => [
  formatLocalTime(new Date(now.getTime() - MAX_RANGE_MS)),
  formatLocalTime(now)
]

export const normalizeTrafficTimeRange = (
  range: readonly string[],
  now: Date = new Date()
): TrafficTimeRange => {
  if (range.length !== 2) return defaultRange(now)

  const begin = parseLocalTime(range[0])
  const requestedEnd = parseLocalTime(range[1])
  if (!begin || !requestedEnd || begin.getTime() > requestedEnd.getTime()) {
    return defaultRange(now)
  }

  const end = requestedEnd.getTime() > now.getTime() ? new Date(now) : requestedEnd
  if (begin.getTime() > end.getTime()) return defaultRange(now)

  const earliestBegin = new Date(end.getTime() - MAX_RANGE_MS)
  const effectiveBegin = begin.getTime() < earliestBegin.getTime() ? earliestBegin : begin
  return [formatLocalTime(effectiveBegin), formatLocalTime(end)]
}
