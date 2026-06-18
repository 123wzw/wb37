<template>
  <div v-if="visible" class="range-modal-mask" @click.self="$emit('close')">
    <div class="range-modal">
      <div class="range-modal-header">
        <div>
          <h3>🔍 时间段分析</h3>
          <div class="range-modal-subtitle">
            {{ formatTime(start) }} → {{ formatTime(end) }}
            <span class="duration-tag">持续 {{ formatDuration(durationSec) }}</span>
            <span class="samples-tag">{{ stats?.sample_count || 0 }} 个采样点</span>
          </div>
        </div>
        <button class="close-btn" @click="$emit('close')">✕</button>
      </div>

      <div v-if="loading" class="loading-state">
        <div class="spinner"></div>
        <p>正在分析数据...</p>
      </div>

      <div v-else-if="!stats" class="empty-state">
        <p>暂无数据</p>
      </div>

      <div v-else class="range-modal-body">
        <div class="stat-tabs">
          <button class="stat-tab" :class="{ active: activeTab === 'cpu' }" @click="activeTab = 'cpu'">
            💻 CPU
          </button>
          <button class="stat-tab" :class="{ active: activeTab === 'memory' }" @click="activeTab = 'memory'">
            🧠 内存
          </button>
          <button class="stat-tab" :class="{ active: activeTab === 'disk' }" @click="activeTab = 'disk'">
            💾 磁盘IO
          </button>
          <button class="stat-tab" :class="{ active: activeTab === 'network' }" @click="activeTab = 'network'">
            🌐 网络
          </button>
        </div>

        <div v-show="activeTab === 'cpu'" class="tab-content">
          <StatGrid title="CPU 使用率 (%)" :stat="stats.cpu" unit="%" />
          <PeakList title="🔥 CPU 峰值 TOP 5" :peaks="stats.top_cpu_peaks" unit="%" color="#3b82f6" />
        </div>

        <div v-show="activeTab === 'memory'" class="tab-content">
          <StatGrid title="内存使用率 (%)" :stat="stats.memory" unit="%" />
          <PeakList title="🔥 内存峰值 TOP 5" :peaks="stats.top_memory_peaks" unit="%" color="#10b981" />
        </div>

        <div v-show="activeTab === 'disk'" class="tab-content">
          <StatGrid title="磁盘读取速度 (MB/s)" :stat="stats.disk_read_speed" unit="MB/s" />
          <StatGrid title="磁盘写入速度 (MB/s)" :stat="stats.disk_write_speed" unit="MB/s" />
        </div>

        <div v-show="activeTab === 'network'" class="tab-content">
          <StatGrid title="网络上传 (MB/s)" :stat="stats.net_upload" unit="MB/s" />
          <StatGrid title="网络下载 (MB/s)" :stat="stats.net_download" unit="MB/s" />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { getRangeStats } from '../api'

const props = defineProps({
  visible: Boolean,
  start: Date,
  end: Date
})

defineEmits(['close'])

const stats = ref(null)
const loading = ref(false)
const activeTab = ref('cpu')

const durationSec = computed(() => {
  if (!props.start || !props.end) return 0
  return (props.end.getTime() - props.start.getTime()) / 1000
})

const fetchStats = async () => {
  if (!props.start || !props.end) return
  loading.value = true
  stats.value = null
  try {
    const data = await getRangeStats(props.start.toISOString(), props.end.toISOString())
    if (data && data.sample_count !== undefined) {
      stats.value = data
    }
  } catch (err) {
    console.error('Failed to fetch range stats:', err)
  } finally {
    loading.value = false
  }
}

watch(() => [props.visible, props.start, props.end], () => {
  if (props.visible) {
    fetchStats()
  }
}, { immediate: true })

const formatTime = (d) => {
  if (!d) return '-'
  return d.toLocaleString('zh-CN', { hour: '2-digit', minute: '2-digit', second: '2-digit', month: '2-digit', day: '2-digit' })
}

const formatDuration = (sec) => {
  if (!sec) return '-'
  if (sec < 60) return sec.toFixed(0) + ' 秒'
  if (sec < 3600) return (sec / 60).toFixed(1) + ' 分钟'
  return (sec / 3600).toFixed(2) + ' 小时'
}
</script>

<script>
const StatGrid = {
  name: 'StatGrid',
  props: ['title', 'stat', 'unit'],
  template: `
    <div class="stat-section">
      <h4>{{ title }}</h4>
      <div class="stat-grid">
        <div class="stat-box stat-max">
          <div class="stat-label">最大值</div>
          <div class="stat-value">{{ stat?.max?.toFixed(2) ?? '-' }} {{ unit }}</div>
        </div>
        <div class="stat-box stat-min">
          <div class="stat-label">最小值</div>
          <div class="stat-value">{{ stat?.min?.toFixed(2) ?? '-' }} {{ unit }}</div>
        </div>
        <div class="stat-box stat-avg">
          <div class="stat-label">平均值</div>
          <div class="stat-value">{{ stat?.avg?.toFixed(2) ?? '-' }} {{ unit }}</div>
        </div>
        <div class="stat-box stat-median">
          <div class="stat-label">中位数</div>
          <div class="stat-value">{{ stat?.median?.toFixed(2) ?? '-' }} {{ unit }}</div>
        </div>
        <div class="stat-box stat-p95">
          <div class="stat-label">P95</div>
          <div class="stat-value">{{ stat?.p95?.toFixed(2) ?? '-' }} {{ unit }}</div>
        </div>
        <div class="stat-box stat-p99">
          <div class="stat-label">P99</div>
          <div class="stat-value">{{ stat?.p99?.toFixed(2) ?? '-' }} {{ unit }}</div>
        </div>
        <div class="stat-box">
          <div class="stat-label">标准差</div>
          <div class="stat-value">{{ stat?.std_dev?.toFixed(2) ?? '-' }}</div>
        </div>
        <div class="stat-box">
          <div class="stat-label">变化量</div>
          <div class="stat-value" :style="{ color: (stat?.delta ?? 0) >= 0 ? '#f87171' : '#34d399' }">
            {{ stat?.delta === undefined ? '-' : ((stat.delta >= 0 ? '+' : '') + stat.delta.toFixed(2)) }} {{ unit }}
          </div>
        </div>
      </div>
    </div>
  `
}

const PeakList = {
  name: 'PeakList',
  props: ['title', 'peaks', 'unit', 'color'],
  template: `
    <div class="stat-section">
      <h4>{{ title }}</h4>
      <div v-if="!peaks?.length" class="empty-peaks">暂无峰值数据</div>
      <div v-else class="peak-list">
        <div v-for="(p, i) in peaks" :key="i" class="peak-item" :style="{ '--bar-color': color }">
          <div class="peak-rank">{{ i + 1 }}</div>
          <div class="peak-bar-wrapper">
            <div class="peak-bar" :style="{ width: (p.value / (peaks[0]?.value || 1) * 100) + '%' }"></div>
          </div>
          <div class="peak-value">{{ p.value?.toFixed(2) }} {{ unit }}</div>
          <div class="peak-time">{{ formatT(p.time) }}</div>
        </div>
      </div>
    </div>
  `,
  methods: {
    formatT(t) {
      if (!t) return '-'
      const d = new Date(t)
      return d.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit', second: '2-digit' })
    }
  }
}

export default {
  components: { StatGrid, PeakList }
}
</script>

<style scoped>
.range-modal-mask {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.7);
  backdrop-filter: blur(4px);
  z-index: 1000;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
}

.range-modal {
  background: #1e293b;
  border-radius: 16px;
  width: 100%;
  max-width: 900px;
  max-height: 90vh;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  box-shadow: 0 25px 50px -12px rgba(0, 0, 0, 0.5);
  border: 1px solid #334155;
}

.range-modal-header {
  padding: 20px 24px;
  border-bottom: 1px solid #334155;
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
}

.range-modal-header h3 {
  font-size: 20px;
  margin: 0 0 6px;
  color: #f1f5f9;
}

.range-modal-subtitle {
  font-size: 13px;
  color: #94a3b8;
}

.duration-tag, .samples-tag {
  display: inline-block;
  margin-left: 8px;
  padding: 2px 8px;
  background: #334155;
  border-radius: 4px;
  font-size: 11px;
}

.samples-tag {
  background: rgba(59, 130, 246, 0.2);
  color: #60a5fa;
}

.close-btn {
  background: transparent;
  border: none;
  color: #94a3b8;
  font-size: 20px;
  cursor: pointer;
  padding: 4px 8px;
  border-radius: 6px;
}
.close-btn:hover {
  background: #334155;
  color: #fff;
}

.range-modal-body {
  padding: 20px 24px;
  overflow-y: auto;
  flex: 1;
}

.loading-state, .empty-state {
  padding: 60px 20px;
  text-align: center;
  color: #64748b;
}

.spinner {
  width: 36px;
  height: 36px;
  border: 3px solid #334155;
  border-top-color: #3b82f6;
  border-radius: 50%;
  margin: 0 auto 16px;
  animation: spin 1s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

.stat-tabs {
  display: flex;
  gap: 8px;
  margin-bottom: 20px;
  flex-wrap: wrap;
}

.stat-tab {
  padding: 8px 16px;
  background: #334155;
  border: none;
  color: #94a3b8;
  border-radius: 8px;
  cursor: pointer;
  font-size: 13px;
  transition: all 0.2s;
}
.stat-tab:hover {
  background: #475569;
}
.stat-tab.active {
  background: linear-gradient(135deg, #3b82f6 0%, #8b5cf6 100%);
  color: white;
}

.stat-section {
  margin-bottom: 24px;
}

.stat-section h4 {
  font-size: 14px;
  color: #e2e8f0;
  margin: 0 0 12px;
  padding-left: 8px;
  border-left: 3px solid #3b82f6;
}

.stat-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(130px, 1fr));
  gap: 10px;
}

.stat-box {
  background: #0f172a;
  padding: 12px;
  border-radius: 8px;
  border: 1px solid #334155;
}

.stat-label {
  font-size: 11px;
  color: #64748b;
  margin-bottom: 4px;
}

.stat-value {
  font-size: 16px;
  font-weight: 600;
  color: #e2e8f0;
}

.stat-max .stat-value { color: #f87171; }
.stat-min .stat-value { color: #34d399; }
.stat-avg .stat-value { color: #60a5fa; }
.stat-median .stat-value { color: #fbbf24; }
.stat-p95 .stat-value { color: #a78bfa; }
.stat-p99 .stat-value { color: #f472b6; }

.empty-peaks {
  padding: 16px;
  text-align: center;
  color: #64748b;
  font-size: 13px;
  background: #0f172a;
  border-radius: 8px;
}

.peak-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.peak-item {
  display: grid;
  grid-template-columns: 28px 1fr 90px 80px;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  background: #0f172a;
  border-radius: 8px;
  border: 1px solid #334155;
}

.peak-rank {
  width: 24px;
  height: 24px;
  border-radius: 50%;
  background: var(--bar-color);
  color: white;
  font-size: 12px;
  font-weight: 700;
  display: flex;
  align-items: center;
  justify-content: center;
}

.peak-bar-wrapper {
  height: 8px;
  background: #334155;
  border-radius: 4px;
  overflow: hidden;
}

.peak-bar {
  height: 100%;
  background: var(--bar-color);
  border-radius: 4px;
  transition: width 0.3s;
}

.peak-value {
  font-size: 13px;
  font-weight: 600;
  color: #e2e8f0;
  text-align: right;
}

.peak-time {
  font-size: 11px;
  color: #64748b;
  text-align: right;
}
</style>
