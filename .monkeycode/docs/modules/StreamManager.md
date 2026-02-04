# 流管理器

## 概述

流管理器负责管理直播流的完整生命周期，包括创建、状态管理、查询、删除等功能。

## 组件结构

```go
type StreamManager struct {
    ctx        context.Context
    cfg        *config.ManagerConfig
    streams    map[string]*Stream
    streamsMut sync.RWMutex
    subs       map[chan *StreamEvent]struct{}
    subsMut    sync.RWMutex
    stopCh     chan struct{}
}
```

## 流状态

```mermaid
stateDiagram-v2
    [*] --> pending: 创建流
    pending --> connecting: 开始验证
    connecting --> transcoding: FFmpeg 成功拉流
    connecting --> failed: 验证失败
    transcoding --> transcoding: 转码进行中
    transcoding --> disconnected: 流断开
    disconnected --> transcoding: 10 秒内恢复
    disconnected --> completed: 超过 60 秒
    transcoding --> stopped: 主动停止
    transcoding --> failed: FFmpeg 异常
    completed --> [*]
    failed --> [*]
    stopped --> [*]
```

## 核心操作

### 创建流

```go
func (sm *StreamManager) CreateStream(ctx context.Context, inputURL string, profiles []OutputProfileInfo) (*Stream, error) {
    streamID := uuid.New().String()

    stream := &Stream{
        Stream: &models.Stream{
            ID:          streamID,
            InputURL:    inputURL,
            Status:      "pending",
            OutputProfiles: sm.convertProfiles(profiles),
            CreatedAt:   time.Now(),
        },
    }

    sm.streamsMut.Lock()
    sm.streams[streamID] = stream
    sm.streamsMut.Unlock()

    sm.notifyEvent(&models.StreamEvent{
        Type:     "stream.created",
        StreamID: streamID,
    })

    return stream.Stream, nil
}
```

### 列出流

```go
func (sm *StreamManager) ListStreams(ctx context.Context, filters StreamFilters) ([]*models.Stream, error) {
    sm.streamsMut.RLock()
    defer sm.streamsMut.RUnlock()

    var result []*models.Stream
    for _, stream := range sm.streams {
        if filters.Status != "" && stream.Status != filters.Status {
            continue
        }
        if filters.UserID != "" && stream.UserID != filters.UserID {
            continue
        }
        result = append(result, stream.Stream)
    }

    return result, nil
}
```

### 获取流详情

```go
func (sm *StreamManager) GetStream(ctx context.Context, id string) (*models.Stream, error) {
    sm.streamsMut.RLock()
    defer sm.streamsMut.RUnlock()

    stream, exists := sm.streams[id]
    if !exists {
        return nil, ErrStreamNotFound
    }

    return stream.Stream, nil
}
```

### 删除流

```go
func (sm *StreamManager) DeleteStream(ctx context.Context, id string) error {
    sm.streamsMut.Lock()
    defer sm.streamsMut.Unlock()

    stream, exists := sm.streams[id]
    if !exists {
        return ErrStreamNotFound
    }

    // 如果正在转码，先停止
    if stream.Status == "transcoding" {
        if err := sm.StopStream(id); err != nil {
            return err
        }
    }

    delete(sm.streams, id)

    sm.notifyEvent(&models.StreamEvent{
        Type:     "stream.deleted",
        StreamID: id,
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

    // 通知调度器停止任务
    // ...

    return nil
}
```

### 更新流状态

```go
func (sm *StreamManager) UpdateStreamStatus(id, status string) error {
    sm.streamsMut.Lock()
    defer sm.streamsMut.Unlock()

    stream, exists := sm.streams[id]
    if !exists {
        return ErrStreamNotFound
    }

    oldStatus := stream.Status
    stream.Status = status
    stream.UpdatedAt = time.Now()

    sm.notifyEvent(&models.StreamEvent{
        Type:      "stream.status_changed",
        StreamID:  id,
        OldStatus: oldStatus,
        NewStatus: status,
    })

    return nil
}
```

## 播放地址

### 生成播放地址

```go
func (sm *StreamManager) generatePlaybackUrls(stream *Stream, format string) []models.PlaybackUrl {
    baseURL := sm.cfg.API.BaseURL
    var result []models.PlaybackUrl

    for _, profile := range stream.OutputProfiles {
        if format == "hls" {
            result = append(result, models.PlaybackUrl{
                ProfileName: profile.Name,
                Format:      "hls",
                URL:         baseURL + "/hls/" + stream.ID + "/" + profile.Name + "/stream.m3u8",
                Quality: models.QualityInfo{
                    Resolution:     profile.Params.Video.Width + "x" + profile.Params.Video.Height,
                    Bitrate:        profile.Params.Video.Bitrate,
                    VideoEncoder:   profile.Params.Video.Encoder,
                },
            })
        } else if format == "rtmp" {
            result = append(result, models.PlaybackUrl{
                ProfileName: profile.Name,
                Format:      "rtmp",
                URL:         "rtmp://" + sm.cfg.RTMPServer.Addr + "/" + sm.cfg.RTMPServer.App + "/" + stream.ID + "_" + profile.Name,
                Quality: models.QualityInfo{
                    Resolution:     profile.Params.Video.Width + "x" + profile.Params.Video.Height,
                    Bitrate:        profile.Params.Video.Bitrate,
                    VideoEncoder:   profile.Params.Video.Encoder,
                },
            })
        }
    }

    return result
}
```

### 获取播放地址

```go
func (sm *StreamManager) GetPlaybackUrls(ctx context.Context, id, format string) ([]models.PlaybackUrl, error) {
    stream, err := sm.GetStream(ctx, id)
    if err != nil {
        return nil, err
    }

    if stream.Status != "transcoding" {
        return nil, ErrStreamNotReady
    }

    return sm.generatePlaybackUrls(stream, format), nil
}
```

## 重连机制

### 断连检测

```go
func (sm *StreamManager) handleDisconnection(streamID string) {
    stream := sm.streams[streamID]

    stream.Stats.DisconnectionCount++

    if stream.Stats.DisconnectionCount >= 3 {
        sm.UpdateStreamStatus(streamID, "failed")
        return
    }

    // 等待 10 秒后重连
    go func() {
        time.Sleep(10 * time.Second)
        sm.reconnectStream(streamID)
    }()
}
```

### 自动重连

```go
func (sm *StreamManager) reconnectStream(streamID string) {
    // 检查流是否还存在且可以重连
    stream, exists := sm.streams[streamID]
    if !exists {
        return
    }

    // 重新提交转码任务
    // ...

    log.Info().Str("streamId", streamID).Msg("Stream reconnected")
}
```

### 超时处理

```go
func (sm *StreamManager) checkStreamTimeout() {
    for streamID, stream := range sm.streams {
        if stream.Status == "disconnected" {
            timeSinceDisconnect := time.Since(stream.UpdatedAt)

            if timeSinceDisconnect > 60*time.Second {
                sm.UpdateStreamStatus(streamID, "completed")
                log.Info().
                    Str("streamId", streamID).
                    Msg("Stream timeout, marked as completed")
            }
        }
    }
}
```

## WebSocket 事件

### 事件订阅

```go
func (sm *StreamManager) Subscribe() chan *StreamEvent {
    ch := make(chan *StreamEvent, 100)
    sm.subsMut.Lock()
    defer sm.subsMut.Unlock()
    sm.subs[ch] = struct{}{}
    return ch
}

func (sm *StreamManager) Unsubscribe(ch chan *StreamEvent) {
    sm.subsMut.Lock()
    defer sm.subsMut.Unlock()
    if _, exists := sm.subs[ch]; exists {
        close(ch)
        delete(sm.subs, ch)
    }
}
```

### 事件通知

```go
func (sm *StreamManager) notifyEvent(event *StreamEvent) {
    sm.subsMut.RLock()
    defer sm.subsMut.RUnlock()

    for ch := range sm.subs {
        select {
        case ch <- event:
        default:
            log.Warn().Msg("Event channel full, dropping event")
        }
    }
}
```

### 事件类型

| 类型 | 描述 |
|------|------|
| stream.created | 新建流 |
| stream.status_changed | 流状态变化 |
| stream.deleted | 流删除 |

## 配置参数

```yaml
hls:
  segment_duration: 5       # HLS 分片时长（秒）
  playlist_size: 5          # 播放列表大小
  retention_hours: 24        # 分片保留时长（小时）
  output_dir: "/output/hls" # HLS 输出目录

rtmp_server:
  addr: "localhost:1935"
  app: "live"
```

## 监控指标

### 流级指标

| 指标 | 说明 |
|------|------|
| 总流数量 | 所有创建的流数量 |
| 活跃流数量 | 状态为 transcoding 的流数量 |
| 待处理流数量 | 状态为 pending 的流数量 |
| 失败流数量 | 状态为 failed 的流数量 |
| 平均转码时长 | 已完成流的平均时长 |
| 平均断连次数 | 所有流的平均断连次数 |

### 分辨率分布

```go
分辨率分布 = {
    "1080p": count,
    "720p": count,
    "480p": count,
    "360p": count
}
```

## 数据持久化

### 数据库表

```sql
CREATE TABLE streams (
    id VARCHAR(64) PRIMARY KEY,
    user_id UUID REFERENCES users(id),
    input_url VARCHAR(500) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    assigned_node_id VARCHAR(64) REFERENCES nodes(id),
    input_video_width INTEGER,
    input_video_height INTEGER,
    input_video_fps INTEGER,
    input_video_codec VARCHAR(20),
    input_audio_codec VARCHAR(20),
    start_time TIMESTAMP WITH TIME ZONE,
    end_time TIMESTAMP WITH TIME ZONE,
    transcoding_duration INTEGER DEFAULT 0,
    total_bytes_processed BIGINT DEFAULT 0,
    disconnection_count INTEGER DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_streams_user_id ON streams(user_id);
CREATE INDEX idx_streams_status ON streams(status);
CREATE INDEX idx_streams_assigned_node_id ON streams(assigned_node_id);
```

### 历史统计

```sql
CREATE TABLE stream_stats (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    stream_id VARCHAR(64) REFERENCES streams(id) ON DELETE CASCADE,
    node_id VARCHAR(64) REFERENCES nodes(id),
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL,
    fps DECIMAL(10,2),
    bitrate VARCHAR(20),
    dropped_frames INTEGER,
    encoded_frames INTEGER,
    latency DECIMAL(10,3)
);

CREATE INDEX idx_stream_stats_stream_id_timestamp
ON stream_stats(stream_id, timestamp DESC);
```

## 扩展点

### 流复制

支持流复制功能：

```go
func (sm *StreamManager) CloneStream(sourceID string) (*models.Stream, error) {
    source, err := sm.GetStream(context.Background(), sourceID)
    if err != nil {
        return nil, err
    }

    return sm.CreateStream(context.Background(), source.InputURL, convertProfiles(source.OutputProfiles))
}
```

### 批量操作

支持批量创建和删除：

```go
func (sm *StreamManager) BatchCreateStreams(inputs []StreamInput) ([]*models.Stream, error) {
    var results []*models.Stream
    for _, input := range inputs {
        stream, err := sm.CreateStream(context.Background(), input.InputURL, input.Profiles)
        if err != nil {
            log.Error().Err(err).Msg("Failed to create stream")
            continue
        }
        results = append(results, stream)
    }
    return results, nil
}
```

### 流模板

预设流模板，快速创建：

```json
{
  "templates": [
    {
      "name": "标准直播",
      "profiles": ["1080p", "720p", "480p"]
    },
    {
      "name": "高清直播",
      "profiles": ["1080p", "720p"]
    },
    {
      "name": "移动端直播",
      "profiles": ["720p", "480p", "360p"]
    }
  ]
}
```
