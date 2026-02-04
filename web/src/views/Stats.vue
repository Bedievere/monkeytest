<template>
  <div class="stats">
    <h1>统计监控</h1>

    <div v-if="loading" class="loading">加载中...</div>

    <div v-else>
      <div class="stats-grid">
        <div class="stat-card">
          <div class="stat-value">{{ stats?.activeStreams || 0 }}</div>
          <div class="stat-label">活跃流</div>
        </div>
        <div class="stat-card">
          <div class="stat-value">{{ stats?.totalNodes || 0 }}</div>
          <div class="stat-label">总节点数</div>
        </div>
        <div class="stat-card">
          <div class="stat-value">{{ stats?.onlineNodes || 0 }}</div>
          <div class="stat-label">在线节点</div>
        </div>
        <div class="stat-card">
          <div class="stat-value">{{ formatPercent(stats?.averageCpu) }}</div>
          <div class="stat-label">平均 CPU</div>
        </div>
        <div class="stat-card">
          <div class="stat-value">{{ formatPercent(stats?.averageMemory) }}</div>
          <div class="stat-label">平均内存</div>
        </div>
        <div class="stat-card">
          <div class="stat-value">{{ formatLatency(stats?.averageLatency) }}</div>
          <div class="stat-label">平均延迟</div>
        </div>
      </div>

      <div class="charts-section">
        <div class="chart-card">
          <h2>CPU 使用率趋势</h2>
          <div ref="cpuChart" class="chart"></div>
        </div>
        <div class="chart-card">
          <h2>内存使用率趋势</h2>
          <div ref="memoryChart" class="chart"></div>
        </div>
        <div class="chart-card">
          <h2>转码延迟趋势</h2>
          <div ref="latencyChart" class="chart"></div>
        </div>
        <div class="chart-card">
          <h2>活跃流数量</h2>
          <div ref="streamsChart" class="chart"></div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, watch } from 'vue'
import * as echarts from 'echarts'
import { useMonitorStore } from '@/stores/monitor'

const monitorStore = useMonitorStore()

const loading = ref(true)
const stats = ref(null)

const cpuChart = ref(null)
const memoryChart = ref(null)
const latencyChart = ref(null)
const streamsChart = ref(null)

let cpuChartInstance = null
let memoryChartInstance = null
let latencyChartInstance = null
let streamsChartInstance = null

const cpuData = ref([])
const memoryData = ref([])
const latencyData = ref([])
const streamsData = ref([])
const timeLabels = ref([])

function formatPercent(value) {
  return value ? `${value.toFixed(1)}%` : '-'
}

function formatLatency(value) {
  return value ? `${value.toFixed(2)}s` : '-'
}

function initCharts() {
  cpuChartInstance = echarts.init(cpuChart.value)
  memoryChartInstance = echarts.init(memoryChart.value)
  latencyChartInstance = echarts.init(latencyChart.value)
  streamsChartInstance = echarts.init(streamsChart.value)

  updateCharts()

  window.addEventListener('resize', handleResize)
}

function updateCharts() {
  const commonOption = {
    grid: { left: '10%', right: '5%', bottom: '10%', top: '10%' },
    tooltip: { trigger: 'axis' },
    xAxis: {
      type: 'category',
      data: timeLabels.value
    },
    yAxis: { type: 'value' }
  }

  cpuChartInstance.setOption({
    ...commonOption,
    series: [{
      name: 'CPU 使用率',
      type: 'line',
      data: cpuData.value,
      smooth: true,
      areaStyle: { opacity: 0.3 }
    }]
  })

  memoryChartInstance.setOption({
    ...commonOption,
    series: [{
      name: '内存使用率',
      type: 'line',
      data: memoryData.value,
      smooth: true,
      areaStyle: { opacity: 0.3 }
    }]
  })

  latencyChartInstance.setOption({
    ...commonOption,
    series: [{
      name: '转码延迟',
      type: 'line',
      data: latencyData.value,
      smooth: true,
      areaStyle: { opacity: 0.3 }
    }]
  })

  streamsChartInstance.setOption({
    ...commonOption,
    series: [{
      name: '活跃流',
      type: 'bar',
      data: streamsData.value
    }]
  })
}

function updateData() {
  const now = new Date()
  const timeLabel = `${now.getHours().toString().padStart(2, '0')}:${now.getMinutes().toString().padStart(2, '0')}:${now.getSeconds().toString().padStart(2, '0')}`

  timeLabels.value.push(timeLabel)
  cpuData.value.push(monitorStore.stats?.averageCpu || 0)
  memoryData.value.push(monitorStore.stats?.averageMemory || 0)
  latencyData.value.push(monitorStore.stats?.averageLatency || 0)
  streamsData.value.push(monitorStore.stats?.activeStreams || 0)

  if (timeLabels.value.length > 60) {
    timeLabels.value.shift()
    cpuData.value.shift()
    memoryData.value.shift()
    latencyData.value.shift()
    streamsData.value.shift()
  }

  updateCharts()
}

function handleResize() {
  cpuChartInstance?.resize()
  memoryChartInstance?.resize()
  latencyChartInstance?.resize()
  streamsChartInstance?.resize()
}

watch(() => monitorStore.stats, (newStats) => {
  if (newStats) {
    loading.value = false
    stats.value = newStats
    updateData()
  }
}, { immediate: true })

onMounted(() => {
  monitorStore.fetchStats()
  setTimeout(initCharts, 100)
})

onUnmounted(() => {
  window.removeEventListener('resize', handleResize)
  cpuChartInstance?.dispose()
  memoryChartInstance?.dispose()
  latencyChartInstance?.dispose()
  streamsChartInstance?.dispose()
})
</script>

<style scoped>
.stats {
  max-width: 1400px;
  margin: 0 auto;
}

h1 {
  margin-bottom: 1.5rem;
}

.loading {
  text-align: center;
  padding: 3rem;
  color: #666;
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

.charts-section {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 1.5rem;
}

.chart-card {
  background: white;
  padding: 1.5rem;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0,0,0,0.1);
}

.chart-card h2 {
  font-size: 1.1rem;
  margin-bottom: 1rem;
}

.chart {
  height: 300px;
}

@media (max-width: 1024px) {
  .charts-section {
    grid-template-columns: 1fr;
  }
}
</style>
