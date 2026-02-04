import { defineStore } from 'pinia'
import { ref } from 'vue'
import axios from 'axios'

const api = axios.create({
  baseURL: '/api/v1'
})

export const useStreamStore = defineStore('streams', () => {
  const streams = ref([])
  const loading = ref(false)
  const ws = ref(null)

  async function fetchStreams() {
    loading.value = true
    try {
      const response = await api.get('/streams')
      streams.value = response.data
    } catch (error) {
      console.error('Failed to fetch streams:', error)
    } finally {
      loading.value = false
    }
  }

  async function createStream(inputUrl, profiles) {
    try {
      const response = await api.post('/streams', {
        inputUrl,
        profiles
      })
      streams.value.push(response.data)
      return response.data
    } catch (error) {
      console.error('Failed to create stream:', error)
      throw error
    }
  }

  async function deleteStream(id) {
    try {
      await api.delete(`/streams/${id}`)
      streams.value = streams.value.filter(s => s.id !== id)
    } catch (error) {
      console.error('Failed to delete stream:', error)
      throw error
    }
  }

  async function getPlaybackUrls(id, format = 'hls') {
    try {
      const response = await api.get(`/streams/${id}/playback`, {
        params: { format }
      })
      return response.data
    } catch (error) {
      console.error('Failed to get playback URLs:', error)
      throw error
    }
  }

  function connectWebSocket() {
    ws.value = new WebSocket(`ws://${window.location.host}/ws/streams`)

    ws.value.onmessage = (event) => {
      const data = JSON.parse(event.data)
      handleStreamEvent(data)
    }

    ws.value.onerror = (error) => {
      console.error('WebSocket error:', error)
    }
  }

  function handleStreamEvent(event) {
    const index = streams.value.findIndex(s => s.id === event.streamId)
    if (event.type === 'stream.created') {
      fetchStreams()
    } else if (event.type === 'stream.status_changed' && index !== -1) {
      streams.value[index].status = event.newStatus
    } else if (event.type === 'stream.deleted' && index !== -1) {
      streams.value.splice(index, 1)
    }
  }

  return {
    streams,
    loading,
    fetchStreams,
    createStream,
    deleteStream,
    getPlaybackUrls,
    connectWebSocket
  }
})
