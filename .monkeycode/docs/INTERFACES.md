# 接口文档

## HTTP API

### 基础信息

- **Base URL**: `http://localhost:8080/api/v1`
- **Content-Type**: `application/json`
- **认证方式**: Bearer Token (JWT)

### 响应格式

#### 成功响应

```json
{
  "data": { ... }
}
```

#### 错误响应

```json
{
  "error": {
    "code": "ERROR_CODE",
    "message": "错误描述",
    "details": { ... }
  }
}
```

### 健康检查

```
GET /api/v1/health
```

**响应示例**:

```json
{
  "status": "ok",
  "version": "1.0.0"
}
```

---

## 直播流 API

### 创建直播流

```
POST /api/v1/streams
```

**请求体**:

```json
{
  "inputUrl": "rtsp://example.com/live/stream",
  "profiles": [
    {
      "name": "1080p",
      "params": {
        "video": {
          "encoder": "libx264",
          "width": 1920,
          "height": 1080,
          "bitrate": "5000K",
          "fps": 30,
          "preset": "veryfast"
        },
        "audio": {
          "encoder": "aac",
          "bitrate": "128K",
          "sampleRate": 44100,
          "channels": 2
        }
      }
    }
  ]
}
```

**响应示例**:

```json
{
  "id": "stream-xxx",
  "userId": "user-xxx",
  "inputUrl": "rtsp://example.com/live/stream",
  "status": "pending",
  "outputProfiles": [ ... ],
  "playbackUrls": [],
  "stats": { ... },
  "createdAt": "2026-02-04T00:00:00Z",
  "updatedAt": "2026-02-04T00:00:00Z"
}
```

### 获取流列表

```
GET /api/v1/streams
```

**查询参数**:

| 参数 | 类型 | 描述 |
|------|------|------|
| status | string | 按状态过滤 (pending, transcoding, completed, failed) |
| userId | string | 按用户过滤 |

**响应示例**:

```json
{
  "data": [ { ... }, { ... } ]
}
```

### 获取流详情

```
GET /api/v1/streams/:id
```

**响应示例**: 同创建直播流

### 删除流

```
DELETE /api/v1/streams/:id
```

**响应**: `204 No Content`

### 获取流状态

```
GET /api/v1/streams/:id/status
```

**响应示例**:

```json
{
  "streamId": "stream-xxx",
  "status": "transcoding",
  "stats": {
    "startTime": "2026-02-04T00:00:00Z",
    "transcodingDuration": 3600,
    "totalBytesProcessed": 1024000000,
    "disconnectionCount": 2
  }
}
```

### 获取播放地址

```
GET /api/v1/streams/:id/playback?format=hls
```

**查询参数**:

| 参数 | 类型 | 描述 | 可选值 |
|------|------|------|--------|
| format | string | 输出格式 | hls, rtmp |

**响应示例**:

```json
{
  "data": [
    {
      "profileName": "1080p",
      "format": "hls",
      "url": "http://localhost:8080/hls/stream-xxx/1080p/stream.m3u8",
      "quality": {
        "resolution": "1920x1080",
        "bitrate": "5000K",
        "videoEncoder": "libx264"
      }
    }
  ]
}
```

---

## 节点 API

### 获取节点列表

```
GET /api/v1/nodes
```

**响应示例**:

```json
{
  "data": [
    {
      "id": "worker-001",
      "hostname": "worker-001",
      "ip": "192.168.1.100",
      "status": "online",
      "capabilities": {
        "maxConcurrentTasks": 8,
        "cpuCores": 16,
        "memoryGB": 32
      },
      "stats": {
        "cpuUsage": 45.5,
        "memoryUsage": 60.2,
        "currentTasks": 3
      },
      "lastHeartbeat": "2026-02-04T12:00:00Z",
      "createdAt": "2026-02-04T00:00:00Z"
    }
  ]
}
```

### 获取节点详情

```
GET /api/v1/nodes/:id
```

**响应示例**: 同获取节点列表

---

## 配置 API

### 创建输出配置

```
POST /api/v1/configs
```

**请求体**:

```json
{
  "name": "高清1080p",
  "params": {
    "video": {
      "encoder": "libx264",
      "width": 1920,
      "height": 1080,
      "bitrate": "5000K",
      "fps": 30,
      "preset": "veryfast"
    },
    "audio": {
      "encoder": "aac",
      "bitrate": "128K",
      "sampleRate": 44100,
      "channels": 2
    },
    "outputFormats": ["hls", "rtmp"],
    "hlsSegmentDuration": 5,
    "hlsPlaylistSize": 5
  }
}
```

### 获取配置列表

```
GET /api/v1/configs
```

### 更新配置

```
PUT /api/v1/configs/:id
```

### 删除配置

```
DELETE /api/v1/configs/:id
```

---

## 统计 API

### 获取统计数据

```
GET /api/v1/stats
```

**响应示例**:

```json
{
  "data": {
    "activeStreams": 10,
    "totalNodes": 5,
    "onlineNodes": 4,
    "averageLatency": 1.5,
    "averageCpu": 55.2,
    "averageMemory": 60.8,
    "errors": 2,
    "lastUpdated": "2026-02-04T12:00:00Z"
  }
}
```

---

## 审计日志 API

### 获取审计日志

```
GET /api/v1/audit-logs
```

**查询参数**:

| 参数 | 类型 | 描述 |
|------|------|------|
| userId | string | 按用户过滤 |
| action | string | 按操作类型过滤 |
| resourceType | string | 按资源类型过滤 |
| startTime | datetime | 开始时间 |
| endTime | datetime | 结束时间 |
| page | int | 页码 |
| pageSize | int | 每页数量 |

**响应示例**:

```json
{
  "data": [ ... ],
  "pagination": {
    "page": 1,
    "pageSize": 20,
    "total": 100
  }
}
```

---

## WebSocket

### 流状态 WebSocket

```
WS /ws/streams
```

**消息格式**:

```json
{
  "type": "stream.created",
  "streamId": "stream-xxx",
  "oldStatus": "pending",
  "newStatus": "transcoding"
}
```

**消息类型**:

| 类型 | 描述 |
|------|------|
| `stream.created` | 新建流 |
| `stream.status_changed` | 流状态变化 |
| `stream.deleted` | 流删除 |

### 监控数据 WebSocket

```
WS /ws/monitor
```

**消息格式**:

```json
{
  "type": "stats.updated",
  "stats": { ... }
}
```

或

```json
{
  "type": "alert",
  "alert": {
    "id": "alert-xxx",
    "type": "cpu_high",
    "severity": "warning",
    "message": "CPU 使用率超过阈值",
    "context": { ... }
  }
}
```

---

## RabbitMQ 消息格式

### 节点注册消息

```json
{
  "type": "node.register",
  "nodeId": "worker-001",
  "payload": {
    "hostname": "worker-001",
    "ip": "192.168.1.100",
    "cpuCores": "16",
    "memoryGB": "32",
    "maxConcurrentTasks": "8"
  },
  "timestamp": "2026-02-04T00:00:00Z"
}
```

### 节点心跳消息

```json
{
  "type": "node.heartbeat",
  "nodeId": "worker-001",
  "payload": {
    "cpuUsage": "45.5",
    "memoryUsage": "60.2",
    "currentTasks": "3"
  },
  "timestamp": "2026-02-04T00:00:00Z"
}
```

### 任务分配消息

```json
{
  "type": "task.assign",
  "taskId": "task-xxx",
  "streamId": "stream-xxx",
  "inputUrl": "rtsp://example.com/live/stream",
  "outputProfiles": [
    {
      "name": "1080p",
      "params": { ... }
    }
  ]
}
```

### 任务停止消息

```json
{
  "type": "task.stop",
  "taskId": "task-xxx"
}
```

### 任务状态上报消息

```json
{
  "type": "task.status",
  "taskId": "task-xxx",
  "streamId": "stream-xxx",
  "nodeId": "worker-001",
  "timestamp": "2026-02-04T00:00:00Z",
  "status": {
    "state": "transcoding",
    "stats": {
      "fps": 30,
      "bitrate": "5000K",
      "droppedFrames": 0,
      "encodedFrames": 9000,
      "latency": 1.5
    }
  }
}
```

---

## 错误码

| 错误码 | HTTP 状态 | 描述 |
|--------|-----------|------|
| `INVALID_REQUEST` | 400 | 请求参数无效 |
| `UNAUTHORIZED` | 401 | 未授权 |
| `FORBIDDEN` | 403 | 无权限访问 |
| `NOT_FOUND` | 404 | 资源不存在 |
| `CONFLICT` | 409 | 资源冲突 |
| `RATE_LIMIT_EXCEEDED` | 429 | 请求频率过高 |
| `INTERNAL_ERROR` | 500 | 服务器内部错误 |
| `SERVICE_UNAVAILABLE` | 503 | 服务暂时不可用 |
