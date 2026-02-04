<template>
  <div class="stream-detail">
    <div class="header">
      <h1>直播流详情</h1>
      <button class="btn btn-secondary" @click="$router.back()">返回</button>
    </div>

    <div v-if="stream" class="stream-info">
      <div class="info-group">
        <label>流 ID</label>
        <div>{{ stream.id }}</div>
      </div>
      <div class="info-group">
        <label>输入流地址</label>
        <div>{{ stream.inputUrl }}</div>
      </div>
      <div class="info-group">
        <label>状态</label>
        <div :class="['status', stream.status]">{{ stream.status }}</div>
      </div>
      <div class="info-group">
        <label>创建时间</label>
        <div>{{ formatDate(stream.createdAt) }}</div>
      </div>
    </div>

    <div v-if="stream && stream.status === 'transcoding'" class="playback-section">
      <h2>播放地址</h2>
      <div class="format-tabs">
        <button :class="['tab', { active: format === 'hls' }]" @click="format = 'hls'">HLS</button>
        <button :class="['tab', { active: format === 'rtmp' }]" @click="format = 'rtmp'">RTMP</button>
      </div>

      <div class="playback-urls">
        <div v-for="url in playbackUrls" :key="url.profileName" class="url-item">
          <div class="url-info">
            <div class="url-name">{{ url.profileName }}</div>
            <div class="url-quality">
              {{ url.quality.resolution }} | {{ url.quality.bitrate }} | {{ url.quality.videoEncoder }}
            </div>
          </div>
          <div class="url-input">
            <input :value="url.url" readonly />
            <button class="btn btn-primary" @click="copyUrl(url.url)">复制</button>
          </div>
        </div>
      </div>
    </div>

    <div v-if="stream" class="output-profiles">
      <h2>输出配置</h2>
      <div class="profile-list">
        <div v-for="profile in stream.outputProfiles" :key="profile.name" class="profile-card">
          <div class="profile-name">{{ profile.name }}</div>
          <div class="profile-details">
            <div>视频: {{ profile.params.video.encoder }}</div>
            <div>分辨率: {{ profile.params.video.width }}x{{ profile.params.video.height }}</div>
            <div>码率: {{ profile.params.video.bitrate }}</div>
            <div>帧率: {{ profile.params.video.fps }} fps</div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useStreamStore } from '@/stores/stream'

const route = useRoute()
const streamStore = useStreamStore()

const stream = ref(null)
const format = ref('hls')
const playbackUrls = ref([])

async function loadStream() {
  const streams = await streamStore.fetchStreams()
  stream.value = streams.find(s => s.id === route.params.id)

  if (stream.value?.status === 'transcoding') {
    loadPlaybackUrls()
  }
}

async function loadPlaybackUrls() {
  playbackUrls.value = await streamStore.getPlaybackUrls(route.params.id, format.value)
}

function copyUrl(url) {
  navigator.clipboard.writeText(url)
  alert('已复制到剪贴板')
}

function formatDate(date) {
  return new Date(date).toLocaleString('zh-CN')
}

onMounted(loadStream)
</script>

<style scoped>
.stream-detail {
  max-width: 1200px;
  margin: 0 auto;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 2rem;
}

.stream-info {
  background: white;
  padding: 1.5rem;
  border-radius: 8px;
  margin-bottom: 2rem;
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 1rem;
}

.info-group label {
  display: block;
  font-size: 0.85rem;
  color: #666;
  margin-bottom: 0.25rem;
}

.info-group > div {
  font-size: 1.1rem;
  font-weight: 500;
}

.status {
  display: inline-block;
  padding: 0.25rem 0.75rem;
  border-radius: 12px;
  font-size: 0.9rem;
}

.status.transcoding { background: #d1fae5; color: #065f46; }
.status.completed { background: #e5e7eb; color: #374151; }
.status.failed { background: #fee2e2; color: #991b1b; }

.playback-section {
  background: white;
  padding: 1.5rem;
  border-radius: 8px;
  margin-bottom: 2rem;
}

.format-tabs {
  display: flex;
  gap: 0.5rem;
  margin-bottom: 1rem;
}

.tab {
  padding: 0.5rem 1rem;
  border: 1px solid #d1d5db;
  border-radius: 6px;
  background: white;
  cursor: pointer;
}

.tab.active {
  background: #4f46e5;
  color: white;
  border-color: #4f46e5;
}

.playback-urls {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.url-item {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  padding: 1rem;
  background: #f9fafb;
  border-radius: 6px;
}

.url-name {
  font-weight: bold;
}

.url-quality {
  font-size: 0.9rem;
  color: #666;
}

.url-input {
  display: flex;
  gap: 0.5rem;
}

.url-input input {
  flex: 1;
  padding: 0.5rem;
  border: 1px solid #d1d5db;
  border-radius: 6px;
  font-family: monospace;
  font-size: 0.85rem;
}

.btn {
  padding: 0.5rem 1rem;
  border: none;
  border-radius: 6px;
  cursor: pointer;
  transition: opacity 0.2s;
}

.btn:hover { opacity: 0.8; }
.btn-primary { background: #4f46e5; color: white; }
.btn-secondary { background: #e5e7eb; color: #374151; }

.output-profiles {
  background: white;
  padding: 1.5rem;
  border-radius: 8px;
}

h2 {
  margin-bottom: 1rem;
}

.profile-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 1rem;
}

.profile-card {
  padding: 1rem;
  background: #f9fafb;
  border-radius: 6px;
}

.profile-name {
  font-weight: bold;
  margin-bottom: 0.5rem;
}

.profile-details {
  font-size: 0.9rem;
  color: #666;
}

.profile-details > div {
  margin-bottom: 0.25rem;
}
</style>
