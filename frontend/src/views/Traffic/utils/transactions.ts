import type { TrafficTransactionPage } from '@/api/traffic/types/flows'

export const mergeTransactionPages = (
  current: TrafficTransactionPage,
  next: TrafficTransactionPage
): TrafficTransactionPage => {
  const transactions = [...current.transactions]
  const ids = new Set(transactions.map((item) => item.id))
  for (const item of next.transactions) {
    if (ids.has(item.id)) continue
    ids.add(item.id)
    transactions.push(item)
  }
  return { ...next, transactions }
}
