import request from '@/axios'
import type {
  TrafficEngine,
  TrafficKnowledgePackage,
  TrafficProtocol,
  TrafficRule,
  TrafficRulePage,
  TrafficRuleSearchRequest,
  TrafficTempRule
} from './types/control'

export const getTrafficProtocolList = (
  feedback: RequestFeedback = 'default'
): Promise<IResponse<TrafficProtocol[]>> =>
  request.get<TrafficProtocol[]>({ url: '/api/traffic/engine/protocols', feedback })

export const getTrafficEngines = (
  feedback: RequestFeedback = 'default'
): Promise<IResponse<TrafficEngine[]>> =>
  request.get<TrafficEngine[]>({ url: '/api/traffic/engine/nodes', feedback })

export const searchTrafficRules = (
  data: TrafficRuleSearchRequest,
  feedback: RequestFeedback = 'default'
): Promise<IResponse<TrafficRulePage>> =>
  request.post<TrafficRulePage>({ url: '/api/traffic/rules/search', data, feedback })

export const getTrafficRule = (
  sid: number,
  feedback: RequestFeedback = 'default'
): Promise<IResponse<TrafficRule>> =>
  request.get<TrafficRule>({ url: `/api/traffic/rules/${sid}`, feedback })

export const getTrafficKnowledgePackages = (
  feedback: RequestFeedback = 'default'
): Promise<IResponse<TrafficKnowledgePackage[]>> =>
  request.get<TrafficKnowledgePackage[]>({
    url: '/api/traffic/knowledge/packages',
    feedback
  })

export const getTrafficTempRules = (
  feedback: RequestFeedback = 'default'
): Promise<IResponse<TrafficTempRule[]>> =>
  request.get<TrafficTempRule[]>({
    url: '/api/traffic/knowledge/temp-rules',
    feedback
  })
