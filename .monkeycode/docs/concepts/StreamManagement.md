# 流管理

## 概述

流管理器负责管理直播流的完整生命周期，从创建、转码、监控到完成或失败的全过程。

## 流状态

```mermaid
stateDiagram-v2
    [*] --> pending: 创建流
    pending --> connecting: 开始拉流验证
    connecting --> transcoding: FFmpeg 成功拉流
    connecting --> failed: 拉流验证失败
    transcoding --> transcoding: 转码进行中
    transcoding --> disconnected: 输入流断开
    disconnected --> transcoding: 10 秒内自动重连
    disconnected --> completed: 超过 60 秒未恢复
    transcoding --> stopped: 用户主动停止
    transcoding --> failed: FFmpeg 异常退出或连续失败
    completed --> [*]
    failed --> [*]
    stopped --> [*]
```

## 状态说明

| 状态 | 描述 | 可转换状态 |
|------|------|------------|
| pending | 流已创建，等待分配节点和拉流 | connecting, failed |
| connecting | 正在验证输入流可访问性 | transcoding, failed |
| transcoding | 正在执行转码 | disconnected, stopped, failed, completed |
| disconnected | 输入流断开，等待重连 | transcoding, completed |
| completed | 流正常结束 | - |
| failed | 流执行失败 | - |
| stopped | 用户主动停止流 | - |

## 核心操作

### 创建流

```go
func (sm *StreamManager) CreateStream(ctx context.Context, inputURL string, profiles []OutputProfileInfo) (*Stream, error) {
    streamID := uuid.New().String()
    stream := &Stream{
        ID:          streamID,
        InputURL:    inputURL,
        Status:      "pending",
        OutputProfiles: sm.convertProfiles(profiles),
        CreatedAt:   time.Now(),
    }
    sm.streams[streamID] = stream
    sm.notifyEvent(&StreamEvent{
        Type:     "stream.created",
        StreamID: streamID,
    })
    return stream, nil
}
```

### 更新流状态

```go
func (sm *StreamManager) UpdateStreamStatus(id, status string) error {
    stream, exists := sm.streams[id]
    if !exists {
        return ErrStreamNotFound
    }
    oldStatus := stream.Status
    stream.Status = status
    stream.UpdatedAt = time.Now()
    sm.notifyEvent(&StreamEvent{
        Type:      "stream.status_changed",
        StreamID:  id,
        OldStatus: oldStatus,
        NewStatus: status,
    })
    return nil
}
```

### 停止流

```go
func (sm *StreamManager) StopStream(id string) error {
    if err := sm.UpdateStreamStatus(id, "stopped"); err != nil {
        return err
    }
    // 通知管理节点停止对应任务
    return nil
}
```

### 删除流

```go
func (sm *StreamManager) DeleteStream(ctx context.Context, id string) error {
    stream, exists := sm.streams[id]
    if !exists {
        return ErrStreamNotFound
    }
    if stream.Status == "transcoding" {
        if err := sm.StopStream(id); err != nil {
            return err
        }
    }
    delete(sm.streams, id)
    sm.notifyEvent(&StreamEvent{
        Type:     "stream.deleted",
        StreamID: id,
    })
    return nil
}
```

## 重连机制

### 断连检测

- FFmpeg 进程异常退出时检测到断连
- FFmpeg 输出日志中检测到网络错误

### 自动重连

```go
func (sm *StreamManager) handleDisconnection(streamID string) {
    // 增加断连计数
    stream := sm.streams[streamID]
    stream.Stats.DisconnectionCount++

    if stream.Stats.DisconnectionCount >= 3 {
        // 超过最大重试次数，标记为失败
        sm.UpdateStreamStatus(streamID, "failed")
        return
    }

    // 等待 10 秒后重连
    time.After(10 * time.Second, func() {
        sm.reconnectStream(streamID)
    })
}
```

### 超时处理

流断开后：

1. 10 秒内恢复：自动重连，不影响转码任务
2. 超过 60 秒：标记流为已完成，清理资源

## 输出配置

### 预设配置

系统提供多个预设的输出配置：

| 名称 | 分辨率 | 码率 | FPS | 编码器 |
|------|---------|------|-----|--------|
| 1080p | 1920x1080 | 5000K | 30 | libx264 |
| 720p | 1280x720 | 2500K | 30 | libx264 |
| 480p | 854x480 | 1000K | 30 | libx264 |
| 360p | 640x360 | 500K | 30 | libx264 |

### H.265 配置

| 名称 | 分辨率 | 码率 | FPS | 编码器 |
|------|---------|------|-----|--------|
| 1080p | 1920x1080 | 3000K | 30 | libx265 |
| 720p | 1280x720 | 1500K | 30 | libx265 |

### 自定义配置

用户可以自定义以下参数：

- 分辨率（宽 x 高）
- 码率（K/M/G）
- 帧率
- 编码器（H.264/H.265）
- 预设参数
- 输出格式（HLS/RTMP）

## 播放地址生成

### HLS 地址

```
http://{base_url}/hls/{stream_id}/{profile_name}/stream.m3u8
```

### RTMP 地址

```
rtmp://{rtmp_server}/{app}/{stream_id}_{profile_name}
```

### 地址查询

```
GET /api/v1/streams/:id/playback?format=hls
```

响应示例：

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

## WebSocket 推送

### 订阅机制

```go
func (sm *StreamManager) Subscribe() chan *StreamEvent {
    ch := make(chan *StreamEvent, 100)
    sm.subs[ch] = struct{}{}
    return ch
}

func (sm *StreamManager) Unsubscribe(ch chan *StreamEvent) {
    if _, exists := sm.subs[ch]; exists {
        close(ch)
        delete(sm.subs, ch)
    }
}
```

### 事件通知

```go
func (sm *StreamManager) notifyEvent(event *StreamEvent) {
    for ch := range sm.subs {
        select {
        case ch <- event:
        default:
            // 频道满，丢弃事件
        }
    }
}
```

## 数据统计

### 流统计

| 统计项 | 说明 |
|--------|------|
| 开始时间 | 流开始转码的时间 |
| 结束时间 | 流结束转码的时间 |
| 转码时长 | 结束时间 - 开始时间（秒） |
| 处理字节数 | 总处理的字节数 |
| 断连次数 | 流断开的次数 |

### 历史记录

流结束后保存完整信息到数据库：

```sql
INSERT INTO streams (
    id, input_url, status, start_time, end_time,
    transcoding_duration, disconnection_count
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
);
```

## 监控指标

### 流级指标

| 指标 | 说明 |
|------|------|
| 活跃流数量 | 当前状态为 transcoding 的流数 |
| 待处理流数量 | 当前状态为 pending 的流数 |
| 失败流数量 | 当前状态为 failed 的流数 |
| 平均转码时长 | 所有已完成流的平均时长 |
| 平均断连次数 | 所有流的平均断连次数 |

### 输出级指标

| 指标 | 说明 |
|------|------|
| HLS 分片数量 | 当前生成的 HLS 分片数 |
| 输出配置数量 | 每个流使用的输出配置数量 |
| 编码器分布 | H.264 vs H.265 使用比例 |
