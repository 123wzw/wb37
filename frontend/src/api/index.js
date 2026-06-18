import axios from 'axios'

const api = axios.create({
  baseURL: '/api',
  timeout: 10000
})

export const getRealtimeMetrics = async () => {
  const res = await api.get('/metrics/realtime')
  return res.data
}

export const getBaselines = async () => {
  const res = await api.get('/metrics/baseline')
  return res.data
}

export const getRangeStats = async (start, end) => {
  const res = await api.get('/metrics/stats', {
    params: { start, end }
  })
  return res.data
}

export const getHistoryMetrics = async (start, end) => {
  const res = await api.get('/metrics/history', {
    params: { start, end }
  })
  return res.data
}

export const compareMetrics = async (time1, time2) => {
  const res = await api.get('/metrics/compare', {
    params: { time1, time2 }
  })
  return res.data
}

export const getSystemInfo = async () => {
  const res = await api.get('/system/info')
  return res.data
}

export const healthCheck = async () => {
  const res = await api.get('/health')
  return res.data
}

export default api
