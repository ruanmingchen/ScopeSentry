export interface TrafficAnalyticsRequest {
  beginTime: string
  endTime: string
  limit: number
}

export interface TrafficAnalyticsMeta {
  beginTime: string
  endTime: string
  dataAsOf: string
  source: string
  degradedItems: string[]
}

export interface TrafficTrendPoint {
  bucketStart: string
  alertCount: number
  sourceCount: number
}

export interface TrafficSourceSummary {
  sourceIp: string
  location: string
  count: number
  topThreat?: string
}

export interface TrafficLatestAlert {
  id: number
  occurredAt: string
  severity: string
  threatType: string
  sourceIp: string
  destinationIp: string
  destinationPort: number
  sid: number
  flowId: number
  transactionId: number
}

export interface TrafficOverview extends TrafficAnalyticsMeta {
  todayAlertCount: number
  activeSourceCount: number
  activeRuleCount: number
  trend: TrafficTrendPoint[]
  topSources: TrafficSourceSummary[]
  latestAlerts: TrafficLatestAlert[]
}

export interface TrafficWorkbenchPoint {
  date: string
  count: number
}

export interface TrafficWorkbenchKPI extends TrafficAnalyticsMeta {
  todayAlertTotal?: number
  dailyTrend: TrafficWorkbenchPoint[]
}

export interface TrafficDispositionItem {
  id: number
  sourceIp: string
  location?: string
  policyName?: string
  startedAt: string
  endsAt: string
  alertId: number
  status: string
}

export interface TrafficLatestDisposition extends TrafficAnalyticsMeta {
  rows: TrafficDispositionItem[]
  total: number
}

export interface TrafficSourceProfile {
  sourceIp: string
  location: string
  networkZone: string
  alertCount: number
  topThreat?: string
  assetMatched: boolean
  assetRef?: string
}

export interface TrafficSourceProfiles extends TrafficAnalyticsMeta {
  rows: TrafficSourceProfile[]
  total?: number
  isTopN: boolean
  limit: number
}

export interface TrafficLoginAttempt {
  transactionId: number
  occurredAt: string
  username: string
  protocol: string
  authenticationStatus: string
}

export interface TrafficProtocolSupport {
  protocol: string
  supported: boolean
}

export interface TrafficLoginAnalysis extends TrafficAnalyticsMeta {
  totalAttempts: number
  successCount: number
  failureCount: number
  unknownCount: number
  attempts: TrafficLoginAttempt[]
  protocols: TrafficProtocolSupport[]
}

export interface TrafficDailyStatistic {
  date: string
  alertCount: number
  sourceCount: number
  targetCount: number
}

export interface TrafficMetricBucket {
  key: string
  label: string
  count: number
}

export interface TrafficRankedMetric {
  metricCode: string
  key: string
  label: string
  count: number
}

export interface TrafficMetricDefinition {
  metricCode: string
  label: string
  unit: string
  definition: string
}

export interface TrafficStatisticsReport extends TrafficAnalyticsMeta {
  dailyStatistics: TrafficDailyStatistic[]
  severityDistribution: TrafficMetricBucket[]
  topRules: TrafficRankedMetric[]
  topSources: TrafficRankedMetric[]
  threatDistribution: TrafficMetricBucket[]
  metricDefinitions: TrafficMetricDefinition[]
  limit: number
}
