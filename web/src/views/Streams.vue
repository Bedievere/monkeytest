<template>
  <div class="streams">
    <div class="header">
      <h1>直播流管理</h1>
      <button class="btn-primary" @click="showCreateModal = true">创建直播流</button>
    </div>

    <div class="stream-list" v-if="!streamStore.loading">
      <div
        v-for="stream in streamStore.streams"
        :key="stream.id"
        class="stream-card"
      >
        <div class="stream-info">
          <div class="stream-id">{{ stream.id.slice(0, 8) }}</div>
          <div class="stream-url">{{ stream.inputUrl }}</div>
          <div :class="['status', stream.status]">{{ stream.status }}</div>
        </div>
        <div class="stream-actions">
          <router-link :to="`/streams/${stream.id}`" class="btn btn-secondary">详情</router-link>
          <button class="btn btn-danger" @click="handleDelete(stream.id)">删除</button>
        </div>
      </div>
    </div>

    <div v-else class="loading">加载中...</div>

    <div v-if="streamStore.streams.length === 0 && !streamStore.loading" class="empty">
      暂无直播流
    </div>

    <div v-if="showCreateModal" class="modal-overlay" @click.self="showCreateModal = false">
      <div class="modal">
        <h2>创建直播流</h2>
        <form @submit.prevent="handleCreate">
          <div class="form-group">
            <label>输入流地址 (RTSP/RTMP)</label>
            <input
              v-model="formData.inputUrl"
              type="text"
              placeholder="rtsp://example.com/live/stream"
              required
            />
          </div>
          <div class="form-group">
            <label>输出配置</label>
            <select v-model="formData.profile">
              <option value="1080p">1080p (H.264)</option>
              <option value="720p">720p (H.264)</option>
              <option value="480p">480p (H.264)</option>
              <option value="360p">360p (H.264)</option>
            </select>
          </div>
          <div class="modal-actions">
            <button type="button" class="btn btn-secondary" @click="showCreateModal = false">取消</button>
            <button type="submit" class="btn btn-primary">创建</button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useStreamStore } from '@/stores/stream'

const streamStore = useStreamStore()

const showCreateModal = ref(false)
const formData = ref({
  inputUrl: '',
  profile: '1080p'
})

function handleCreate() {
  streamStore.createStream(formData.value.inputUrl, [{
    name: formData.value.profile,
    params: {
      video: {
        encoder: 'libx264',
        width: 1920,
        height: 1080,
        bitrate: '5000K',
        fps: 30,
        preset: 'veryfast'
      },
      audio: {
        encoder: 'aac',
        bitrate: '128K',
        sampleRate: 44100,
        channels: 2
      }
    }
  }])
  showCreateModal.value = false
  formData.value.inputUrl = ''
}

function handleDelete(id) {
  if (confirm('确定要删除这个直播流吗？')) {
    streamStore.deleteStream(id)
  }
}

onMounted(() => {
  streamStore.fetchStreams()
})
</script>

<style scoped>
.streams {
  max-width: 1200px;
  margin: 0 auto;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1.5rem;
}

.stream-list {
  display: grid;
  gap: 1rem;
}

.stream-card {
  background: white;
  padding: 1rem;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0,0,0,0.1);
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.stream-info {
  display: flex;
  align-items: center;
  gap: 1rem;
}

.stream-id {
  font-family: monospace;
  font-weight: bold;
  color: #4f46e5;
}

.stream-url {
  max-width: 500px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.status {
  padding: 0.25rem 0.75rem;
  border-radius: 12px;
  font-size: 0.85rem;
  font-weight: 500;
}

.status.pending { background: #fef3c7; color: #92400e; }
.status.connecting { background: #dbeafe; color: #1e40af; }
.status.transcoding { background: #d1fae5; color: #065f46; }
.status.completed { background: #e5e7eb; color: #374151; }
.status.failed { background: #fee2e2; color: #991b1b; }

.stream-actions {
  display: flex;
  gap: 0.5rem;
}

.btn {
  padding: 0.5rem 1rem;
  border-radius: 6px;
  border: none;
  cursor: pointer;
  font-size: 0.9rem;
  transition: opacity 0.2s;
}

.btn:hover { opacity: 0.8; }

.btn-primary { background: #4f46e5; color: white; }
.btn-secondary { background: #e5e7eb; color: #374151; }
.btn-danger { background: #fee2e2; color: #991b1b; }

.btn-primary, .btn-secondary { text-decoration: none; display: inline-block; }

.loading, .empty {
  text-align: center;
  padding: 3rem;
  color: #666;
}

.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0,0,0,0.5);
  display: flex;
  align-items: center;
  justify-content: center;
}

.modal {
  background: white;
  padding: 2rem;
  border-radius: 8px;
  width: 400px;
  max-width: 90%;
}

.modal h2 {
  margin-bottom: 1.5rem;
}

.form-group {
  margin-bottom: 1rem;
}

.form-group label {
  display: block;
  margin-bottom: 0.5rem;
  font-weight: 500;
}

.form-group input,
.form-group select {
  width: 100%;
  padding: 0.5rem;
  border: 1px solid #d1d5db;
  border-radius: 6px;
  font-size: 1rem;
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 0.5rem;
  margin-top: 1.5rem;
}
</style>
