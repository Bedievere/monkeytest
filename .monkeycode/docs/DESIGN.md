# 视频流转码管理系统 - 设计文档

## 文档信息

| 项目 | 视频流转码管理系统 |
|------|------------------|
| 版本 | 1.0.0 |
| 创建日期 | 2026-02-04 |
| 文档类型 | 技术设计文档 |

---

## 目录

1. [系统概述](#系统概述)
2. [设计目标](#设计目标)
3. [架构设计](#架构设计)
4. [模块设计](#模块设计)
5. [数据模型](#数据模型)
6. [接口设计](#接口设计)
7. [部署架构](#部署架构)
8. [安全设计](#安全设计)
9. [性能优化](#性能优化)
10. [监控与告警](#监控与告警)
11. [容错与恢复](#容错与恢复)
12. [扩展性设计](#扩展性设计)

---

## 系统概述

### 系统定位

视频流转码管理系统是一个基于 FFmpeg 的分布式在线视频流实时转码管理平台。该系统采用管理节点与多个转码节点分离的架构，支持 RTSP 和 RTMP 协议拉取输入流，输出 HLS 和 RTMP 格式的转码流，适用于直播、监控、视频会议等场景。

### 核心价值

1. **高效转码**: 基于 FFmpeg 的专业转码引擎，支持 H.264/H.265 视频编码和 AAC 音频编码
2. **分布式架构**: 支持多转码节点并行处理，可弹性扩展处理能力
3. **实时监控**: 全面的系统监控和告警机制，实时掌握转码状态
4. **灵活配置**: 支持多分辨率、多码率输出配置，适应不同网络环境
5. **低延迟**: 转码延迟控制在 3 秒以内，满足实时性要求

### 系统边界

**包含范围**:
- 视频流拉取（RTSP/RTMP）
- 实时转码处理
- 多路输出生成（HLS/RTMP）
- 任务调度与负载均衡
- 节点管理与监控
- Web 管理界面

**不包含范围**:
- 视频推流服务（输入流需由外部提供）
- 视频存储归档
- 内容分发网络（CDN）
- 用户认证与权限管理（基础认证除外）

---

## 设计目标

### 功能目标

1. **流管理**
   - 支持创建、查询、删除直播流
   - 支持流的启停控制
   - 支持流状态实时监控

2. **转码能力**
   - 支持 RTSP 和 RTMP 协议输入
   - 支持 H.264 和 H.265 视频编码
   - 支持 AAC 音频编码
   - 支持多路同时转码输出
   - 支持 HLS 和 RTMP 输出格式

3. **任务调度**
   - 智能负载均衡
   - 节点资源监控
   - 任务失败自动重试
   - 任务优先级管理

4. **监控告警**
   - 系统级监控（节点、任务、资源）
   - 流级监控（帧率、码率、延迟）
   - 异常告警通知
   - 历史数据统计

### 非功能目标

1. **性能指标**
   - 转码延迟 < 3 秒
   - 单节点支持至少 8 路并发转码（1080p）
   - 系统可用性 > 99.5%
   - API 响应时间 < 200ms

2. **可扩展性**
   - 支持动态增减转码节点
   - 支持 100+ 并发流转码
   - 支持集群化部署

3. **可靠性**
   - 单节点故障不影响其他节点
   - 任务失败自动恢复
   - 数据持久化保证

4. **安全性**
   - API 认证与授权
   - 数据传输加密
   - 敏感信息保护

5. **可维护性**
   - 清晰的代码结构
   - 完善的日志记录
   - 详细的文档

---

## 架构设计

### 整体架构

系统采用分布式微服务架构，分为管理节点和转码节点两层。

```mermaid
graph TB
    subgraph "客户端层"
        WebUI[Web 管理界面]
        APIClient[API 客户端]
    end

    subgraph "API 网关层"
        Gateway[API 网关]
        Auth[认证服务]
        WS[WebSocket 服务]
    end

    subgraph "管理节点"
        Scheduler[任务调度器]
        NodeMgr[节点管理器]
        StreamMgr[流管理器]
        ConfigMgr[配置管理器]
        Monitor[监控服务]
        DB[(PostgreSQL)]
        Redis[(Redis)]
    end

    subgraph "消息队列"
        RabbitMQ[RabbitMQ]
    end

    subgraph "转码节点池"
        Worker1[转码节点 1]
        Worker2[转码节点 2]
        WorkerN[转码节点 N]
    end

    subgraph "存储层"
        HLSFiles[HLS 分片文件]
        Logs[日志文件]
    end

    WebUI --> Gateway
    APIClient --> Gateway
    WebUI --> WS
    APIClient --> WS

    Gateway --> Auth
    Gateway --> Scheduler
    Gateway --> StreamMgr
    Gateway --> NodeMgr
    Gateway --> ConfigMgr
    Gateway --> Monitor

    Scheduler --> RabbitMQ
    NodeMgr --> RabbitMQ
    RabbitMQ --> Worker1
    RabbitMQ --> Worker2
    RabbitMQ --> WorkerN

    StreamMgr --> DB
    Monitor --> DB
    NodeMgr --> DB

    StreamMgr --> Redis
    Monitor --> Redis

    StreamMgr --> WS
    Monitor --> WS

    Worker1 --> HLSFiles
    Worker2 --> HLSFiles
    WorkerN --> HLSFiles

    Worker1 --> Logs
    Worker2 --> Logs
    WorkerN --> Logs
```

### 分层说明

#### 1. 客户端层

**Web 管理界面**
- 基于 Vue 3 的单页应用
- 提供流管理、节点监控、统计可视化等功能
- 使用 WebSocket 实现实时数据更新

**API 客户端**
- RESTful API 接口
- 支持外部系统集成
- 提供 JWT 认证

#### 2. API 网关层

**API 网关**
- 统一请求入口
- 路由分发
- 请求日志记录
- CORS 处理
- 限流与熔断

**认证服务**
- JWT Token 签发与验证
- 用户身份验证
- 权限控制

**WebSocket 服务**
- 实时状态推送
- 流状态更新通知
- 监控数据推送
- 告警消息推送

#### 3. 管理节点

管理节点是系统的核心控制中心，包含以下组件：

| 组件 | 职责 | 位置 |
|------|------|------|
| 任务调度器 | 任务分配、负载均衡 | `internal/manager/scheduler` |
| 节点管理器 | 节点注册、心跳、状态管理 | `internal/manager/nodemgr` |
| 流管理器 | 流的 CRUD 操作、状态管理 | `internal/manager/streammgr` |
| 配置管理器 | 输出配置的 CRUD 操作 | `internal/manager/configmgr` |
| 监控服务 | 统计收集、告警通知 | `internal/manager/monitor` |

#### 4. 转码节点

转码节点执行实际的转码任务，包含以下组件：

| 组件 | 职责 | 位置 |
|------|------|------|
| 任务执行器 | FFmpeg 任务执行和管理 | `internal/worker/task` |
| FFmpeg 解析器 | 命令生成和日志解析 | `internal/worker/parser` |
| 状态上报器 | 任务状态上报 | `internal/worker/reporter` |
| FFmpeg 进程管理 | FFmpeg 进程生命周期管理 | `internal/worker/ffmpeg` |

#### 5. 基础设施层

| 组件 | 技术 | 用途 |
|------|------|------|
| 消息队列 | RabbitMQ | 节点间通信、任务分发 |
| 数据库 | PostgreSQL | 持久化存储 |
| 缓存 | Redis | 热点数据缓存、会话管理 |
| 文件存储 | 共享存储/NFS | HLS 分片文件 |

---

## 模块设计

### 任务调度器 (Scheduler)

#### 职责
- 接收转码任务
- 选择最优转码节点
- 分发任务到目标节点
- 处理任务失败和重试

#### 核心算法

**节点选择算法**

综合考虑以下因素选择最优节点：
1. CPU 使用率（权重 40%）
2. 内存使用率（权重 30%）
3. 当前任务数（权重 30%）

```go
score = cpuUsage * 0.4 + memoryUsage * 0.3 +
        (currentTasks / maxTasks) * 0.3
```

选择得分最低的节点，表示负载最轻。

#### 任务调度流程

```mermaid
sequenceDiagram
    participant API
    participant StreamMgr
    participant Scheduler
    participant NodeMgr
    participant RabbitMQ
    participant Worker

    API->>StreamMgr: POST /streams
    StreamMgr->>StreamMgr: 创建流记录
    StreamMgr->>Scheduler: 提交转码任务
    Scheduler->>NodeMgr: 获取在线节点
    NodeMgr-->>Scheduler: 返回节点列表
    Scheduler->>Scheduler: 计算节点得分
    Scheduler->>NodeMgr: 检查节点可用性
    NodeMgr-->>Scheduler: 返回可用节点
    Scheduler->>RabbitMQ: 发布任务消息
    RabbitMQ->>Worker: 投递任务
    Worker-->>Scheduler: 确认接收
    Scheduler->>StreamMgr: 更新任务状态
```

#### 配置参数

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| workers | int | 5 | 调度工作协程数 |
| taskQueueSize | int | 1000 | 任务队列大小 |
| maxRetries | int | 3 | 最大重试次数 |
| retryInterval | duration | 30s | 重试间隔 |

---

### 节点管理器 (NodeManager)

#### 职责
- 节点注册与注销
- 节点心跳监控
- 节点状态维护
- 任务分配与回收

#### 节点状态机

```mermaid
stateDiagram-v2
    [*] --> Registering: 注册
    Registering --> Online: 注册成功
    Registering --> Failed: 注册失败
    Online --> Online: 心跳更新
    Online --> Offline: 心跳超时
    Offline --> Online: 重新注册
    Offline --> Failed: 超时未恢复
    Failed --> [*]
```

#### 节点信息结构

```go
type Node struct {
    ID            string        // 节点唯一标识
    Hostname      string        // 主机名
    IP            string        // IP 地址
    Status        string        // 状态: online/offline/failed
    Capabilities  Capabilities  // 能力配置
    Stats         NodeStats      // 实时统计
    LastHeartbeat time.Time     // 最后心跳时间
    CreatedAt     time.Time     // 创建时间
}

type Capabilities struct {
    MaxConcurrentTasks int // 最大并发任务数
    CPUCores          int // CPU 核心数
    MemoryGB          int // 内存大小（GB）
}

type NodeStats struct {
    CPUUsage      float64 // CPU 使用率 (%)
    MemoryUsage   float64 // 内存使用率 (%)
    CurrentTasks  int     // 当前任务数
}
```

#### 心跳机制

- 节点每 15 秒发送一次心跳
- 管理节点记录最后心跳时间
- 60 秒未收到心跳标记为离线
- 300 秒未恢复标记为失败

---

### 流管理器 (StreamManager)

#### 职责
- 流的 CRUD 操作
- 流状态管理
- 流任务管理
- 播放地址生成

#### 流状态机

```mermaid
stateDiagram-v2
    [*] --> Pending: 创建流
    Pending --> Analyzing: 开始拉流
    Analyzing --> Transcoding: 分析成功
    Analyzing --> Failed: 分析失败
    Transcoding --> Transcoding: 转码中
    Transcoding --> Stopped: 停止
    Transcoding --> Failed: 失败
    Stopped --> [*]
    Failed --> [*]
```

#### 流信息结构

```go
type Stream struct {
    ID              string           // 流唯一标识
    UserID          string           // 用户 ID
    InputURL        string           // 输入流地址
    Status          string           // 状态
    AssignedNodeID  string           // 分配的节点 ID
    InputInfo       *InputInfo       // 输入流信息
    OutputProfiles  []OutputProfile  // 输出配置
    PlaybackUrls    []PlaybackUrl    // 播放地址
    Stats           StreamStats      // 统计信息
    CreatedAt       time.Time        // 创建时间
    UpdatedAt       time.Time        // 更新时间
}
```

#### 关键操作

1. **创建流**
   - 验证输入流地址
   - 创建流记录（状态: pending）
   - 提交转码任务到调度器

2. **分析流**
   - 启动 FFmpeg 分析输入流
   - 获取分辨率、帧率、编码格式等信息
   - 更新流状态为 transcoding

3. **删除流**
   - 停止转码任务
   - 清理 HLS 分片文件
   - 删除流记录

---

### 任务执行器 (TaskExecutor)

#### 职责
- 接收转码任务
- 生成 FFmpeg 命令
- 启动 FFmpeg 进程
- 监控任务状态
- 处理任务异常

#### 任务执行流程

```mermaid
sequenceDiagram
    participant RabbitMQ
    participant TaskExec
    participant FFmpegParser
    participant FFmpeg
    participant Reporter
    participant Manager

    RabbitMQ->>TaskExec: 接收任务消息
    TaskExec->>FFmpegParser: 解析任务参数
    FFmpegParser-->>TaskExec: FFmpeg 命令行
    TaskExec->>FFmpeg: 启动进程
    FFmpeg-->>TaskExec: 进程 ID
    loop 每 5 秒
        TaskExec->>FFmpeg: 获取日志
        FFmpeg-->>TaskExec: 输出日志
        TaskExec->>FFmpegParser: 解析日志
        FFmpegParser-->>TaskExec: 转码状态
        TaskExec->>Reporter: 上报状态
        Reporter->>Manager: 状态更新
    end
    FFmpeg-->>TaskExec: 进程退出
    TaskExec->>Reporter: 上报最终状态
    Reporter->>Manager: 任务完成
```

#### FFmpeg 命令生成

**HLS 输出示例**

```bash
ffmpeg -i rtsp://example.com/live/stream \
  -c:v libx264 \
  -preset veryfast \
  -b:v 5000k \
  -maxrate 5000k \
  -bufsize 10000k \
  -g 30 \
  -c:a aac \
  -b:a 128k \
  -ar 44100 \
  -ac 2 \
  -f hls \
  -hls_time 5 \
  -hls_list_size 5 \
  -hls_flags independent_segments \
  /hls/stream-id/1080p/stream.m3u8
```

**RTMP 输出示例**

```bash
ffmpeg -i rtsp://example.com/live/stream \
  -c:v libx264 \
  -preset veryfast \
  -b:v 5000k \
  -maxrate 5000k \
  -bufsize 10000k \
  -c:a aac \
  -b:a 128k \
  -ar 44100 \
  -ac 2 \
  -f flv \
  rtmp://rtmp-server/live/stream-id-1080p
```

---

### 监控服务 (Monitor)

#### 职责
- 收集系统级统计
- 收集流级统计
- 监控阈值检测
- 生成告警通知
- 提供监控 API

#### 监控指标

**系统级指标**

| 指标 | 类型 | 说明 | 阈值 |
|------|------|------|------|
| activeStreams | gauge | 活跃流数量 | - |
| totalNodes | gauge | 总节点数 | - |
| onlineNodes | gauge | 在线节点数 | - |
| averageCpu | gauge | 平均 CPU 使用率 | 警告: 80%, 严重: 90% |
| averageMemory | gauge | 平均内存使用率 | 警告: 85%, 严重: 90% |
| averageLatency | gauge | 平均转码延迟 | 警告: 2s, 严重: 3s |
| errors | counter | 错误计数 | - |

**流级指标**

| 指标 | 类型 | 说明 |
|------|------|------|
| fps | gauge | 帧率 |
| bitrate | gauge | 码率 |
| droppedFrames | counter | 丢帧数 |
| encodedFrames | counter | 编码帧数 |
| latency | gauge | 转码延迟 |

#### 告警规则

| 告警类型 | 条件 | 级别 |
|---------|------|------|
| CPU 使用率过高 | 节点 CPU > 90% | 严重 |
| 内存使用率过高 | 节点内存 > 90% | 严重 |
| 转码延迟过高 | 流延迟 > 3s | 严重 |
| 节点离线 | 心跳超时 > 60s | 警告 |
| 任务失败 | FFmpeg 退出码非 0 | 警告 |

---

## 数据模型

### 数据库设计

#### 表：nodes

```sql
CREATE TABLE nodes (
    id VARCHAR(64) PRIMARY KEY,
    hostname VARCHAR(255) NOT NULL,
    ip VARCHAR(64) NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'offline',
    max_concurrent_tasks INT NOT NULL,
    cpu_cores INT NOT NULL,
    memory_gb INT NOT NULL,
    cpu_usage DECIMAL(5,2),
    memory_usage DECIMAL(5,2),
    current_tasks INT DEFAULT 0,
    last_heartbeat TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_nodes_status ON nodes(status);
CREATE INDEX idx_nodes_last_heartbeat ON nodes(last_heartbeat);
```

#### 表：streams

```sql
CREATE TABLE streams (
    id VARCHAR(64) PRIMARY KEY,
    user_id VARCHAR(64) NOT NULL,
    input_url TEXT NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'pending',
    assigned_node_id VARCHAR(64),
    input_width INT,
    input_height INT,
    input_fps INT,
    input_video_codec VARCHAR(32),
    input_audio_codec VARCHAR(32),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_streams_user_id ON streams(user_id);
CREATE INDEX idx_streams_status ON streams(status);
CREATE INDEX idx_streams_assigned_node ON streams(assigned_node_id);
```

#### 表：output_profiles

```sql
CREATE TABLE output_profiles (
    id VARCHAR(64) PRIMARY KEY,
    stream_id VARCHAR(64) NOT NULL REFERENCES streams(id) ON DELETE CASCADE,
    name VARCHAR(64) NOT NULL,
    video_encoder VARCHAR(32) NOT NULL,
    video_width INT NOT NULL,
    video_height INT NOT NULL,
    video_bitrate VARCHAR(16) NOT NULL,
    video_fps INT NOT NULL,
    video_preset VARCHAR(32) NOT NULL,
    audio_encoder VARCHAR(32) NOT NULL,
    audio_bitrate VARCHAR(16) NOT NULL,
    audio_sample_rate INT NOT NULL,
    audio_channels INT NOT NULL,
    output_formats TEXT NOT NULL,
    hls_segment_duration INT,
    hls_playlist_size INT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_output_profiles_stream_id ON output_profiles(stream_id);
```

#### 表：tasks

```sql
CREATE TABLE tasks (
    id VARCHAR(64) PRIMARY KEY,
    stream_id VARCHAR(64) NOT NULL REFERENCES streams(id) ON DELETE CASCADE,
    node_id VARCHAR(64) NOT NULL REFERENCES nodes(id) ON DELETE SET NULL,
    output_profile_id VARCHAR(64) NOT NULL REFERENCES output_profiles(id) ON DELETE CASCADE,
    status VARCHAR(32) NOT NULL DEFAULT 'pending',
    ffmpeg_pid INT,
    fps DECIMAL(10,2),
    bitrate VARCHAR(16),
    dropped_frames INT DEFAULT 0,
    encoded_frames INT DEFAULT 0,
    latency DECIMAL(10,2),
    error TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_tasks_stream_id ON tasks(stream_id);
CREATE INDEX idx_tasks_node_id ON tasks(node_id);
CREATE INDEX idx_tasks_status ON tasks(status);
```

#### 表：configs

```sql
CREATE TABLE configs (
    id VARCHAR(64) PRIMARY KEY,
    name VARCHAR(128) NOT NULL UNIQUE,
    params JSONB NOT NULL,
    created_by VARCHAR(64) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_configs_name ON configs(name);
```

#### 表：alerts

```sql
CREATE TABLE alerts (
    id VARCHAR(64) PRIMARY KEY,
    type VARCHAR(64) NOT NULL,
    severity VARCHAR(32) NOT NULL,
    stream_id VARCHAR(64) REFERENCES streams(id) ON DELETE SET NULL,
    node_id VARCHAR(64) REFERENCES nodes(id) ON DELETE SET NULL,
    message TEXT NOT NULL,
    context JSONB,
    acknowledged BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_alerts_severity ON alerts(severity);
CREATE INDEX idx_alerts_acknowledged ON alerts(acknowledged);
CREATE INDEX idx_alerts_created_at ON alerts(created_at);
```

#### 表：audit_logs

```sql
CREATE TABLE audit_logs (
    id BIGSERIAL PRIMARY KEY,
    user_id VARCHAR(64),
    action VARCHAR(64) NOT NULL,
    resource_type VARCHAR(64) NOT NULL,
    resource_id VARCHAR(64),
    ip_address VARCHAR(64),
    user_agent TEXT,
    request_data JSONB,
    response_status INT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_audit_logs_user_id ON audit_logs(user_id);
CREATE INDEX idx_audit_logs_action ON audit_logs(action);
CREATE INDEX idx_audit_logs_resource_type ON audit_logs(resource_type);
CREATE INDEX idx_audit_logs_created_at ON audit_logs(created_at);
```

### Redis 数据结构

#### 流状态缓存

```
Key: stream:{streamId}:status
Type: string
Value: transcoding
TTL: 3600
```

#### 节点状态缓存

```
Key: node:{nodeId}:stats
Type: hash
Fields:
  - cpu_usage: 45.5
  - memory_usage: 60.2
  - current_tasks: 3
TTL: 300
```

#### 系统统计缓存

```
Key: system:stats
Type: hash
Fields:
  - active_streams: 10
  - online_nodes: 5
  - average_cpu: 55.2
  - average_memory: 60.8
TTL: 30
```

---

## 接口设计

### RESTful API

#### 基础信息

- **Base URL**: `http://localhost:8080/api/v1`
- **Content-Type**: `application/json`
- **认证方式**: Bearer Token (JWT)

#### 响应格式

**成功响应**

```json
{
  "data": { ... }
}
```

**错误响应**

```json
{
  "error": {
    "code": "ERROR_CODE",
    "message": "错误描述",
    "details": { ... }
  }
}
```

#### 核心 API 端点

| 方法 | 路径 | 描述 |
|------|------|------|
| POST | /streams | 创建直播流 |
| GET | /streams | 获取流列表 |
| GET | /streams/:id | 获取流详情 |
| DELETE | /streams/:id | 删除流 |
| GET | /streams/:id/status | 获取流状态 |
| GET | /streams/:id/playback | 获取播放地址 |
| GET | /nodes | 获取节点列表 |
| GET | /nodes/:id | 获取节点详情 |
| POST | /configs | 创建输出配置 |
| GET | /configs | 获取配置列表 |
| PUT | /configs/:id | 更新配置 |
| DELETE | /configs/:id | 删除配置 |
| GET | /stats | 获取统计数据 |
| GET | /audit-logs | 获取审计日志 |

详细接口定义请参考 `INTERFACES.md`

### WebSocket

#### 流状态推送

```
WS /ws/streams
```

**消息类型**:
- `stream.created`: 新建流
- `stream.status_changed`: 流状态变化
- `stream.deleted`: 流删除

#### 监控数据推送

```
WS /ws/monitor
```

**消息类型**:
- `stats.updated`: 统计数据更新
- `alert`: 告警通知

### RabbitMQ 消息

#### Exchange

| Exchange | 类型 | 用途 |
|----------|------|------|
| node.events | fanout | 节点事件广播 |
| task.events | topic | 任务分配和状态上报 |

#### Routing Key

| Routing Key | 用途 |
|-------------|------|
| worker.{nodeId}.tasks | 分配任务到指定节点 |
| task.status | 任务状态上报 |
| node.register | 节点注册 |
| node.heartbeat | 节点心跳 |

---

## 部署架构

### 单机部署

适用于开发和测试环境。

```
┌─────────────────────────────────────┐
│         单机部署架构                │
├─────────────────────────────────────┤
│                                     │
│  ┌──────────┐  ┌──────────┐        │
│  │ Manager  │  │  Worker  │        │
│  └──────────┘  └──────────┘        │
│       │             │              │
│       └─────────────┘              │
│              │                     │
│  ┌──────────────────────┐          │
│  │   Docker Compose     │          │
│  │  - PostgreSQL        │          │
│  │  - RabbitMQ          │          │
│  │  - Redis             │          │
│  └──────────────────────┘          │
│                                     │
└─────────────────────────────────────┘
```

### 集群部署

适用于生产环境。

```
                              ┌─────────┐
                              │  客户端  │
                              └────┬────┘
                                   │
                        ┌──────────▼──────────┐
                        │  负载均衡器 (LB)     │
                        └──────────┬──────────┘
                                   │
            ┌──────────────────────┼──────────────────────┐
            │                      │                      │
      ┌─────▼─────┐          ┌────▼─────┐          ┌────▼─────┐
      │ Manager 1 │          │ Manager 2│          │ Manager 3│
      └─────┬─────┘          └────┬─────┘          └────┬─────┘
            │                      │                      │
            └──────────────────────┼──────────────────────┘
                                   │
            ┌──────────────────────┼──────────────────────┐
            │                      │                      │
      ┌─────▼──────┐        ┌─────▼──────┐        ┌─────▼──────┐
      │ RabbitMQ   │        │PostgreSQL  │        │   Redis    │
      │   集群     │        │   集群     │        │   集群     │
      └────────────┘        └────────────┘        └────────────┘
                                   │
            ┌──────────────────────┼──────────────────────┐
            │                      │                      │
      ┌─────▼─────┐          ┌────▼─────┐          ┌────▼─────┐
      │ Worker 1  │          │ Worker 2  │          │ Worker N  │
      └───────────┘          └───────────┘          └───────────┘
            │                      │                      │
            └──────────────────────┼──────────────────────┘
                                   │
                        ┌──────────▼──────────┐
                        │   共享存储 (NFS)     │
                        └─────────────────────┘
```

### 容器化部署

使用 Docker 和 Kubernetes 进行容器化部署。

**Manager 部署清单**

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: video-transcoding-manager
spec:
  replicas: 3
  selector:
    matchLabels:
      app: manager
  template:
    metadata:
      labels:
        app: manager
    spec:
      containers:
      - name: manager
        image: video-transcoding/manager:1.0.0
        ports:
        - containerPort: 8080
        env:
        - name: DB_HOST
          value: "postgres-service"
        - name: RABBITMQ_URL
          value: "amqp://rabbitmq-service"
        - name: REDIS_HOST
          value: "redis-service"
```

**Worker 部署清单**

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: video-transcoding-worker
spec:
  replicas: 5
  selector:
    matchLabels:
      app: worker
  template:
    metadata:
      labels:
        app: worker
    spec:
      containers:
      - name: worker
        image: video-transcoding/worker:1.0.0
        env:
        - name: RABBITMQ_URL
          value: "amqp://rabbitmq-service"
        resources:
          limits:
            cpu: "8"
            memory: "16Gi"
          requests:
            cpu: "4"
            memory: "8Gi"
        volumeMounts:
        - name: hls-storage
          mountPath: /hls
      volumes:
      - name: hls-storage
        persistentVolumeClaim:
          claimName: hls-storage-pvc
```

---

## 安全设计

### API 认证与授权

#### JWT 认证

使用 JWT Token 进行用户身份验证。

**Token 签发**

```go
token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{
    "user_id": userID,
    "exp": time.Now().Add(24 * time.Hour).Unix(),
})

tokenString, err := token.SignedString([]byte(secret))
```

**Token 验证**

```go
token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
    return []byte(secret), nil
})

if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
    userID := claims["user_id"]
}
```

#### 权限控制

| 角色 | 权限 |
|------|------|
| admin | 所有权限 |
| user | 流管理、查看监控 |
| viewer | 仅查看权限 |

### 数据传输加密

- HTTPS/TLS 1.2+
- 数据库 SSL 连接
- RabbitMQ SSL 连接

### 敏感信息保护

- 使用环境变量存储密码和密钥
- 不在代码中硬编码敏感信息
- 使用密钥管理系统（KMS）

### 安全最佳实践

1. 定期更新依赖包
2. 启用防火墙规则
3. 限制 API 访问频率
4. 记录审计日志
5. 定期安全扫描

---

## 性能优化

### 后端优化

#### 数据库优化

1. **索引优化**
   - 为常用查询字段添加索引
   - 复合索引优化多条件查询
   - 定期分析索引使用情况

2. **查询优化**
   - 使用批量查询代替循环查询
   - 使用预编译语句
   - 避免 N+1 查询问题

3. **连接池管理**
   ```go
   db.SetMaxOpenConns(100)
   db.SetMaxIdleConns(10)
   db.SetConnMaxLifetime(time.Hour)
   ```

#### 缓存策略

1. **Redis 缓存**
   - 流状态缓存（TTL: 1 小时）
   - 节点状态缓存（TTL: 5 分钟）
   - 系统统计缓存（TTL: 30 秒）

2. **缓存失效**
   - 主动失效：数据更新时删除缓存
   - 被动失效：设置合理的 TTL

#### 并发处理

1. **Goroutine 池**
   ```go
   pool := tunny.NewFunc(100, func(i interface{}) interface{} {
       // 处理任务
   })
   defer pool.Close()
   ```

2. **Channel 缓冲**
   ```go
   taskQueue := make(chan *Task, 1000)
   ```

### 前端优化

#### 组件优化

1. **组件懒加载**
   ```javascript
   const StreamPlayer = defineAsyncComponent(() =>
     import('./components/StreamPlayer.vue')
   )
   ```

2. **路由级别代码分割**
   ```javascript
   const routes = [
     {
       path: '/streams',
       component: () => import('./views/Streams.vue')
     }
   ]
   ```

#### 状态管理

1. **避免不必要的响应式数据**
   ```javascript
   const staticData = Object.freeze(data)
   ```

2. **合理使用 Pinia**
   - 全局状态放在 Store
   - 局部状态放在组件内

#### 资源优化

1. **图片懒加载**
   ```html
   <img v-lazy="imageUrl" />
   ```

2. **CDN 加速**
   - 静态资源使用 CDN
   - 减少请求延迟

### FFmpeg 优化

#### 编码参数优化

1. **CPU 预设选择**
   - `ultrafast`: 最低延迟，最大文件
   - `superfast`: 低延迟
   - `veryfast`: 平衡（推荐）
   - `faster`: 较快
   - `fast`: 快
   - `medium`: 平衡
   - `slow`: 高质量，慢
   - `slower`: 更高质量，更慢
   - `veryslow`: 最高质量，最慢

2. **缓冲区大小**
   ```
   -bufsize 2 * bitrate
   ```

3. **关键帧间隔**
   ```
   -g fps * 2  # 每 2 秒一个关键帧
   ```

---

## 监控与告警

### 监控架构

```mermaid
graph LR
    A[应用] --> B[日志收集]
    A --> C[指标导出]
    B --> D[ELK Stack]
    C --> E[Prometheus]
    E --> F[Grafana]
    E --> G[Alertmanager]
    G --> H[通知渠道]
```

### 日志监控

#### 日志级别

| 级别 | 用途 |
|------|------|
| DEBUG | 详细的调试信息 |
| INFO | 正常操作信息 |
| WARN | 可恢复的问题 |
| ERROR | 需要关注的错误 |
| FATAL | 致命错误 |

#### 日志格式

```json
{
  "level": "info",
  "timestamp": "2026-02-04T12:00:00Z",
  "message": "Task assigned to node",
  "taskId": "task-xxx",
  "nodeId": "worker-001"
}
```

### 指标监控

#### Prometheus 指标

```go
var (
    activeStreams = prometheus.NewGauge(prometheus.GaugeOpts{
        Name: "video_transcoding_active_streams",
        Help: "Number of active transcoding streams",
    })

    transcodingDuration = prometheus.NewHistogram(prometheus.HistogramOpts{
        Name: "video_transcoding_duration_seconds",
        Help: "Duration of transcoding tasks",
        Buckets: prometheus.ExponentialBuckets(0.1, 2, 10),
    })
)
```

### 告警规则

#### Prometheus 告警规则

```yaml
groups:
- name: video_transcoding
  rules:
  - alert: HighCPUUsage
    expr: node_cpu_usage_percent > 90
    for: 5m
    labels:
      severity: critical
    annotations:
      summary: "High CPU usage on {{ $labels.node_id }}"
      description: "CPU usage is {{ $value }}%"

  - alert: HighMemoryUsage
    expr: node_memory_usage_percent > 90
    for: 5m
    labels:
      severity: critical
    annotations:
      summary: "High memory usage on {{ $labels.node_id }}"
      description: "Memory usage is {{ $value }}%"

  - alert: HighTranscodingLatency
    expr: stream_transcoding_latency_seconds > 3
    for: 2m
    labels:
      severity: critical
    annotations:
      summary: "High transcoding latency on {{ $labels.stream_id }}"
      description: "Latency is {{ $value }}s"
```

#### 通知渠道

- Email
- Slack
- Webhook
- 短信

---

## 容错与恢复

### 任务失败处理

#### 重试机制

```go
func (e *TaskExecutor) ExecuteWithRetry(task *Task) error {
    for i := 0; i < e.maxRetries; i++ {
        if err := e.execute(task); err == nil {
            return nil
        }

        log.Warn().
            Err(err).
            Int("attempt", i+1).
            Msg("Task execution failed, retrying")

        time.Sleep(e.retryInterval)
    }

    return fmt.Errorf("task failed after %d retries", e.maxRetries)
}
```

#### 失败任务队列

将失败的任务放入重试队列，由调度器重新分配。

### 节点故障处理

#### 节点离线检测

- 心跳超时（60 秒）
- 自动标记为离线
- 重新分配任务

#### 任务重新调度

```go
func (s *Scheduler) reassignFailedTask(taskID string) {
    task := s.streamMgr.GetTask(taskID)
    if task == nil {
        return
    }

    newTask := &TaskAssignment{
        TaskID:   task.ID,
        StreamID: task.StreamID,
        InputURL: s.streamMgr.GetStream(task.StreamID).InputURL,
        Profiles: task.Profiles,
    }

    s.AssignTask(newTask)
}
```

### 数据一致性

#### 事务处理

```go
tx := db.Begin()

defer func() {
    if r := recover(); r != nil {
        tx.Rollback()
        panic(r)
    }
}()

if err := tx.Create(&stream).Error; err != nil {
    tx.Rollback()
    return err
}

if err := tx.Commit().Error; err != nil {
    return err
}
```

#### 幂等性设计

- 任务 ID 全局唯一
- 重复请求返回相同结果
- 状态转换幂等

---

## 扩展性设计

### 水平扩展

#### 转码节点扩展

1. 新增转码节点
   - 部署新 Worker 实例
   - 自动注册到管理节点
   - 开始接收任务

2. 负载均衡
   - 调度器自动选择最优节点
   - 无需手动干预

#### 管理节点扩展

1. 使用负载均衡器
2. 共享数据库和消息队列
3. 状态同步机制

### 插件化设计

#### 转码器插件

```go
type Transcoder interface {
    Name() string
    SupportedFormats() []string
    GenerateCommand(input string, output OutputConfig) []string
    ParseLog(line string) (*TranscodingStatus, error)
}
```

支持多种转码器：
- FFmpeg
- GStreamer
- Intel SVT

#### 输出格式插件

```go
type OutputFormat interface {
    Name() string
    Extensions() []string
    GenerateConfig(params map[string]interface{}) ([]string, error)
}
```

支持多种输出格式：
- HLS
- RTMP
- DASH
- WebRTC

---

## 附录

### 术语表

| 术语 | 说明 |
|------|------|
| FFmpeg | 开源的多媒体处理框架 |
| HLS | HTTP Live Streaming 流媒体协议 |
| RTMP | Real-Time Messaging Protocol 实时消息传输协议 |
| RTSP | Real-Time Streaming Protocol 实时流传输协议 |
| H.264 | 高效视频编码标准 |
| H.265 | 高效率视频编码标准 |
| AAC | 高级音频编码 |
| Bitrate | 码率，每秒传输的数据量 |
| FPS | 每秒帧数 |
| Latency | 延迟，从输入到输出的时间差 |
| Preset | FFmpeg 编码预设，控制速度和质量 |

### 参考资料

- [FFmpeg 官方文档](https://ffmpeg.org/documentation.html)
- [RabbitMQ 官方文档](https://www.rabbitmq.com/documentation.html)
- [Gin Web 框架](https://gin-gonic.com/docs/)
- [Vue 3 官方文档](https://vuejs.org/)
- [Go 语言官方文档](https://go.dev/doc/)

### 版本历史

| 版本 | 日期 | 说明 |
|------|------|------|
| 1.0.0 | 2026-02-04 | 初始版本 |
