import request from '@/axios'
import type {
  TrafficAnalyticsRequest,
  TrafficLatestDisposition,
  TrafficLoginAnalysis,
  TrafficOverview,
  TrafficSourceProfiles,
  TrafficStatisticsReport,
  TrafficWorkbenchKPI
} from './types/analytics'

export const getTrafficOverview = (
  data: Readonly<TrafficAnalyticsRequest>,
  feedback: RequestFeedback = 'default'
): Promise<IResponse<TrafficOverview>> =>
  request.post<TrafficOverview>({
    url: '/api/traffic/dashboard/overview',
    data,
    feedback
  })

export const getTrafficSourceProfiles = (
  data: Readonly<TrafficAnalyticsRequest>,
  feedback: RequestFeedback = 'default'
): Promise<IResponse<TrafficSourceProfiles>> =>
  request.post<TrafficSourceProfiles>({
    url: '/api/traffic/dashboard/source-profiles',
    data,
    feedback
  })

export const getTrafficLoginAnalysis = (
  data: Readonly<TrafficAnalyticsRequest>,
  feedback: RequestFeedback = 'default'
): Promise<IResponse<TrafficLoginAnalysis>> =>
  request.post<TrafficLoginAnalysis>({
    url: '/api/traffic/dashboard/login-analysis',
    data,
    feedback
  })

export const getTrafficWorkbenchKPI = (
  data: Readonly<TrafficAnalyticsRequest>,
  feedback: RequestFeedback = 'default'
): Promise<IResponse<TrafficWorkbenchKPI>> =>
  request.post<TrafficWorkbenchKPI>({
    url: '/api/traffic/dashboard/workbench-kpi',
    data,
    feedback
  })

export const getTrafficLatestDisposition = (
  data: Readonly<TrafficAnalyticsRequest>,
  feedback: RequestFeedback = 'default'
): Promise<IResponse<TrafficLatestDisposition>> =>
  request.post<TrafficLatestDisposition>({
    url: '/api/traffic/dashboard/latest-disposition',
    data,
    feedback
  })

export const getTrafficStatistics = (
  data: Readonly<TrafficAnalyticsRequest>,
  feedback: RequestFeedback = 'default'
): Promise<IResponse<TrafficStatisticsReport>> =>
  request.post<TrafficStatisticsReport>({
    url: '/api/traffic/dashboard/stats-report',
    data,
    feedback
  })
