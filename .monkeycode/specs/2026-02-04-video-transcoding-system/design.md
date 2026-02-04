# 分布式在线视频流实时转码管理系统技术设计

Feature Name: video-transcoding-system
Updated: 2026-02-04

## 描述

本系统是一个基于 FFmpeg 的分布式在线视频流实时转码管理系统，采用管理节点加多个转码节点的分布式架构。系统支持 RTSP 和 RTMP 协议拉取输入流，输出 HLS 和 RTMP 格式的转码流，支持多分辨率（1080p/720p/480p/360p）和 H.264/H.265 编码器，使用 RabbitMQ 进行节点间通信，要求转码延迟低于 3 秒。

## 系统架构

### 整体架构

```mermaid
graph TB
    subgraph "客户端层"
        WebUI[Web 管理界面]
        API_Client[API 客户端]
    end

    subgraph "API 网关层"
        APIGateway[API 网关]
        Auth[认证服务]
    end

    subgraph "管理节点"
        Scheduler[任务调度器]
        NodeManager[节点管理器]
        StreamManager[流管理器]
        ConfigManager[配置管理器]
        Monitor[监控服务]
        WebSocket[WebSocket 服务]
        DB[(数据库)]
    end

    subgraph "消息队列"
        RabbitMQ[RabbitMQ]
    end

    subgraph "转码节点 1"
        Worker1[工作进程]
        FFmpeg1[FFmpeg 引擎]
        HLS1[HLS 输出]
        RTMP1[RTMP 推流]
    end

    subgraph "转码节点 N"
        WorkerN[工作进程]
        FFmpegN[FFmpeg 引擎]
        HLSN[HLS 输出]
        RTMPN[RTMP 推流]
    end

    subgraph "存储层"
        Files[文件存储 HLS 分片]
        Logs[日志存储]
    end

    WebUI --> APIGateway
    API_Client --> APIGateway
    APIGateway --> Auth
    APIGateway --> Scheduler
    APIGateway --> StreamManager
    APIGateway --> ConfigManager
    APIGateway --> NodeManager

    Scheduler --> RabbitMQ
    NodeManager --> RabbitMQ
    Worker1 --> RabbitMQ
    WorkerN --> RabbitMQ

    RabbitMQ --> Worker1
    RabbitMQ --> WorkerN
    WorkerN --> RabbitMQ

    Worker1 --> FFmpeg1
    WorkerN --> FFmpegN

    FFmpeg1 --> HLS1
    FFmpeg1 --> RTMP1
    FFmpegN --> HLSN
    FFmpegN --> RTMPN

    HLS1 --> Files
    HLSN --> Files

    StreamManager --> DB
    ConfigManager --> DB
    NodeManager --> DB
    Monitor --> DB

    FFmpeg1 --> Logs
    FFmpegN --> Logs
    Worker1 --> Logs
    WorkerN --> Logs

    StreamManager --> Monitor
    Worker1 --> Monitor
    WorkerN --> Monitor

    WebUI --> WebSocket
    WebSocket --> Monitor
```

### 部署架构

```mermaid
graph LR
    subgraph "负载均衡器"
        LB[HAProxy / Nginx]
    end

    subgraph "管理节点集群"
        MN1[管理节点 1]
        MN2[管理节点 2]
        MN3[管理节点 3]
    end

    subgraph "转码节点池"
        TN1[转码节点 1]
        TN2[转码节点 2]
        TN3[转码节点 3]
        TNn[转码节点 N]
    end

    subgraph "基础设施"
        RMQ[RabbitMQ 集群]
        DBS[PostgreSQL 集群]
        REDIS[Redis 集群]
        STORAGE[共享存储 NFS/S3]
    end

    Client[客户端] --> LB
    LB --> MN1
    LB --> MN2
    LB --> MN3

    MN1 --> RMQ
    MN2 --> RMQ
    MN3 --> RMQ
    RMQ --> TN1
    RMQ --> TN2
    RMQ --> TN3
    RMQ --> TNn

    MN1 --> DBS
    MN2 --> DBS
    MN3 --> DBS

    MN1 --> REDIS
    MN2 --> REDIS
    MN3 --> REDIS

    TN1 --> STORAGE
    TN2 --> STORAGE
    TN3 --> STORAGE
    TNn --> STORAGE
```

## 组件与接口

### 管理节点组件

#### API 网关 (API Gateway)

**职责**：
- 处理所有外部 HTTP 请求
- 路由请求到相应的服务
- 实现认证与授权中间件
- 限流与熔断保护

**接口**：

```
POST   /api/v1/streams              创建拉流任务
GET    /api/v1/streams              获取流列表
GET    /api/v1/streams/:id          获取流详情
DELETE /api/v1/streams/:id          删除流任务
GET    /api/v1/streams/:id/status   获取流状态
GET    /api/v1/streams/:id/playback 获取播放地址

POST   /api/v1/configs              创建输出配置
GET    /api/v1/configs              获取配置列表
PUT    /api/v1/configs/:id          更新配置
DELETE /api/v1/configs/:id          删除配置

GET    /api/v1/nodes                获取节点列表
GET    /api/v1/nodes/:id            获取节点详情

GET    /api/v1/stats                获取统计数据
GET    /api/v1/audit-logs           获取审计日志

WebSocket /ws/streams               流状态实时推送
WebSocket /ws/monitor              监控数据实时推送
```

#### 任务调度器 (Scheduler)

**职责**：
- 接收新任务并分配到最优转码节点
- 监控节点负载状态
- 处理任务重分配和故障转移

**调度算法**：
```
负载评分 = (CPU使用率 * 0.4) + (内存使用率 * 0.3) + (当前任务数/最大并发数 * 0.3)
选择负载评分最低的节点
```

#### 节点管理器 (Node Manager)

**职责**：
- 管理转码节点注册与注销
- 监控节点心跳（每 15 秒）
- 检测节点离线（45 秒超时）
- 处理节点故障和任务迁移

**RabbitMQ 消息格式**：

```json
// 节点注册
{
  "type": "node.register",
  "nodeId": "worker-001",
  "capabilities": {
    "maxConcurrentTasks": 8,
    "cpuCores": 16,
    "memoryGB": 32
  }
}

// 节点心跳
{
  "type": "node.heartbeat",
  "nodeId": "worker-001",
  "timestamp": "2026-02-04T12:00:00Z",
  "stats": {
    "cpuUsage": 45.5,
    "memoryUsage": 60.2,
    "currentTasks": 3
  }
}
```

#### 流管理器 (Stream Manager)

**职责**：
- 管理直播流的生命周期
- 生成和验证流 ID
- 跟踪流状态转换
- 处理流重连逻辑

**流状态机**：

```mermaid
stateDiagram-v2
    [*] --> Pending: 创建任务
    Pending --> Connecting: 验证通过
    Connecting --> Connected: FFmpeg 成功拉流
    Connected --> Transcoding: 开始转码
    Transcoding --> Transcoding: 转码进行中
    Transcoding --> Disconnected: 流断开
    Disconnected --> Connected: 10秒内恢复
    Disconnected --> Completed: 超过60秒未恢复
    Transcoding --> Failed: FFmpeg 异常退出
    Transcoding --> Completed: 主动结束
    Disconnected --> Failed: 重试3次仍失败
    Completed --> [*]
    Failed --> [*]
```

#### 配置管理器 (Config Manager)

**职责**：
- 管理转码输出配置模板
- 验证配置参数有效性
- 提供 JSON Schema 验证

**输出配置 JSON Schema**：

```json
{
  "$schema": "http://json-schema.org/draft-07/schema#",
  "type": "object",
  "required": ["video", "audio"],
  "properties": {
    "video": {
      "type": "object",
      "properties": {
        "encoder": {
          "type": "string",
          "enum": ["libx264", "libx265"]
        },
        "width": {
          "type": "integer",
          "minimum": 240,
          "maximum": 4096
        },
        "height": {
          "type": "integer",
          "minimum": 240,
          "maximum": 4096
        },
        "bitrate": {
          "type": "string",
          "pattern": "^\\d+[KMG]$"
        },
        "fps": {
          "type": "integer",
          "minimum": 1,
          "maximum": 120
        },
        "preset": {
          "type": "string",
          "enum": ["ultrafast", "superfast", "veryfast", "faster", "fast", "medium", "slow", "slower", "veryslow"]
        }
      }
    },
    "audio": {
      "type": "object",
      "properties": {
        "encoder": {
          "type": "string",
          "enum": ["aac"]
        },
        "bitrate": {
          "type": "string",
          "pattern": "^\\d+[KMG]$"
        },
        "sampleRate": {
          "type": "integer",
          "enum": [44100, 48000]
        },
        "channels": {
          "type": "integer",
          "enum": [1, 2]
        }
      }
    },
    "output": {
      "type": "object",
      "properties": {
        "formats": {
          "type": "array",
          "items": {
            "type": "string",
            "enum": ["hls", "rtmp"]
          }
        },
        "hls": {
          "type": "object",
          "properties": {
            "segmentDuration": {
              "type": "integer",
              "minimum": 1,
              "maximum": 10
            },
            "playlistSize": {
              "type": "integer",
              "minimum": 3,
              "maximum": 10
            }
          }
        }
      }
    }
  }
}
```

#### 监控服务 (Monitor)

**职责**：
- 收集转码节点上报的统计信息
- 检测异常并触发告警
- 提供监控数据查询接口
- 支持可视化图表生成

**监控指标**：

| 指标类型 | 指标名称 | 阈值 |
|---------|---------|------|
| 延迟 | 转码延迟 | 警告: 2秒, 严重: 3秒 |
| 资源 | CPU 使用率 | 警告: 85%, 严重: 90% |
| 资源 | 内存使用率 | 警告: 85%, 严重: 90% |
| 连接 | 流断连次数 | 警告: 3次/分钟 |
| 质量 | 丢帧率 | 警告: 5% |

### 转码节点组件

#### 工作进程 (Worker Process)

**职责**：
- 接收来自管理节点的任务消息
- 解析转码参数并生成 FFmpeg 命令
- 启动和管理 FFmpeg 进程
- 实时解析 FFmpeg 输出日志
- 定期上报转码状态

**RabbitMQ 消息格式**：

```json
// 任务分配消息
{
  "type": "task.assign",
  "taskId": "task-20260204-0001",
  "streamId": "stream-20260204-0001",
  "inputUrl": "rtsp://example.com/live/stream1",
  "outputProfiles": [
    {
      "name": "1080p",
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
      "output": {
        "formats": ["hls", "rtmp"],
        "hlsPath": "/output/stream1/1080p/",
        "rtmpUrl": "rtmp://localhost/live/stream1_1080p"
      }
    }
  ]
}

// 任务停止消息
{
  "type": "task.stop",
  "taskId": "task-20260204-0001"
}

// 状态上报消息
{
  "type": "task.status",
  "taskId": "task-20260204-0001",
  "nodeId": "worker-001",
  "timestamp": "2026-02-04T12:00:05Z",
  "status": {
    "state": "Transcoding",
    "latency": 1.5,
    "stats": {
      "fps": 30,
      "bitrate": "5000K",
      "droppedFrames": 0,
      "encodedFrames": 9000
    }
  }
}
```

#### FFmpeg 参数解析器 (FFmpeg Parameter Parser)

**职责**：
- 将 JSON 格式的转码参数解析为 FFmpeg 命令行参数
- 验证参数的合法性
- 支持参数序列化与反序列化

**生成 FFmpeg 命令示例**：

```
ffmpeg -i rtsp://example.com/live/stream1 \
  -c:v libx264 -preset veryfast -b:v 5000K -maxrate 5500K -bufsize 7500K \
  -r 30 -s 1920x1080 \
  -c:a aac -b:a 128K -ar 44100 -ac 2 \
  -f hls -hls_time 5 -hls_list_size 5 \
  -hls_segment_filename "/output/stream1/1080p/stream_%04d.ts" \
  "/output/stream1/1080p/stream.m3u8" \
  -f flv rtmp://localhost/live/stream1_1080p
```

#### FFmpeg 输出日志解析器 (FFmpeg Log Parser)

**职责**：
- 实时解析 FFmpeg 标准输出和标准错误
- 提取转码统计信息（帧率、码率、时间戳、丢帧数）
- 检测错误和警告

**解析示例**：

```
输入日志行：
frame=  450 fps= 30 q=28.0 size=   25600kB time=00:00:15.00 bitrate=13957.1kbits/s speed=   1x

解析结果：
{
  "frame": 450,
  "fps": 30,
  "q": 28.0,
  "size": 25600,
  "time": 15.0,
  "bitrate": "13957.1kbits/s",
  "speed": 1.0
}
```

#### 转码统计序列化器 (Transcoding Stats Serializer)

**职责**：
- 将解析后的转码统计数据序列化为 JSON 格式
- 通过 RabbitMQ 发送给管理节点
- 支持批量上报以减少网络开销

### 数据模型

#### 节点 (Node)

```typescript
interface Node {
  id: string;
  hostname: string;
  ip: string;
  status: 'online' | 'offline';
  capabilities: {
    maxConcurrentTasks: number;
    cpuCores: number;
    memoryGB: number;
  };
  stats: {
    cpuUsage: number;
    memoryUsage: number;
    currentTasks: number;
  };
  lastHeartbeat: Date;
  createdAt: Date;
}
```

#### 流 (Stream)

```typescript
interface Stream {
  id: string;
  userId: string;
  inputUrl: string;
  status: 'pending' | 'connecting' | 'connected' | 'transcoding' | 'disconnected' | 'completed' | 'failed';
  assignedNodeId: string | null;
  inputInfo: {
    width: number;
    height: number;
    fps: number;
    videoCodec: string;
    audioCodec: string;
  };
  outputProfiles: OutputProfile[];
  playbackUrls: PlaybackUrl[];
  stats: {
    startTime: Date | null;
    endTime: Date | null;
    transcodingDuration: number;
    totalBytesProcessed: number;
    disconnectionCount: number;
  };
  createdAt: Date;
  updatedAt: Date;
}

interface PlaybackUrl {
  profileName: string;
  format: 'hls' | 'rtmp';
  url: string;
  quality: {
    resolution: string;
    bitrate: string;
    videoEncoder: string;
  };
}
```

#### 转码任务 (TranscodingTask)

```typescript
interface TranscodingTask {
  id: string;
  streamId: string;
  nodeId: string;
  outputProfile: OutputProfile;
  status: 'pending' | 'running' | 'stopped' | 'failed';
  ffmpegPid: number | null;
  stats: {
    fps: number;
    bitrate: string;
    droppedFrames: number;
    encodedFrames: number;
    latency: number;
  };
  error: string | null;
  createdAt: Date;
  updatedAt: Date;
}
```

#### 输出配置 (OutputConfig)

```typescript
interface OutputConfig {
  id: string;
  name: string;
  video: {
    encoder: 'libx264' | 'libx265';
    width: number;
    height: number;
    bitrate: string;
    fps: number;
    preset: string;
  };
  audio: {
    encoder: 'aac';
    bitrate: string;
    sampleRate: 44100 | 48000;
    channels: 1 | 2;
  };
  output: {
    formats: ('hls' | 'rtmp')[];
    hls?: {
      segmentDuration: number;
      playlistSize: number;
    };
  };
  createdBy: string;
  createdAt: Date;
  updatedAt: Date;
}
```

#### 告警 (Alert)

```typescript
interface Alert {
  id: string;
  type: 'latency' | 'resource' | 'connection' | 'error';
  severity: 'warning' | 'critical';
  streamId: string | null;
  nodeId: string | null;
  message: string;
  context: Record<string, any>;
  acknowledged: boolean;
  createdAt: Date;
}
```

## 正确性属性

### 不变式 (Invariants)

1. **流状态转换不变式**：流只能按照状态机定义的路径进行状态转换
2. **节点负载不变式**：转码节点的 CPU 使用率不应超过 90%
3. **任务分配不变式**：一个任务在同一时间只能分配给一个转码节点
4. **心跳超时不变式**：节点在 45 秒内未发送心跳则标记为离线
5. **延迟约束不变式**：转码延迟应始终低于 3 秒

### 约束条件 (Constraints)

| 约束 | 描述 |
|-----|------|
| 最大并发任务数 | 单个转码节点最大并发任务数不超过其配置值 |
| 心跳间隔 | 转码节点每 15 秒发送一次心跳 |
| 状态上报间隔 | 转码任务每 5 秒上报一次状态 |
| 流重连超时 | 流断开后 10 秒内重连，超过 60 秒则结束任务 |
| 重试次数 | 输入流断开后最多重试 3 次 |
| HLS 分片保留时间 | 流结束后 HLS 分片文件保留 24 小时 |
| 日志保留时间 | 日志文件保留最近 30 天 |

## 错误处理

### 错误分类与处理策略

| 错误类型 | 处理策略 |
|---------|---------|
| 输入流无法访问 | 等待 10 秒后重试，最多 3 次 |
| FFmpeg 进程异常退出 | 记录错误日志，标记任务失败，通知管理节点 |
| 转码节点离线 | 将任务标记为节点故障，尝试重新分配到其他节点 |
| 磁盘空间不足 | 发送告警，停止新任务，清理旧分片文件 |
| RabbitMQ 连接断开 | 重试连接，重发未确认消息 |
| 数据库连接失败 | 使用缓存模式，重试连接 |

### 错误响应格式

```json
{
  "error": {
    "code": "STREAM_NOT_ACCESSIBLE",
    "message": "无法访问输入流 rtsp://example.com/live/stream1",
    "details": {
      "reason": "Connection timeout",
      "suggestion": "请检查流地址是否正确或网络连接是否正常"
    }
  },
  "timestamp": "2026-02-04T12:00:00Z"
}
```

### 告警通知格式

```json
{
  "alert": {
    "id": "alert-20260204-0001",
    "type": "latency",
    "severity": "warning",
    "message": "转码延迟超过阈值",
    "context": {
      "streamId": "stream-20260204-0001",
      "currentLatency": 2.5,
      "threshold": 2.0,
      "nodeId": "worker-001"
    }
  },
  "timestamp": "2026-02-04T12:00:00Z"
}
```

## 测试策略

### 单元测试

- FFmpeg 参数解析器测试
- FFmpeg 日志解析器测试
- JSON Schema 验证器测试
- 调度算法测试

### 集成测试

- 节点注册与心跳测试
- 任务分配与状态上报测试
- 流状态转换测试
- 错误处理与恢复测试

### 性能测试

- 并发转码任务测试
- 延迟测试（目标 < 3 秒）
- 节点负载均衡测试
- RabbitMQ 消息吞吐量测试

### 端到端测试

- RTSP 拉流转码测试
- RTMP 拉流转码测试
- 多分辨率输出测试
- HLS 播放测试

## 技术栈选型

### 后端技术

| 组件 | 技术选型 |
|-----|---------|
| 开发语言 | Go 1.21+ / Node.js 20+ |
| Web 框架 | Gin (Go) / Express (Node.js) |
| 消息队列 | RabbitMQ |
| 数据库 | PostgreSQL |
| 缓存 | Redis |
| FFmpeg | 6.0+ |

### 前端技术

| 组件 | 技术选型 |
|-----|---------|
| 框架 | Vue 3 / React 18 |
| 状态管理 | Pinia / Zustand |
| 图表库 | ECharts / Chart.js |
| 视频播放器 | video.js / hls.js |

## 目录结构

```
video-transcoding-system/
├── cmd/
│   ├── manager/          # 管理节点主程序
│   └── worker/           # 转码节点主程序
├── internal/
│   ├── manager/
│   │   ├── api/          # API 路由和处理器
│   │   ├── scheduler/    # 任务调度器
│   │   ├── nodemgr/      # 节点管理器
│   │   ├── streammgr/    # 流管理器
│   │   ├── configmgr/    # 配置管理器
│   │   └── monitor/      # 监控服务
│   ├── worker/
│   │   ├── task/         # 任务执行器
│   │   ├── parser/       # FFmpeg 解析器
│   │   ├── reporter/     # 状态上报器
│   │   └── ffmpeg/       # FFmpeg 进程管理
│   ├── common/
│   │   ├── config/       # 配置管理
│   │   ├── database/     # 数据库访问
│   │   ├── rabbitmq/     # RabbitMQ 客户端
│   │   ├── auth/         # 认证与授权
│   │   └── models/       # 数据模型
│   └── pkg/
│       ├── ffmpeg/
│       │   ├── parser.go         # FFmpeg 参数解析
│       │   ├── log_parser.go    # 日志解析
│       │   └── stats.go         # 统计数据
│       └── schema/
│           └── output_config.json # JSON Schema
├── web/
│   ├── src/
│   │   ├── components/   # Vue 组件
│   │   ├── views/       # 页面视图
│   │   └── api/         # API 客户端
│   └── package.json
├── configs/
│   ├── manager.yaml     # 管理节点配置
│   └── worker.yaml      # 转码节点配置
├── scripts/
│   ├── deploy.sh        # 部署脚本
│   └── init.sql         # 数据库初始化
├── docs/
│   ├── API.md           # API 文档
│   └── DEPLOYMENT.md    # 部署文档
└── go.mod
```

## 参考资料

[^1]: (官网) - FFmpeg 官方文档 (https://ffmpeg.org/documentation.html)
[^2]: (官网) - RabbitMQ 官方文档 (https://www.rabbitmq.com/docs)
[^3]: (文档) - HLS 协议规范 (https://datatracker.ietf.org/doc/html/rfc8216)
[^4]: (文档) - RTMP 协议规范 (https://rtmp.veriskope.com/pdf/specification.pdf)
