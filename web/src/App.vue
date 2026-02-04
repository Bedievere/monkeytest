<template>
  <div id="app">
    <nav class="navbar">
      <div class="nav-brand">视频流转码管理系统</div>
      <div class="nav-links">
        <router-link to="/">首页</router-link>
        <router-link to="/streams">直播流</router-link>
        <router-link to="/nodes">节点管理</router-link>
        <router-link to="/stats">统计监控</router-link>
      </div>
    </nav>
    <main class="main-content">
      <router-view />
    </main>
  </div>
</template>

<script setup>
import { onMounted } from 'vue'
import { useStreamStore } from '@/stores/stream'
import { useMonitorStore } from '@/stores/monitor'

const streamStore = useStreamStore()
const monitorStore = useMonitorStore()

onMounted(async () => {
  await streamStore.connectWebSocket()
  await monitorStore.connectWebSocket()
})
</script>

<style scoped>
.navbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 1rem 2rem;
  background: #1a1a2e;
  color: white;
}

.nav-brand {
  font-size: 1.25rem;
  font-weight: bold;
}

.nav-links {
  display: flex;
  gap: 2rem;
}

.nav-links a {
  color: #eee;
  text-decoration: none;
  transition: color 0.2s;
}

.nav-links a:hover,
.nav-links a.router-link-active {
  color: #4f46e5;
}

.main-content {
  padding: 2rem;
}
</style>
