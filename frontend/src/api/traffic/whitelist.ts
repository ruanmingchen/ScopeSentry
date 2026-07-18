import request from '@/axios'
import type { TrafficWhitelistPage, TrafficWhitelistQuery } from './types/whitelist'

export const searchTrafficWhitelists = (
  data: TrafficWhitelistQuery,
  feedback: RequestFeedback = 'default'
): Promise<IResponse<TrafficWhitelistPage>> =>
  request.post<TrafficWhitelistPage>({
    url: '/api/traffic/whitelists/search',
    data,
    feedback
  })
