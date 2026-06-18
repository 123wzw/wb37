<template>
  <div class="dashboard">
    <div class="system-info-bar">
      <div class="info-item">
        <div class="info-label">主机名</div>
        <div class="info-value">{{ systemInfo.hostname || '-' }}</div>
      </div>
      <div class="info-item">
        <div class="info-label">操作系统</div>
        <div class="info-value">{{ systemInfo.platform || '-' }}</div>
      </div>
      <div class="info-item">
        <div class="info-label">运行时间</div>
        <div class="info-value">{{ formatUptime(systemInfo.uptime) }}</div>
      </div>
      <div class="info-item">
        <div class="info-label">基线样本</div>
        <div class="info-value" :style="{ color: baselines ? '#34d399' : '#f59e0b' }">
          {{ baselines ? baselines.cpu?.sample_count + ' 点' : '学习中...' }}
        </div>
      </div>
      <div class="info-item" v-if="anomaly?.has_any">
        <div class="info-label">状态</div>
        <div class="info-value" style="color: #ef4444; animation: pulse 1s infinite;">
          ⚠️ 检测到异常
        </div>
      </div>
      <div class="info-item">
        <div class="info-label">交互提示</div>
        <div class="info-value" style="color: #60a5fa; font-size: 12px;">
          🖱️ 在图表上拖拽框选分析
        </div>
      </div>
    </div>

    <div class="cards-grid">
      <div class="card" :class="{ 'card-anomaly': anomaly?.cpu }">
        <div class="card-header">
          <span class="card-title">CPU 使用率</span>
          <div class="card-icon cpu-icon">💻</div>
        </div>
        <div class="metric-value" :style="{ color: getCpuColor() }">
          {{ metrics.cpu?.usage_percent?.toFixed(1) || '0.0' }}%
          <span v-if="anomaly?.cpu" class="anomaly-badge">异常</span>
        </div>
        <div class="metric-sub">
          {{ metrics.cpu?.model_name || 'CPU' }}
          <span v-if="baselines?.cpu?.sample_count" class="baseline-info">
            基线 {{ baselines.cpu.median.toFixed(1) }}% ± {{ baselines.cpu.std_dev.toFixed(2) }}
          </span>
        </div>
        <div class="progress-bar">
          <div class="progress-fill cpu-fill" :style="{ width: (metrics.cpu?.usage_percent || 0) + '%' }"></div>
        </div>
        <div v-if="baselines?.cpu?.sample_count" class="threshold-info">
          正常范围: [{{ baselines.cpu.lower.toFixed(1) }}%, {{ baselines.cpu.upper.toFixed(1) }}%]
        </div>
      </div>

      <div class="card" :class="{ 'card-anomaly': anomaly?.memory }">
        <div class="card-header">
          <span class="card-title">内存使用</span>
          <div class="card-icon memory-icon">🧠</div>
        </div>
        <div class="metric-value" :style="{ color: getMemoryColor() }">
          {{ metrics.memory?.used_percent?.toFixed(1) || '0.0' }}%
          <span v-if="anomaly?.memory" class="anomaly-badge">异常</span>
        </div>
        <div class="metric-sub">
          {{ formatBytes(metrics.memory?.used || 0) }} / {{ formatBytes(metrics.memory?.total || 0) }}
          <span v-if="baselines?.memory?.sample_count" class="baseline-info">
            基线 {{ baselines.memory.median.toFixed(1) }}%
          </span>
        </div>
        <div class="progress-bar">
          <div class="progress-fill memory-fill" :style="{ width: (metrics.memory?.used_percent || 0) + '%' }"></div>
        </div>
        <div v-if="baselines?.memory?.sample_count" class="threshold-info">
          正常范围: [{{ baselines.memory.lower.toFixed(1) }}%, {{ baselines.memory.upper.toFixed(1) }}%]
        </div>
      </div>

      <div class="card">
        <div class="card-header">
          <span class="card-title">磁盘使用</span>
          <div class="card-icon disk-icon">💾</div>
        </div>
        <div class="metric-value" :style="{ color: getDiskColor() }">
          {{ metrics.disk?.used_percent?.toFixed(1) || '0.0' }}%
        </div>
        <div class="metric-sub">
          {{ formatBytes(metrics.disk?.used || 0) }} / {{ formatBytes(metrics.disk?.total || 0) }}
        </div>
        <div class="progress-bar">
          <div class="progress-fill disk-fill" :style="{ width: (metrics.disk?.used_percent || 0) + '%' }"></div>
        </div>
      </div>

      <div class="card" :class="{ 'card-anomaly': anomaly?.net_upload || anomaly?.net_download }">
        <div class="card-header">
          <span class="card-title">网络流量</span>
          <div class="card-icon network-icon">🌐</div>
        </div>
        <div style="display: flex; gap: 20px; margin-bottom: 12px;">
          <div>
            <div style="font-size: 12px; color: #64748b;">⬆ 上传 <span v-if="anomaly?.net_upload" class="anomaly-badge-sm">异常</span></div>
            <div style="font-size: 18px; font-weight: 600; color: #a78bfa;">
              {{ (metrics.network?.upload_speed || 0).toFixed(2) }} MB/s
            </div>
            <div v-if="baselines?.net_upload?.sample_count" style="font-size: 11px; color: #64748b;">
              基线 {{ baselines.net_upload.median.toFixed(2) }}
            </div>
          </div>
          <div>
            <div style="font-size: 12px; color: #64748b;">⬇ 下载 <span v-if="anomaly?.net_download" class="anomaly-badge-sm">异常</span></div>
            <div style="font-size: 18px; font-weight: 600; color: #60a5fa;">
              {{ (metrics.network?.download_speed || 0).toFixed(2) }} MB/s
            </div>
            <div v-if="baselines?.net_download?.sample_count" style="font-size: 11px; color: #64748b;">
              基线 {{ baselines.net_download.median.toFixed(2) }}
            </div>
          </div>
        </div>
        <div class="metric-sub">
          已发送 {{ formatBytes(metrics.network?.bytes_sent || 0) }} / 已接收 {{ formatBytes(metrics.network?.bytes_recv || 0) }}
        </div>
      </div>
    </div>

    <div class="cards-grid" style="margin-top: 20px;">
      <div class="card" :class="{ 'card-anomaly': anomaly?.disk_read_speed || anomaly?.disk_write_speed }">
        <div class="card-header">
          <span class="card-title">磁盘 IO 速度</span>
          <div class="card-icon disk-icon">⚡</div>
        </div>
        <div style="display: flex; gap: 20px;">
          <div>
            <div style="font-size: 12px; color: #64748b;">📖 读取 <span v-if="anomaly?.disk_read_speed" class="anomaly-badge-sm">异常</span></div>
            <div style="font-size: 22px; font-weight: 700; color: #f59e0b;">
              {{ (metrics.disk?.read_speed || 0).toFixed(2) }} MB/s
            </div>
            <div v-if="baselines?.disk_read_speed?.sample_count" style="font-size: 11px; color: #64748b;">
              基线 {{ baselines.disk_read_speed.median.toFixed(2) }}
            </div>
          </div>
          <div>
            <div style="font-size: 12px; color: #64748b;">✏️ 写入 <span v-if="anomaly?.disk_write_speed" class="anomaly-badge-sm">异常</span></div>
            <div style="font-size: 22px; font-weight: 700; color: #ef4444;">
              {{ (metrics.disk?.write_speed || 0).toFixed(2) }} MB/s
            </div>
            <div v-if="baselines?.disk_write_speed?.sample_count" style="font-size: 11px; color: #64748b;">
              基线 {{ baselines.disk_write_speed.median.toFixed(2) }}
            </div>
          </div>
        </div>
      </div>
    </div>

    <div class="charts-grid" style="margin-top: 20px;">
      <div class="chart-card">
        <h3>CPU 使用率趋势 <span v-if="baselines?.cpu" class="chart-tag">动态阈值</span> <span class="chart-hint">拖拽框选→分析</span></h3>
        <div ref="cpuChartRef" class="chart-container"></div>
      </div>
      <div class="chart-card">
        <h3>内存使用率趋势 <span v-if="baselines?.memory" class="chart-tag">动态阈值</span> <span class="chart-hint">拖拽框选→分析</span></h3>
        <div ref="memoryChartRef" class="chart-container"></div>
      </div>
      <div class="chart-card">
        <h3>网络速度趋势 <span v-if="baselines?.net_upload" class="chart-tag">动态阈值</span> <span class="chart-hint">拖拽框选→分析</span></h3>
        <div ref="networkChartRef" class="chart-container"></div>
      </div>
      <div class="chart-card">
        <h3>磁盘 IO 趋势 <span v-if="baselines?.disk_read_speed" class="chart-tag">动态阈值</span> <span class="chart-hint">拖拽框选→分析</span></h3>
        <div ref="diskChartRef" class="chart-container"></div>
      </div>
    </div>

    <RangeAnalysis
      :visible="rangeModalVisible"
      :start="rangeStart"
      :end="rangeEnd"
      @close="rangeModalVisible = false"
    />
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import * as echarts from 'echarts'
import { getRealtimeMetrics, getHistoryMetrics } from '../api'
import RangeAnalysis from './RangeAnalysis.vue'

const metrics = ref({ cpu: {}, memory: {}, disk: {}, network: {}, system: {} })
const systemInfo = ref({})
const baselines = ref(null)
const anomaly = ref(null)

const cpuChartRef = ref(null)
const memoryChartRef = ref(null)
const networkChartRef = ref(null)
const diskChartRef = ref(null)

let cpuChart = null
let memoryChart = null
let networkChart = null
let diskChart = null

const historyData = ref([])
const historyTimestamps = ref([])
let pollInterval = null

const rangeModalVisible = ref(false)
const rangeStart = ref(null)
const rangeEnd = ref(null)

const onBrushSelected = (params) => {
  if (!params || !params.batch || !params.batch.length) return
  const b = params.batch[0]
  if (!b.areas || !b.areas.length) return
  const area = b.areas[0]
  if (!area.coordRange) return

  const [startIdx, endIdx] = area.coordRange
  const ts = historyTimestamps.value
  if (!ts.length) return

  const i0 = Math.max(0, Math.floor(startIdx))
  const i1 = Math.min(ts.length - 1, Math.ceil(endIdx))
  if (i1 <= i0) return

  rangeStart.value = new Date(ts[i0])
  rangeEnd.value = new Date(ts[i1])
  rangeModalVisible.value = true

  ;[cpuChart, memoryChart, networkChart, diskChart].forEach(ch => {
    if (ch) ch.dispatchAction({ type: 'brush', areas: [] })
  })
}

const buildSingleSeries = (name, color, data, baseline, upperData, lowerData, anomalyPoints) => {
  const series = [
    {
      name, type: 'line', smooth: true, data,
      lineStyle: { color, width: 2 },
      itemStyle: { color },
      symbol: 'circle', symbolSize: 6,
      areaStyle: {
        color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
          { offset: 0, color: color + '66' },
          { offset: 1, color: color + '0d' }
        ])
      },
      markLine: baseline ? {
        silent: true, symbol: 'none',
        lineStyle: { type: 'dashed', color: '#94a3b8', width: 1 },
        label: { color: '#94a3b8', fontSize: 10 },
        data: [
          { name: '上限', yAxis: baseline.upper, lineStyle: { color: '#ef4444' }, label: { formatter: '上限 ' + baseline.upper.toFixed(1) } },
          { name: '中位数', yAxis: baseline.median, lineStyle: { color: '#f59e0b' }, label: { formatter: '中位 ' + baseline.median.toFixed(1) } },
          { name: '下限', yAxis: baseline.lower, lineStyle: { color: '#10b981' }, label: { formatter: '下限 ' + baseline.lower.toFixed(1) } }
        ]
      } : undefined,
      markPoint: anomalyPoints && anomalyPoints.length > 0 ? {
        symbol: 'pin', symbolSize: 45,
        itemStyle: { color: '#ef4444' },
        label: { color: '#fff', fontSize: 10, formatter: '异常' },
        data: anomalyPoints
      } : undefined
    }
  ]

  if (baseline) {
    series.push({
      name: '阈值带上', type: 'line', data: upperData,
      lineStyle: { opacity: 0 }, stack: 'band', symbol: 'none'
    })
    series.push({
      name: '阈值带下', type: 'line',
      data: lowerData.map((v, i) => Math.max(0, upperData[i] - v)),
      lineStyle: { opacity: 0 },
      areaStyle: { color: 'rgba(59, 130, 246, 0.08)' },
      stack: 'band', symbol: 'none'
    })
  }

  return series
}

const findAnomalyPoints = (values, baseline) => {
  if (!baseline || !baseline.sample_count) return []
  const points = []
  values.forEach((v, i) => {
    if (v > baseline.upper || v < baseline.lower) {
      points.push({ coord: [i, v], value: v.toFixed(2) })
    }
  })
  return points
}

const baseChartOption = () => {
  const lineColor = '#94a3b8'
  const gridColor = '#334155'
  return {
    tooltip: { trigger: 'axis' },
    brush: {
      toolbox: ['lineX', 'clear'],
      xAxisIndex: 0,
      brushLink: 'all',
      throttleType: 'debounce',
      throttleDelay: 300,
      outOfBrush: { colorAlpha: 0.2 }
    },
    toolbox: {
      right: 10,
      top: 0,
      feature: {
        dataZoom: { yAxisIndex: 'none', title: { zoom: '缩放', back: '还原' } },
        restore: { title: '重置' }
      },
      iconStyle: { borderColor: '#64748b' }
    },
    grid: { left: '3%', right: '60px', bottom: '15%', top: '18%', containLabel: true },
    dataZoom: [
      { type: 'inside', start: 0, end: 100 },
      {
        type: 'slider',
        height: 20,
        bottom: 8,
        start: 0,
        end: 100,
        borderColor: '#334155',
        backgroundColor: '#0f172a',
        fillerColor: 'rgba(59, 130, 246, 0.2)',
        handleStyle: { color: '#3b82f6' },
        textStyle: { color: '#64748b', fontSize: 10 }
      }
    ],
    xAxis: {
      type: 'category',
      boundaryGap: false,
      data: [],
      axisLine: { lineStyle: { color: gridColor } },
      axisLabel: { color: lineColor, fontSize: 10 }
    },
    yAxis: {
      type: 'value',
      axisLine: { lineStyle: { color: gridColor } },
      axisLabel: { color: lineColor },
      splitLine: { lineStyle: { color: gridColor } }
    }
  }
}

const initCharts = () => {
  cpuChart = echarts.init(cpuChartRef.value)
  memoryChart = echarts.init(memoryChartRef.value)
  networkChart = echarts.init(networkChartRef.value)
  diskChart = echarts.init(diskChartRef.value)

  const lineColor = '#94a3b8'

  cpuChart.setOption({
    ...baseChartOption(),
    yAxis: { ...baseChartOption().yAxis, max: 100 },
    series: buildSingleSeries('CPU %', '#3b82f6', [], null, [], [], [])
  })

  memoryChart.setOption({
    ...baseChartOption(),
    yAxis: { ...baseChartOption().yAxis, max: 100 },
    series: buildSingleSeries('内存 %', '#10b981', [], null, [], [], [])
  })

  networkChart.setOption({
    ...baseChartOption(),
    legend: { data: ['上传', '下载'], textStyle: { color: lineColor }, top: 0, left: 'center' },
    yAxis: { ...baseChartOption().yAxis, name: 'MB/s' },
    series: [
      { name: '上传', type: 'line', smooth: true, data: [], lineStyle: { color: '#a78bfa', width: 2 }, itemStyle: { color: '#a78bfa' } },
      { name: '下载', type: 'line', smooth: true, data: [], lineStyle: { color: '#60a5fa', width: 2 }, itemStyle: { color: '#60a5fa' } }
    ]
  })

  diskChart.setOption({
    ...baseChartOption(),
    legend: { data: ['读取', '写入'], textStyle: { color: lineColor }, top: 0, left: 'center' },
    yAxis: { ...baseChartOption().yAxis, name: 'MB/s' },
    series: [
      { name: '读取', type: 'line', smooth: true, data: [], lineStyle: { color: '#f59e0b', width: 2 }, itemStyle: { color: '#f59e0b' } },
      { name: '写入', type: 'line', smooth: true, data: [], lineStyle: { color: '#ef4444', width: 2 }, itemStyle: { color: '#ef4444' } }
    ]
  })

  ;[cpuChart, memoryChart, networkChart, diskChart].forEach(ch => {
    if (ch) ch.on('brushSelected', onBrushSelected)
  })
}

const updateCharts = () => {
  if (!cpuChart || historyData.value.length === 0) return

  const times = historyData.value.map(d => {
    const t = new Date(d.timestamp || d.time)
    historyTimestamps.value = historyData.value.map(m => new Date(m.timestamp || m.time).getTime())
    return t.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit', second: '2-digit' })
  })

  const cpuVals = historyData.value.map(d => d.cpu?.usage_percent || 0)
  const memVals = historyData.value.map(d => d.memory?.used_percent || 0)
  const uploadVals = historyData.value.map(d => d.network?.upload_speed || 0)
  const downVals = historyData.value.map(d => d.network?.download_speed || 0)
  const readVals = historyData.value.map(d => d.disk?.read_speed || 0)
  const writeVals = historyData.value.map(d => d.disk?.write_speed || 0)

  const bl = baselines.value
  const n = times.length

  const cpuUpper = bl?.cpu?.sample_count ? Array(n).fill(bl.cpu.upper) : []
  const cpuLower = bl?.cpu?.sample_count ? Array(n).fill(bl.cpu.lower) : []
  const cpuAnom = findAnomalyPoints(cpuVals, bl?.cpu)
  cpuChart.setOption({
    xAxis: { data: times },
    series: buildSingleSeries('CPU %', '#3b82f6', cpuVals, bl?.cpu, cpuUpper, cpuLower, cpuAnom)
  })

  const memUpper = bl?.memory?.sample_count ? Array(n).fill(bl.memory.upper) : []
  const memLower = bl?.memory?.sample_count ? Array(n).fill(bl.memory.lower) : []
  const memAnom = findAnomalyPoints(memVals, bl?.memory)
  memoryChart.setOption({
    xAxis: { data: times },
    series: buildSingleSeries('内存 %', '#10b981', memVals, bl?.memory, memUpper, memLower, memAnom)
  })

  const upAnom = findAnomalyPoints(uploadVals, bl?.net_upload)
  const downAnom = findAnomalyPoints(downVals, bl?.net_download)
  const upMarkPoint = upAnom.length ? { symbol: 'pin', symbolSize: 40, itemStyle: { color: '#ef4444' }, label: { color: '#fff', fontSize: 9, formatter: '异常' }, data: upAnom } : undefined
  const downMarkPoint = downAnom.length ? { symbol: 'pin', symbolSize: 40, itemStyle: { color: '#ef4444' }, label: { color: '#fff', fontSize: 9, formatter: '异常' }, data: downAnom } : undefined
  networkChart.setOption({
    xAxis: { data: times },
    series: [
      {
        name: '上传', type: 'line', smooth: true, data: uploadVals,
        lineStyle: { color: '#a78bfa', width: 2 }, itemStyle: { color: '#a78bfa' },
        markLine: bl?.net_upload?.sample_count ? {
          silent: true, symbol: 'none',
          data: [{ name: '上传上限', yAxis: bl.net_upload.upper, lineStyle: { color: '#ef4444', type: 'dashed' }, label: { color: '#ef4444', fontSize: 9, formatter: '上↑ ' + bl.net_upload.upper.toFixed(2) } }]
        } : undefined,
        markPoint: upMarkPoint
      },
      {
        name: '下载', type: 'line', smooth: true, data: downVals,
        lineStyle: { color: '#60a5fa', width: 2 }, itemStyle: { color: '#60a5fa' },
        markLine: bl?.net_download?.sample_count ? {
          silent: true, symbol: 'none',
          data: [{ name: '下载上限', yAxis: bl.net_download.upper, lineStyle: { color: '#ef4444', type: 'dashed' }, label: { color: '#ef4444', fontSize: 9, formatter: '下↑ ' + bl.net_download.upper.toFixed(2) } }]
        } : undefined,
        markPoint: downMarkPoint
      }
    ]
  })

  const readAnom = findAnomalyPoints(readVals, bl?.disk_read_speed)
  const writeAnom = findAnomalyPoints(writeVals, bl?.disk_write_speed)
  const readMarkPoint = readAnom.length ? { symbol: 'pin', symbolSize: 40, itemStyle: { color: '#ef4444' }, label: { color: '#fff', fontSize: 9, formatter: '异常' }, data: readAnom } : undefined
  const writeMarkPoint = writeAnom.length ? { symbol: 'pin', symbolSize: 40, itemStyle: { color: '#ef4444' }, label: { color: '#fff', fontSize: 9, formatter: '异常' }, data: writeAnom } : undefined
  diskChart.setOption({
    xAxis: { data: times },
    series: [
      {
        name: '读取', type: 'line', smooth: true, data: readVals,
        lineStyle: { color: '#f59e0b', width: 2 }, itemStyle: { color: '#f59e0b' },
        markLine: bl?.disk_read_speed?.sample_count ? {
          silent: true, symbol: 'none',
          data: [{ name: '读取上限', yAxis: bl.disk_read_speed.upper, lineStyle: { color: '#ef4444', type: 'dashed' }, label: { color: '#ef4444', fontSize: 9, formatter: '读↑ ' + bl.disk_read_speed.upper.toFixed(2) } }]
        } : undefined,
        markPoint: readMarkPoint
      },
      {
        name: '写入', type: 'line', smooth: true, data: writeVals,
        lineStyle: { color: '#ef4444', width: 2 }, itemStyle: { color: '#ef4444' },
        markLine: bl?.disk_write_speed?.sample_count ? {
          silent: true, symbol: 'none',
          data: [{ name: '写入上限', yAxis: bl.disk_write_speed.upper, lineStyle: { color: '#ef4444', type: 'dashed' }, label: { color: '#ef4444', fontSize: 9, formatter: '写↑ ' + bl.disk_write_speed.upper.toFixed(2) } }]
        } : undefined,
        markPoint: writeMarkPoint
      }
    ]
  })
}

const fetchMetrics = async () => {
  try {
    const data = await getRealtimeMetrics()
    if (data.metrics) {
      metrics.value = data.metrics
      systemInfo.value = data.metrics.system
      historyData.value.push(data.metrics)
      if (historyData.value.length > 120) historyData.value.shift()
    }
    if (data.baselines) baselines.value = data.baselines
    if (data.anomaly) anomaly.value = data.anomaly
    updateCharts()
  } catch (err) {
    console.error('Failed to fetch metrics:', err)
  }
}

const fetchHistory = async () => {
  try {
    const end = new Date()
    const start = new Date(end.getTime() - 3600000)
    const data = await getHistoryMetrics(start.toISOString(), end.toISOString())
    if (data.data && data.data.length > 0) {
      historyData.value = data.data.slice(-120)
      updateCharts()
    }
  } catch (err) {
    console.error('Failed to fetch history:', err)
  }
}

const formatBytes = (bytes) => {
  if (bytes === 0) return '0 B'
  const k = 1024, sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

const formatUptime = (seconds) => {
  if (!seconds) return '-'
  const d = Math.floor(seconds / 86400)
  const h = Math.floor((seconds % 86400) / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  return `${d}天 ${h}时 ${m}分`
}

const getCpuColor = () => {
  if (anomaly.value?.cpu) return '#ef4444'
  const v = metrics.value.cpu?.usage_percent || 0
  if (v >= 90) return '#ef4444'
  if (v >= 70) return '#f59e0b'
  return '#3b82f6'
}

const getMemoryColor = () => {
  if (anomaly.value?.memory) return '#ef4444'
  const v = metrics.value.memory?.used_percent || 0
  if (v >= 90) return '#ef4444'
  if (v >= 70) return '#f59e0b'
  return '#10b981'
}

const getDiskColor = () => {
  const v = metrics.value.disk?.used_percent || 0
  if (v >= 90) return '#ef4444'
  if (v >= 70) return '#f59e0b'
  return '#f59e0b'
}

const handleResize = () => {
  cpuChart?.resize()
  memoryChart?.resize()
  networkChart?.resize()
  diskChart?.resize()
}

onMounted(() => {
  initCharts()
  fetchHistory()
  fetchMetrics()
  pollInterval = setInterval(fetchMetrics, 3000)
  window.addEventListener('resize', handleResize)
})

onUnmounted(() => {
  if (pollInterval) clearInterval(pollInterval)
  cpuChart?.dispose()
  memoryChart?.dispose()
  networkChart?.dispose()
  diskChart?.dispose()
  window.removeEventListener('resize', handleResize)
})
</script>

<style scoped>
.card-anomaly {
  border: 2px solid rgba(239, 68, 68, 0.6);
  box-shadow: 0 0 20px rgba(239, 68, 68, 0.2);
  animation: cardPulse 2s infinite;
}
@keyframes cardPulse {
  0%, 100% { box-shadow: 0 0 20px rgba(239, 68, 68, 0.2); }
  50% { box-shadow: 0 0 30px rgba(239, 68, 68, 0.4); }
}
@keyframes pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.5; }
}
.anomaly-badge {
  display: inline-block;
  margin-left: 8px;
  padding: 2px 8px;
  background: #ef4444;
  color: white;
  font-size: 11px;
  border-radius: 4px;
  font-weight: 500;
  animation: pulse 1s infinite;
}
.anomaly-badge-sm {
  display: inline-block;
  margin-left: 4px;
  padding: 1px 5px;
  background: #ef4444;
  color: white;
  font-size: 10px;
  border-radius: 3px;
  font-weight: 500;
}
.baseline-info {
  display: block;
  margin-top: 4px;
  font-size: 11px;
  color: #64748b;
}
.threshold-info {
  margin-top: 10px;
  padding: 6px 10px;
  background: rgba(59, 130, 246, 0.1);
  border-radius: 6px;
  font-size: 12px;
  color: #60a5fa;
}
.chart-tag {
  display: inline-block;
  margin-left: 8px;
  padding: 2px 8px;
  background: rgba(59, 130, 246, 0.2);
  color: #60a5fa;
  font-size: 11px;
  border-radius: 4px;
  font-weight: normal;
}
.chart-hint {
  display: inline-block;
  margin-left: 8px;
  padding: 2px 8px;
  background: rgba(245, 158, 11, 0.15);
  color: #fbbf24;
  font-size: 10px;
  border-radius: 4px;
  font-weight: normal;
}
</style>
