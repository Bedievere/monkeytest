import axios from 'axios'

const api = axios.create({
  baseURL: '/api/v1'
})

export default {
  async getNodes() {
    const response = await api.get('/nodes')
    return response.data
  },

  async getNode(id) {
    const response = await api.get(`/nodes/${id}`)
    return response.data
  }
}
