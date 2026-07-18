import request from '@/axios'
import type { TrafficPage } from './types/common'
import type {
  TrafficFlowDetail,
  TrafficFlowListItem,
  TrafficFlowSearchRequest
} from './types/flows'

export interface TrafficFlowDetailParams {
  flowTime: string
  txPage: number
  txPageSize: number
}

export const searchTrafficFlows = (
  data: TrafficFlowSearchRequest,
  feedback: RequestFeedback = 'default'
): Promise<IResponse<TrafficPage<TrafficFlowListItem>>> =>
  request.post<TrafficPage<TrafficFlowListItem>>({
    url: '/api/traffic/flows/search',
    data,
    feedback
  })

export const getTrafficFlowDetail = (
  flowId: number,
  params: TrafficFlowDetailParams,
  feedback: RequestFeedback = 'default'
): Promise<IResponse<TrafficFlowDetail>> =>
  request.get<TrafficFlowDetail>({
    url: `/api/traffic/flows/${flowId}`,
    params,
    feedback
  })
