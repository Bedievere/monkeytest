import { defineStore } from 'pinia'
import { ref } from 'vue'
import axios from 'axios'

const api = axios.create({
  baseURL: '/api/v1'
})

export const useMonitorStore = defineStore('monitor', () => {
  const stats = ref(null)
  const alerts = ref([])
  const ws = ref(null)

  async function fetchStats() {
    try {
      const response = await api.get('/stats')
      stats.value = response.data
    } catch (error) {
      console.error('Failed to fetch stats:', error)
    }
  }

  function connectWebSocket() {
    ws.value = new WebSocket(`ws://${window.location.host}/ws/monitor`)

    ws.value.onmessage = (event) => {
      const data = JSON.parse(event.data)
      handleMonitorEvent(data)
    }

    ws.value.onerror = (error) => {
      console.error('WebSocket error:', error)
    }
  }

  function handleMonitorEvent(event) {
    if (event.type === 'stats.updated') {
      stats.value = event.stats
    } else if (event.type === 'alert') {
      alerts.value.push(event.alert)
    }
  }

  return {
    stats,
    alerts,
    fetchStats,
    connectWebSocket
  }
})
