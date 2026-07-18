import type { EChartsOption } from 'echarts'

import type {
  TrafficDailyStatistic,
  TrafficLoginAnalysis,
  TrafficMetricBucket,
  TrafficSourceSummary,
  TrafficTrendPoint
} from '@/api/traffic/types/analytics'

const axisLabelColor = '#94a3b8'
const splitLineColor = 'rgba(148, 163, 184, 0.16)'

const cartesianGrid = {
  left: 24,
  right: 24,
  top: 44,
  bottom: 20,
  containLabel: true
}

const categoryAxis = (data: string[]) => ({
  type: 'category' as const,
  data: [...data],
  boundaryGap: true,
  axisLine: { lineStyle: { color: splitLineColor } },
  axisTick: { show: false },
  axisLabel: { color: axisLabelColor }
})

const valueAxis = () => ({
  type: 'value' as const,
  minInterval: 1,
  axisLine: { show: false },
  axisTick: { show: false },
  axisLabel: { color: axisLabelColor },
  splitLine: { lineStyle: { color: splitLineColor } }
})

export const buildAlertTrendOption = (points: TrafficTrendPoint[]): EChartsOption => ({
  color: ['#5b8ff9', '#5ad8a6'],
  tooltip: { trigger: 'axis' },
  legend: { top: 4, textStyle: { color: axisLabelColor } },
  grid: { ...cartesianGrid },
  xAxis: categoryAxis(points.map((point) => point.bucketStart)),
  yAxis: valueAxis(),
  series: [
    {
      name: 'Alerts',
      type: 'line',
      smooth: true,
      symbol: 'none',
      data: points.map((point) => point.alertCount)
    },
    {
      name: 'Sources',
      type: 'line',
      smooth: true,
      symbol: 'none',
      data: points.map((point) => point.sourceCount)
    }
  ]
})

export const buildSourceTopOption = (rows: TrafficSourceSummary[]): EChartsOption => ({
  color: ['#5b8ff9'],
  tooltip: { trigger: 'axis', axisPointer: { type: 'shadow' } },
  grid: { ...cartesianGrid },
  xAxis: valueAxis(),
  yAxis: categoryAxis(rows.map((row) => row.sourceIp)),
  series: [
    {
      name: 'Alerts',
      type: 'bar',
      barMaxWidth: 18,
      data: rows.map((row) => row.count)
    }
  ]
})

export const buildLoginStatusOption = (data: TrafficLoginAnalysis): EChartsOption => ({
  color: ['#5ad8a6', '#f4664a', '#f6bd16'],
  tooltip: { trigger: 'item' },
  legend: { bottom: 0, textStyle: { color: axisLabelColor } },
  series: [
    {
      name: 'Authentication status',
      type: 'pie',
      radius: ['48%', '70%'],
      avoidLabelOverlap: true,
      data: [
        { name: 'success', value: data.successCount },
        { name: 'failure', value: data.failureCount },
        { name: 'unknown', value: data.unknownCount }
      ]
    }
  ]
})

export const buildDailyStatisticsOption = (rows: TrafficDailyStatistic[]): EChartsOption => ({
  color: ['#5b8ff9', '#5ad8a6', '#f6bd16'],
  tooltip: { trigger: 'axis' },
  legend: { top: 4, textStyle: { color: axisLabelColor } },
  grid: { ...cartesianGrid },
  xAxis: categoryAxis(rows.map((row) => row.date)),
  yAxis: valueAxis(),
  series: [
    { name: 'Alerts', type: 'bar', data: rows.map((row) => row.alertCount) },
    { name: 'Sources', type: 'line', data: rows.map((row) => row.sourceCount) },
    { name: 'Targets', type: 'line', data: rows.map((row) => row.targetCount) }
  ]
})

export const buildMetricDistributionOption = (
  rows: TrafficMetricBucket[],
  seriesName: string
): EChartsOption => ({
  color: ['#5b8ff9', '#5ad8a6', '#f6bd16', '#e8684a', '#6dc8ec', '#9270ca'],
  tooltip: { trigger: 'item' },
  legend: { bottom: 0, textStyle: { color: axisLabelColor } },
  series: [
    {
      name: seriesName,
      type: 'pie',
      radius: ['42%', '68%'],
      data: rows.map((row) => ({ name: row.label, value: row.count }))
    }
  ]
})
