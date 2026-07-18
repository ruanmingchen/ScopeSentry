import request from '@/axios'
import type { TrafficBlockPage, TrafficBlockSearchRequest } from './types/response'

type TrafficBlockSearch = (
  data: TrafficBlockSearchRequest,
  feedback?: RequestFeedback
) => Promise<IResponse<TrafficBlockPage>>

const search =
  (url: string): TrafficBlockSearch =>
  (data, feedback = 'default') =>
    request.post<TrafficBlockPage>({ url, data, feedback })

export const searchTrafficBlocks = search('/api/traffic/blocks/search')
export const searchActiveTrafficBlocks = search('/api/traffic/blocks/active/search')
export const searchTrafficBlockHistory = search('/api/traffic/blocks/history/search')
