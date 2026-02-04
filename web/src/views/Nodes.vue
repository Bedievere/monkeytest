<template>
  <div class="nodes">
    <h1>节点管理</h1>

    <div v-if="loading" class="loading">加载中...</div>

    <div v-else class="node-list">
      <div v-for="node in nodes" :key="node.id" class="node-card">
        <div class="node-header">
          <div class="node-name">{{ node.hostname }}</div>
          <div :class="['status', node.status]">{{ node.status }}</div>
        </div>
        <div class="node-info">
          <div class="info-item">
            <span class="label">IP</span>
            <span>{{ node.ip }}</span>
          </div>
          <div class="info-item">
            <span class="label">CPU 核心数</span>
            <span>{{ node.capabilities.cpuCores }}</span>
          </div>
          <div class="info-item">
            <span class="label">内存</span>
            <span>{{ node.capabilities.memoryGB }} GB</span>
          </div>
          <div class="info-item">
            <span class="label">最大并发任务</span>
            <span>{{ node.capabilities.maxConcurrentTasks }}</span>
          </div>
          <div class="info-item">
            <span class="label">CPU 使用率</span>
            <span :class="['value', { high: node.stats.cpuUsage > 80 }]">
              {{ node.stats.cpuUsage.toFixed(1) }}%
            </span>
          </div>
          <div class="info-item">
            <span class="label">内存使用率</span>
            <span :class="['value', { high: node.stats.memoryUsage > 80 }]">
              {{ node.stats.memoryUsage.toFixed(1) }}%
            </span>
          </div>
          <div class="info-item">
            <span class="label">当前任务数</span>
            <span>{{ node.stats.currentTasks }} / {{ node.capabilities.maxConcurrentTasks }}</span>
          </div>
        </div>
        <div class="node-footer">
          <span class="last-heartbeat">最后心跳: {{ formatTime(node.lastHeartbeat) }}</span>
        </div>
      </div>
    </div>

    <div v-if="nodes.length === 0 && !loading" class="empty">
      暂无节点
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import api from '@/api/node'

const nodes = ref([])
const loading = ref(true)
let refreshInterval = null

async function fetchNodes() {
  loading.value = true
  try {
    nodes.value = await api.getNodes()
  } catch (error) {
    console.error('Failed to fetch nodes:', error)
  } finally {
    loading.value = false
  }
}

function formatTime(time) {
  const now = new Date()
  const last = new Date(time)
  const diff = (now - last) / 1000

  if (diff < 60) return `${Math.floor(diff)}秒前`
  if (diff < 3600) return `${Math.floor(diff / 60)}分钟前`
  return last.toLocaleString('zh-CN')
}

onMounted(() => {
  fetchNodes()
  refreshInterval = setInterval(fetchNodes, 15000)
})

onUnmounted(() => {
  if (refreshInterval) clearInterval(refreshInterval)
})
</script>

<style scoped>
.nodes {
  max-width: 1200px;
  margin: 0 auto;
}

h1 {
  margin-bottom: 1.5rem;
}

.node-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 1.5rem;
}

.node-card {
  background: white;
  padding: 1.5rem;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0,0,0,0.1);
}

.node-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1rem;
  padding-bottom: 1rem;
  border-bottom: 1px solid #e5e7eb;
}

.node-name {
  font-weight: bold;
  font-size: 1.1rem;
}

.status {
  padding: 0.25rem 0.75rem;
  border-radius: 12px;
  font-size: 0.85rem;
  font-weight: 500;
}

.status.online { background: #d1fae5; color: #065f46; }
.status.offline { background: #fee2e2; color: #991b1b; }

.node-info {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}

.info-item {
  display: flex;
  justify-content: space-between;
}

.info-item .label {
  color: #666;
}

.info-item .value.high {
  color: #dc2626;
  font-weight: bold;
}

.node-footer {
  margin-top: 1rem;
  padding-top: 1rem;
  border-top: 1px solid #e5e7eb;
}

.last-heartbeat {
  font-size: 0.85rem;
  color: #666;
}

.loading, .empty {
  text-align: center;
  padding: 3rem;
  color: #666;
}
</style>
