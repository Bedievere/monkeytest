# 管理节点

## 概述

管理节点 (Management Node) 是系统的核心控制中心，负责任务调度、节点管理、流管理、配置管理和监控。它通过 API 提供外部访问接口，通过 RabbitMQ 与转码节点通信。

## 功能

| 功能 | 描述 |
|------|------|
| API 服务 | 提供 REST API 接口和 WebSocket 服务 |
| 任务调度 | 根据节点负载智能分配转码任务 |
| 节点管理 | 管理转码节点的注册、心跳和状态 |
| 流管理 | 管理直播流的 CRUD 操作和生命周期 |
| 配置管理 | 管理转码输出配置模板 |
| 监控服务 | 收集系统统计数据和告警通知 |
| WebSocket 服务 | 实时推送流状态和监控数据 |

## 工作流程

```mermaid
sequenceDiagram
    participant Client
    participant API
    participant Scheduler
    participant NodeManager
    participant StreamManager
    participant RabbitMQ
    participant Worker

    Client->>API: POST /streams (创建流)
    API->>StreamManager: CreateStream
    StreamManager->>StreamManager: 生成流 ID
    API->>Scheduler: AssignTask
    Scheduler->>NodeManager: GetOnlineNodes
    Scheduler->>Scheduler: 选择最优节点
    Scheduler->>RabbitMQ: PublishTask
    RabbitMQ->>Worker: Task消息
    Worker->>RabbitMQ: Status上报
    RabbitMQ->>API: 接收状态更新
    API->>WebSocket: Push 状态
    WebSocket->>Client: 状态推送
```

## 组件结构

```
internal/manager/
├── api/
│   ├── server.go            # API 服务器
│   ├── stream_handlers.go   # 流相关处理
│   └── websocket.go         # WebSocket 服务
├── scheduler/
│   ├── scheduler.go         # 任务调度器
│   └── errors.go           # 错误定义
├── nodemgr/
│   └── manager.go           # 节点管理器
├── streammgr/
│   ├── manager.go           # 流管理器
│   └── errors.go           # 错误定义
├── configmgr/
│   ├── manager.go           # 配置管理器
│   └── errors.go           # 错误定义
└── monitor/
    └── monitor.go          # 监控服务
```

## 任务调度器

### 调度算法

负载评分 = CPU使用率 x 0.4 + 内存使用率 x 0.3 + (当前任务数/最大并发数) x 0.3

选择负载评分最低的节点。

### 调度流程

1. 新任务进入任务队列
2. 调度器从任务队列取出任务
3. 查询所有在线节点
4. 过滤掉不满足条件的节点
5. 计算每个节点的负载评分
6. 选择评分最低的节点
7. 通过 RabbitMQ 发送任务到指定节点

### 配置参数

```yaml
scheduler:
  workers: 4              # 调度工作协程数
  task_queue_size: 1000   # 任务队列大小
  task_timeout: 5m        # 任务超时时间
```

## 节点管理器

### 节点状态

| 状态 | 描述 |
|------|------|
| online | 节点在线并可接受任务 |
| offline | 节点离线或不可用 |

### 心跳机制

- 节点每 15 秒发送一次心跳
- 连续 3 次未收到心跳（45 秒）标记为离线
- 节点离线后，其上的所有任务标记为节点故障

### 资源阈值

| 指标 | 告警阈值 | 严重阈值 |
|------|----------|----------|
| CPU 使用率 | 85% | 90% |
| 内存使用率 | 90% | 95% |

## 流管理器

### 流状态机

```mermaid
stateDiagram-v2
    [*] --> pending: 创建流
    pending --> connecting: 验证通过
    connecting --> transcoding: FFmpeg 成功拉流
    connecting --> failed: 验证失败
    transcoding --> transcoding: 转码进行中
    transcoding --> disconnected: 流断开
    disconnected --> transcoding: 10 秒内恢复
    disconnected --> completed: 超过 60 秒未恢复
    transcoding --> stopped: 主动停止
    transcoding --> failed: FFmpeg 异常退出
    completed --> [*]
    failed --> [*]
    stopped --> [*]
```

### 重连逻辑

- 流断开后等待 10 秒
- 自动尝试重新拉流
- 最多重试 3 次
- 超过 60 秒未恢复则标记为已完成

## 监控服务

### 监控指标

| 指标 | 采集频率 | 阈值 |
|------|----------|------|
| 活跃流数量 | 5 秒 | - |
| 在线节点数量 | 5 秒 | - |
| 平均 CPU 使用率 | 5 秒 | 告告: 80%, 严重: 90% |
| 平均转码延迟 | 5 秒 | 告警: 2s, 严重: 3s |
| 错误数量 | 实时 | - |

### 告警类型

| 类型 | 严重级别 | 处理方式 |
|------|----------|----------|
| latency_high | warning | 记录告警，通知管理员 |
| latency_critical | critical | 记录告警，发送通知 |
| cpu_high | warning | 记录告警 |
| cpu_critical | critical | 记录告警，发送通知 |
| resource_high | warning | 记录告警 |

## API 路由

```mermaid
graph LR
    API[/api/v1] --> Health[GET /health]
    API --> Streams[GET/POST /streams]
    Streams --> StreamDetail[GET /streams/:id]
    Streams --> StreamStatus[GET /streams/:id/status]
    Streams --> Playback[GET /streams/:id/playback]
    Streams --> Delete[DELETE /streams/:id]
    API --> Configs[GET/POST /configs]
    Configs --> ConfigDetail[GET /configs/:id]
    Configs --> ConfigUpdate[PUT /configs/:id]
    Configs --> ConfigDelete[DELETE /configs/:id]
    API --> Nodes[GET /nodes]
    Nodes --> NodeDetail[GET /nodes/:id]
    API --> Stats[GET /stats]
    API --> Logs[GET /audit-logs]
    API --> WSStreams[WS /ws/streams]
    API --> WSMonitor[WS /ws/monitor]
```

## WebSocket 协议

### 流状态推送

```json
{
  "type": "stream.created",
  "streamId": "stream-xxx",
  "oldStatus": "pending",
  "newStatus": "transcoding"
}
```

消息类型：
- `stream.created` - 新建流
- `stream.status_changed` - 流状态变化
- `stream.deleted` - 流删除

### 监控数据推送

```json
{
  "type": "stats.updated",
  "stats": {
    "activeStreams": 10,
    "onlineNodes": 4,
    "averageLatency": 1.5,
    "averageCpu": 55.2,
    "averageMemory": 60.8
  }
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
    "message": "CPU 使用率超过阈值"
  }
}
```

## 配置参数

```yaml
api:
  listen_addr: ":8080"
  base_url: "http://localhost:8080"
  cors_enabled: true

node_manager:
  offline_threshold: 45
  cpu_threshold: 85
  memory_threshold: 90

monitor:
  cpu_threshold: 80
  latency_threshold: 2.0
  stats_interval: 5s
  history_size: 360
```

## 错误处理

### 统一错误格式

```json
{
  "error": {
    "code": "STREAM_NOT_FOUND",
    "message": "Stream not found",
    "details": {}
  }
}
```

### 常见错误码

| 错误码 | HTTP 状态 | 描述 |
|---------|-----------|------|
| INVALID_INPUT | 400 | 输入流地址格式错误 |
| NODE_UNAVAILABLE | 503 | 没有可用的转码节点 |
| STREAM_NOT_FOUND | 404 | 流不存在 |
| CONFIG_IN_USE | 409 | 配置正在使用中 |
| UNAUTHORIZED | 401 | 未授权访问 |
