export interface TrafficPage<T> {
  total: number
  list: T[]
  page: number
  pageSize: number
}
