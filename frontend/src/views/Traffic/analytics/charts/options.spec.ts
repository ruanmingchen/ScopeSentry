import { describe, expect, it } from 'vitest'

import type {
  TrafficDailyStatistic,
  TrafficLoginAnalysis,
  TrafficMetricBucket,
  TrafficSourceSummary,
  TrafficTrendPoint
} from '@/api/traffic/types/analytics'
import {
  buildAlertTrendOption,
  buildDailyStatisticsOption,
  buildLoginStatusOption,
  buildMetricDistributionOption,
  buildSourceTopOption
} from './options'

describe('traffic analytics chart options', () => {
  it('builds the alert trend from the contracted bucket and count fields', () => {
    const points: TrafficTrendPoint[] = [
      { bucketStart: '2026-07-18 10:00:00', alertCount: 12, sourceCount: 4 },
      { bucketStart: '2026-07-18 11:00:00', alertCount: 7, sourceCount: 3 }
    ]
    const before = structuredClone(points)

    const option = buildAlertTrendOption(points) as Record<string, any>

    expect(option.xAxis.data).toEqual(points.map((point) => point.bucketStart))
    expect(option.series).toEqual(
      expect.arrayContaining([
        expect.objectContaining({ data: [12, 7] }),
        expect.objectContaining({ data: [4, 3] })
      ])
    )
    expect(points).toEqual(before)
    expect(buildAlertTrendOption(points)).not.toBe(option)
  })

  it('builds the source ranking from sourceIp and count only', () => {
    const rows: TrafficSourceSummary[] = [
      { sourceIp: '198.51.100.10', location: 'edge-a', count: 9, topThreat: 'scan' },
      { sourceIp: '203.0.113.7', location: 'edge-b', count: 5 }
    ]

    const option = buildSourceTopOption(rows) as Record<string, any>

    expect(option.yAxis.data).toEqual(['198.51.100.10', '203.0.113.7'])
    expect(option.series[0].data).toEqual([9, 5])
  })

  it('limits login status data to success, failure, and unknown', () => {
    const data: TrafficLoginAnalysis = {
      beginTime: '2026-07-18 00:00:00',
      endTime: '2026-07-18 12:00:00',
      dataAsOf: '2026-07-18 12:00:05',
      source: 'network_flow_tx',
      degradedItems: [],
      totalAttempts: 15,
      successCount: 3,
      failureCount: 10,
      unknownCount: 2,
      attempts: [],
      protocols: []
    }

    const option = buildLoginStatusOption(data) as Record<string, any>

    expect(option.series[0].data).toEqual([
      { name: 'success', value: 3 },
      { name: 'failure', value: 10 },
      { name: 'unknown', value: 2 }
    ])
  })

  it('builds daily and metric distributions from their typed inputs', () => {
    const dailyRows: TrafficDailyStatistic[] = [
      { date: '2026-07-17', alertCount: 11, sourceCount: 6, targetCount: 4 }
    ]
    const metricRows: TrafficMetricBucket[] = [
      { key: 'high', label: 'High', count: 8 },
      { key: 'medium', label: 'Medium', count: 3 }
    ]

    const daily = buildDailyStatisticsOption(dailyRows) as Record<string, any>
    const metric = buildMetricDistributionOption(metricRows, 'Severity') as Record<string, any>

    expect(daily.xAxis.data).toEqual(['2026-07-17'])
    expect(daily.series.map((series: { data: number[] }) => series.data)).toEqual([[11], [6], [4]])
    expect(metric.series[0]).toEqual(
      expect.objectContaining({
        name: 'Severity',
        data: [
          { name: 'High', value: 8 },
          { name: 'Medium', value: 3 }
        ]
      })
    )
  })

  it('returns valid empty options', () => {
    const emptyLogin: TrafficLoginAnalysis = {
      beginTime: '',
      endTime: '',
      dataAsOf: '',
      source: '',
      degradedItems: [],
      totalAttempts: 0,
      successCount: 0,
      failureCount: 0,
      unknownCount: 0,
      attempts: [],
      protocols: []
    }

    expect((buildAlertTrendOption([]) as Record<string, any>).series).toBeDefined()
    expect((buildSourceTopOption([]) as Record<string, any>).series).toBeDefined()
    expect((buildLoginStatusOption(emptyLogin) as Record<string, any>).series).toBeDefined()
    expect((buildDailyStatisticsOption([]) as Record<string, any>).series).toBeDefined()
    expect((buildMetricDistributionOption([], 'Empty') as Record<string, any>).series).toBeDefined()
  })

  it('does not invent fields outside the backend analytics contract', () => {
    const serialized = JSON.stringify([
      buildAlertTrendOption([]),
      buildSourceTopOption([]),
      buildDailyStatisticsOption([]),
      buildMetricDistributionOption([], 'Metric')
    ])

    expect(serialized).not.toMatch(/securityEdges|latitude|longitude|assetCount|heatScore/)
  })
})
