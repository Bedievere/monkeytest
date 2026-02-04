# 系统架构

## 架构概述

视频流转码管理系统采用分布式架构，由管理节点和多个转码节点组成。管理节点负责任务调度、节点管理和流管理，转码节点负责执行实际的 FFmpeg 转码任务。

## 整体架构图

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
        DB[(PostgreSQL 数据库)]
        Redis[(Redis 缓存)]
    end

    subgraph "消息队列"
        RabbitMQ[RabbitMQ]
    end

    subgraph "转码节点池"
        Worker1[转码节点 1]
        WorkerN[转码节点 N]
    end

    subgraph "存储层"
        Files[HLS 分片存储]
        Logs[日志存储]
    end

    WebUI --> APIGateway
    API_Client --> APIGateway
    APIGateway --> Auth

    APIGateway --> Scheduler
    APIGateway --> StreamManager
    APIGateway --> ConfigManager
    APIGateway --> NodeManager
    APIGateway --> Monitor

    Scheduler --> RabbitMQ
    NodeManager --> RabbitMQ
    Worker1 --> RabbitMQ
    WorkerN --> RabbitMQ

    Scheduler --> StreamManager
    StreamManager --> DB
    Monitor --> DB
    NodeManager --> DB

    StreamManager --> Redis
    Monitor --> Redis

    StreamManager --> WebSocket
    Monitor --> WebSocket

    Worker1 --> Files
    WorkerN --> Files
    Worker1 --> Logs
    WorkerN --> Logs
```

## 分层架构

### 1. 客户端层

- **Web 管理界面**: 基于 Vue 3 的单页应用，提供流管理、节点监控、统计可视化等功能
- **API 客户端**: 外部系统集成接口

### 2. API 网关层

- **API 网关** (`internal/manager/api`):
  - 统一请求入口
  - 路由分发
  - 认证与授权
  - 请求日志记录
  - CORS 处理

### 3. 管理节点

管理节点是系统的核心控制中心，包含以下组件：

| 组件 | 路径 | 职责 |
|------|--------|------|
| 任务调度器 | `internal/manager/scheduler` | 任务分配和负载均衡 |
| 节点管理器 | `internal/manager/nodemgr` | 节点注册、心跳、状态管理 |
| 流管理器 | `internal/manager/streammgr` | 流的 CRUD 操作、状态管理 |
| 配置管理器 | `internal/manager/configmgr` | 输出配置的 CRUD 操作 |
| 监控服务 | `internal/manager/monitor` | 统计收集、告警通知 |
| WebSocket 服务 | `internal/manager/api` | 实时状态推送 |

### 4. 转码节点

转码节点执行实际的转码任务，包含以下组件：

| 组件 | 路径 | 职责 |
|------|--------|------|
| 任务执行器 | `internal/worker/task` | FFmpeg 任务执行和管理 |
| FFmpeg 解析器 | `internal/worker/parser` | 命令生成和日志解析 |
| 状态上报器 | `internal/worker/reporter` | 任务状态上报 |
| 节点管理器 | `internal/worker/task` | 节点注册和心跳 |

### 5. 基础设施层

| 组件 | 技术 | 用途 |
|------|------|------|
| 消息队列 | RabbitMQ | 节点间通信、任务分发 |
| 数据库 | PostgreSQL | 持久化存储 |
| 缓存 | Redis | 热点数据缓存、会话管理 |
| 文件存储 | 共享存储/NFS | HLS 分片文件 |

## 部署架构

```mermaid
graph LR
    subgraph "负载均衡器"
        LB[HAProxy/Nginx]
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
        STORAGE[共享存储]
    end

    Client[客户端] --> LB
    LB --> MN1
    LB --> MN2
    LB --> MN3

    MN1 --> RMQ
    MN2 --> RMQ
    MN3 --> RMQ

    MN1 --> DBS
    MN2 --> DBS
    MN3 --> DBS

    MN1 --> REDIS
    MN2 --> REDIS
    MN3 --> REDIS

    RMQ --> TN1
    RMQ --> TN2
    RMQ --> TN3
    RMQ --> TNn

    TN1 --> STORAGE
    TN2 --> STORAGE
    TN3 --> STORAGE
    TNn --> STORAGE
```

## 技术选型

### 后端技术

| 技术 | 版本 | 用途 |
|------|--------|------|
| Go | 1.21+ | 后端开发语言 |
| Gin | v1.9.1 | Web 框架 |
| RabbitMQ | 3.12+ | 消息队列 |
| PostgreSQL | 15+ | 关系型数据库 |
| Redis | 7+ | 缓存 |
| FFmpeg | 6.0+ | 转码引擎 |

### 前端技术

| 技术 | 版本 | 用途 |
|------|--------|------|
| Vue | 3.4+ | 前端框架 |
| Vite | 5.0+ | 构建工具 |
| Pinia | 2.1+ | 状态管理 |
| Vue Router | 4.2+ | 路由管理 |
| ECharts | 5.4+ | 图表库 |
| video.js | 8.10+ | 视频播放 |

### 依赖库

| 库 | 用途 |
|------|------|
| `github.com/streadway/amqp` | RabbitMQ 客户端 |
| `github.com/gorilla/websocket` | WebSocket |
| `github.com/rs/zerolog` | 日志记录 |
| `github.com/google/uuid` | UUID 生成 |
| `github.com/spf13/viper` | 配置管理 |
| `gorm.io/gorm` | ORM |
| `github.com/golang-jwt/jwt/v5` | JWT 认证 |

## 数据流

### 创建转码任务流程

```mermaid
sequenceDiagram
    participant Client
    participant API
    participant Scheduler
    participant RabbitMQ
    participant Worker
    participant FFmpeg
    participant DB

    Client->>API: POST /api/v1/streams
    API->>DB: 创建流记录
    API->>Scheduler: 提交任务
    Scheduler->>Scheduler: 选择最优节点
    Scheduler->>RabbitMQ: 发布任务消息
    RabbitMQ->>Worker: 投递任务
    Worker->>Worker: 生成 FFmpeg 命令
    Worker->>FFmpeg: 启动 FFmpeg 进程
    FFmpeg-->>Worker: 输出日志
    Worker->>RabbitMQ: 上报状态（5秒）
    RabbitMQ->>API: 接收状态更新
    API->>WebSocket: 推送状态到客户端
    WebSocket->>Client: 状态更新
```

### 节点注册流程

```mermaid
sequenceDiagram
    participant Worker
    participant RabbitMQ
    participant NodeManager
    participant DB

    Worker->>Worker: 启动节点
    Worker->>RabbitMQ: 发送 node.register 消息
    RabbitMQ->>NodeManager: 投递消息
    NodeManager->>DB: 创建/更新节点记录
    NodeManager->>NodeManager: 更新节点状态为 online
    Note over Worker,NodeManager: 每隔 15 秒发送心跳
```

## 消息队列架构

RabbitMQ 使用两个 Exchange 进行消息分发：

| Exchange | 类型 | 用途 |
|----------|------|------|
| `node.events` | fanout | 节点事件广播（注册、心跳） |
| `task.events` | topic | 任务分配和状态上报 |

### Routing Key 规则

| Routing Key | 用途 |
|-------------|------|
| `worker.{nodeId}.tasks` | 分配任务到指定节点 |
| `task.status` | 任务状态上报 |
| `node.register` | 节点注册 |
| `node.heartbeat` | 节点心跳 |

## 监控指标

### 系统级指标

| 指标 | 描述 | 阈值 |
|--------|------|------|
| 活跃流数量 | 当前正在转码的流数 | - |
| 在线节点数量 | 可用的转码节点数 | - |
| 平均 CPU 使用率 | 所有在线节点的平均 CPU | 警告: 80%, 严重: 90% |
| 平均内存使用率 | 所有在线节点的平均内存 | 警告: 85%, 严重: 90% |
| 平均转码延迟 | 所有流的平均转码延迟 | 警告: 2s, 严重: 3s |

### 节点级指标

| 指标 | 描述 |
|--------|------|
| CPU 使用率 | 节点 CPU 使用百分比 |
| 内存使用率 | 节点内存使用百分比 |
| 当前任务数 | 节点当前正在执行的任务数 |
| 最后心跳时间 | 节点最后发送心跳的时间 |

### 流级指标

| 指标 | 描述 |
|--------|------|
| 流帧率 | FFmpeg 输出的实时帧率 |
| 码率 | 当前转码码率 |
| 丢帧数 | 累计丢帧数 |
| 编码帧数 | 累计编码帧数 |
| 转码延迟 | 从输入到输出的延迟 |

## 安全考虑

1. **API 认证**: 使用 JWT Token 进行用户身份验证
2. **CORS 配置**: 生产环境需配置允许的域名
3. **RabbitMQ 认证**: 生产环境需更改默认用户名和密码
4. **数据库连接**: 使用 SSL 连接数据库
5. **敏感信息**: 使用环境变量或密钥管理系统存储密码和密钥

## 扩展性设计

1. **水平扩展**: 转码节点可动态增减
2. **任务队列**: 使用 RabbitMQ 缓冲任务请求
3. **负载均衡**: 调度器自动选择最优节点
4. **数据库扩展**: 支持主从复制和分库分表
