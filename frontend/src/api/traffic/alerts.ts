import request from '@/axios'
import type { TrafficPage } from './types/common'
import type {
  TrafficAlertDetail,
  TrafficAlertListItem,
  TrafficAlertSearchRequest,
  TrafficSourceStatus
} from './types/alerts'

export const searchTrafficAlerts = (
  data: TrafficAlertSearchRequest,
  feedback: RequestFeedback = 'default'
): Promise<IResponse<TrafficPage<TrafficAlertListItem>>> =>
  request.post<TrafficPage<TrafficAlertListItem>>({
    url: '/api/traffic/alerts/search',
    data,
    feedback
  })

export const getTrafficAlertDetail = (
  id: number,
  occurredAt: string,
  feedback: RequestFeedback = 'default'
): Promise<IResponse<TrafficAlertDetail>> =>
  request.get<TrafficAlertDetail>({
    url: `/api/traffic/alerts/${id}`,
    params: { occurredAt },
    feedback
  })

export const getTrafficSourceStatus = (
  feedback: RequestFeedback = 'default'
): Promise<IResponse<TrafficSourceStatus>> =>
  request.get<TrafficSourceStatus>({ url: '/api/traffic/status', feedback })
