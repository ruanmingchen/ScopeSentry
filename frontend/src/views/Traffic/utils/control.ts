import type { ApplyStatus, ControlRequestMeta } from '@/api/traffic/types/control'

export interface ApplyStatusView {
  label: string
  type: 'success' | 'warning' | 'danger' | 'info'
}

export const createControlMeta = (): ControlRequestMeta => ({
  requestId: crypto.randomUUID(),
  idempotencyKey: crypto.randomUUID()
})

export const applyStatusView = (status: ApplyStatus): ApplyStatusView => {
  switch (status) {
    case 'SUBMITTED':
      return { label: '已提交，等待应用', type: 'warning' }
    case 'APPLIED':
      return { label: '已应用', type: 'success' }
    case 'FAILED':
      return { label: '应用失败', type: 'danger' }
    case 'UNKNOWN':
      return { label: '结果未知，需对账', type: 'info' }
    default:
      throw new Error(`Unknown traffic apply status: ${status}`)
  }
}
