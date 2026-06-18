<template>
  <div class="compare-section">
    <div class="compare-controls">
      <div class="time-picker-row">
        <div class="time-picker">
          <label>时间点 1</label>
          <input type="datetime-local" v-model="time1" />
        </div>
        <div style="font-size: 24px; color: #64748b;">→</div>
        <div class="time-picker">
          <label>时间点 2</label>
          <input type="datetime-local" v-model="time2" />
        </div>
      </div>
      <div style="display: flex; justify-content: space-between; align-items: center;">
        <div class="quick-times">
          <button class="quick-btn" @click="setQuickTime(10)">10分钟前</button>
          <button class="quick-btn" @click="setQuickTime(30)">30分钟前</button>
          <button class="quick-btn" @click="setQuickTime(60)">1小时前</button>
          <button class="quick-btn" @click="setQuickTime(360)">6小时前</button>
          <button class="quick-btn" @click="setQuickTime(1440)">1天前</button>
        </div>
        <button class="compare-btn" @click="doCompare" :disabled="loading">
          {{ loading ? '加载中...' : '开始对比' }}
        </button>
      </div>
    </div>

    <div v-if="compareResult" class="compare-results">
      <div class="compare-card">
        <h4>CPU 使用率</h4>
        <div class="compare-values">
          <div class="compare-point">
            <div class="point-label">点1</div>
            <div class="point-value">{{ compareResult.point1.cpu_usage?.toFixed(1) }}%</div>
          </div>
          <div class="compare-point">
            <div class="point-label">点2</div>
            <div class="point-value">{{ compareResult.point2.cpu_usage?.toFixed(1) }}%</div>
          </div>
        </div>
        <div class="compare-diff" :class="getDiffClass(compareResult.diff.cpu_usage_diff)">
          {{ formatDiff(compareResult.diff.cpu_usage_diff) }}%
        </div>
      </div>

      <div class="compare-card">
        <h4>内存使用率</h4>
        <div class="compare-values">
          <div class="compare-point">
            <div class="point-label">点1</div>
            <div class="point-value">{{ compareResult.point1.memory_percent?.toFixed(1) }}%</div>
          </div>
          <div class="compare-point">
            <div class="point-label">点2</div>
            <div class="point-value">{{ compareResult.point2.memory_percent?.toFixed(1) }}%</div>
          </div>
        </div>
        <div class="compare-diff" :class="getDiffClass(compareResult.diff.memory_percent_diff)">
          {{ formatDiff(compareResult.diff.memory_percent_diff) }}%
        </div>
      </div>

      <div class="compare-card">
        <h4>内存使用量</h4>
        <div class="compare-values">
          <div class="compare-point">
            <div class="point-label">点1</div>
            <div class="point-value">{{ formatBytes(compareResult.point1.memory_used) }}</div>
          </div>
          <div class="compare-point">
            <div class="point-label">点2</div>
            <div class="point-value">{{ formatBytes(compareResult.point2.memory_used) }}</div>
          </div>
        </div>
        <div class="compare-diff" :class="getDiffClass(compareResult.diff.memory_used_diff, true)">
          {{ formatBytesDiff(compareResult.diff.memory_used_diff) }}
        </div>
      </div>

      <div class="compare-card">
        <h4>磁盘使用率</h4>
        <div class="compare-values">
          <div class="compare-point">
            <div class="point-label">点1</div>
            <div class="point-value">{{ compareResult.point1.disk_percent?.toFixed(1) }}%</div>
          </div>
          <div class="compare-point">
            <div class="point-label">点2</div>
            <div class="point-value">{{ compareResult.point2.disk_percent?.toFixed(1) }}%</div>
          </div>
        </div>
        <div class="compare-diff" :class="getDiffClass(compareResult.diff.disk_percent_diff)">
          {{ formatDiff(compareResult.diff.disk_percent_diff) }}%
        </div>
      </div>

      <div class="compare-card">
        <h4>磁盘读取速度</h4>
        <div class="compare-values">
          <div class="compare-point">
            <div class="point-label">点1</div>
            <div class="point-value">{{ compareResult.point1.disk_read_speed?.toFixed(2) }} MB/s</div>
          </div>
          <div class="compare-point">
            <div class="point-label">点2</div>
            <div class="point-value">{{ compareResult.point2.disk_write_speed?.toFixed(2) }} MB/s</div>
          </div>
        </div>
        <div class="compare-diff" :class="getDiffClass(compareResult.diff.disk_read_speed_diff)">
          {{ formatDiff(compareResult.diff.disk_read_speed_diff) }} MB/s
        </div>
      </div>

      <div class="compare-card">
        <h4>磁盘写入速度</h4>
        <div class="compare-values">
          <div class="compare-point">
            <div class="point-label">点1</div>
            <div class="point-value">{{ compareResult.point1.disk_write_speed?.toFixed(2) }} MB/s</div>
          </div>
          <div class="compare-point">
            <div class="point-label">点2</div>
            <div class="point-value">{{ compareResult.point2.disk_write_speed?.toFixed(2) }} MB/s</div>
          </div>
        </div>
        <div class="compare-diff" :class="getDiffClass(compareResult.diff.disk_write_speed_diff)">
          {{ formatDiff(compareResult.diff.disk_write_speed_diff) }} MB/s
        </div>
      </div>

      <div class="compare-card">
        <h4>网络上传速度</h4>
        <div class="compare-values">
          <div class="compare-point">
            <div class="point-label">点1</div>
            <div class="point-value">{{ compareResult.point1.net_upload?.toFixed(2) }} MB/s</div>
          </div>
          <div class="compare-point">
            <div class="point-label">点2</div>
            <div class="point-value">{{ compareResult.point2.net_upload?.toFixed(2) }} MB/s</div>
          </div>
        </div>
        <div class="compare-diff" :class="getDiffClass(compareResult.diff.net_upload_diff)">
          {{ formatDiff(compareResult.diff.net_upload_diff) }} MB/s
        </div>
      </div>

      <div class="compare-card">
        <h4>网络下载速度</h4>
        <div class="compare-values">
          <div class="compare-point">
            <div class="point-label">点1</div>
            <div class="point-value">{{ compareResult.point1.net_download?.toFixed(2) }} MB/s</div>
          </div>
          <div class="compare-point">
            <div class="point-label">点2</div>
            <div class="point-value">{{ compareResult.point2.net_download?.toFixed(2) }} MB/s</div>
          </div>
        </div>
        <div class="compare-diff" :class="getDiffClass(compareResult.diff.net_download_diff)">
          {{ formatDiff(compareResult.diff.net_download_diff) }} MB/s
        </div>
      </div>
    </div>

    <div v-if="error" style="text-align: center; color: #f87171; padding: 20px;">
      {{ error }}
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { compareMetrics } from '../api'

const time1 = ref('')
const time2 = ref('')
const compareResult = ref(null)
const loading = ref(false)
const error = ref('')

const formatDateTimeLocal = (date) => {
  const d = new Date(date)
  const year = d.getFullYear()
  const month = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  const hours = String(d.getHours()).padStart(2, '0')
  const minutes = String(d.getMinutes()).padStart(2, '0')
  return `${year}-${month}-${day}T${hours}:${minutes}`
}

const setQuickTime = (minutesAgo) => {
  const now = new Date()
  const past = new Date(now.getTime() - minutesAgo * 60 * 1000)
  time1.value = formatDateTimeLocal(past)
  time2.value = formatDateTimeLocal(now)
}

const doCompare = async () => {
  if (!time1.value || !time2.value) {
    error.value = '请选择两个时间点'
    return
  }

  loading.value = true
  error.value = ''

  try {
    const t1 = new Date(time1.value).toISOString()
    const t2 = new Date(time2.value).toISOString()
    const result = await compareMetrics(t1, t2)
    compareResult.value = result
  } catch (err) {
    error.value = '对比失败: ' + (err.response?.data?.error || err.message)
    compareResult.value = null
  } finally {
    loading.value = false
  }
}

const formatDiff = (val) => {
  if (val === undefined || val === null) return '0.00'
  const num = Number(val)
  if (num > 0) return '+' + num.toFixed(2)
  return num.toFixed(2)
}

const formatBytes = (bytes) => {
  if (!bytes) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

const formatBytesDiff = (diff) => {
  if (!diff) return '0 B'
  const abs = Math.abs(diff)
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(abs) / Math.log(k))
  const formatted = parseFloat((abs / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
  return diff > 0 ? '+' + formatted : '-' + formatted
}

const getDiffClass = (val, isBytes = false) => {
  const num = Number(val)
  if (num > 0) return 'diff-up'
  if (num < 0) return 'diff-down'
  return 'diff-zero'
}

onMounted(() => {
  setQuickTime(30)
})
</script>
