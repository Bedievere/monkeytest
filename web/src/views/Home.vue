<template>
  <div class="home">
    <h1>欢迎使用视频流转码管理系统</h1>
    <p class="subtitle">基于 FFmpeg 的分布式实时转码系统</p>

    <div class="stats-grid">
      <div class="stat-card">
        <div class="stat-value">{{ monitorStore.stats?.activeStreams || 0 }}</div>
        <div class="stat-label">活跃流</div>
      </div>
      <div class="stat-card">
        <div class="stat-value">{{ monitorStore.stats?.onlineNodes || 0 }}</div>
        <div class="stat-label">在线节点</div>
      </div>
      <div class="stat-card">
        <div class="stat-value">{{ formatPercent(monitorStore.stats?.averageCpu) }}</div>
        <div class="stat-label">平均 CPU</div>
      </div>
      <div class="stat-card">
        <div class="stat-value">{{ formatLatency(monitorStore.stats?.averageLatency) }}</div>
        <div class="stat-label">平均延迟</div>
      </div>
    </div>

    <div class="actions">
      <router-link to="/streams" class="action-btn primary">管理直播流</router-link>
      <router-link to="/nodes" class="action-btn">查看节点</router-link>
    </div>
  </div>
</template>

<script setup>
import { onMounted } from 'vue'
import { useMonitorStore } from '@/stores/monitor'

const monitorStore = useMonitorStore()

function formatPercent(value) {
  return value ? `${value.toFixed(1)}%` : '-'
}

function formatLatency(value) {
  return value ? `${value.toFixed(2)}s` : '-'
}

onMounted(() => {
  monitorStore.fetchStats()
})
</script>

<style scoped>
.home {
  max-width: 1200px;
  margin: 0 auto;
}

h1 {
  font-size: 2rem;
  margin-bottom: 0.5rem;
  color: #1a1a2e;
}

.subtitle {
  font-size: 1.1rem;
  color: #666;
  margin-bottom: 2rem;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 1.5rem;
  margin-bottom: 2rem;
}

.stat-card {
  background: white;
  padding: 1.5rem;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0,0,0,0.1);
  text-align: center;
}

.stat-value {
  font-size: 2rem;
  font-weight: bold;
  color: #4f46e5;
  margin-bottom: 0.5rem;
}

.stat-label {
  color: #666;
  font-size: 0.9rem;
}

.actions {
  display: flex;
  gap: 1rem;
}

.action-btn {
  padding: 0.75rem 1.5rem;
  border-radius: 6px;
  text-decoration: none;
  font-weight: 500;
  transition: all 0.2s;
}

.action-btn.primary {
  background: #4f46e5;
  color: white;
}

.action-btn.primary:hover {
  background: #4338ca;
}

.action-btn:not(.primary) {
  background: white;
  color: #4f46e5;
  border: 1px solid #4f46e5;
}

.action-btn:not(.primary):hover {
  background: #eef2ff;
}
</style>
