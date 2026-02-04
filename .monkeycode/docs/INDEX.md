# 视频流转码管理系统 - 项目文档索引

## 项目概述

基于 FFmpeg 的分布式在线视频流实时转码管理系统，采用管理节点 + 多个转码节点的架构，支持 RTSP 和 RTMP 协议拉取输入流，输出 HLS 和 RTMP 格式的转码流。

## 技术栈

- **后端**: Go 1.21+
- **前端**: Vue 3 + Vite + Pinia
- **消息队列**: RabbitMQ
- **数据库**: PostgreSQL
- **缓存**: Redis
- **转码引擎**: FFmpeg

## 文档导航

### 系统设计

| 文档 | 描述 |
|--------|------|
| [系统架构](./ARCHITECTURE.md) | 整体系统架构、模块划分、技术选型 |
| [接口文档](./INTERFACES.md) | API 接口规范、WebSocket 协议、消息队列格式 |

### 开发指南

| 文档 | 描述 |
|--------|------|
| [开发者指南](./DEVELOPER_GUIDE.md) | 开发环境搭建、代码规范、贡献指南 |

### 核心概念

| 文档 | 描述 |
|--------|------|
| [转码节点](./concepts/TranscodingNode.md) | 转码节点的功能和工作原理 |
| [管理节点](./concepts/ManagementNode.md) | 管理节点的功能和工作原理 |
| [任务调度](./concepts/TaskScheduling.md) | 任务调度策略和负载均衡算法 |
| [流管理](./concepts/StreamManagement.md) | 流的生命周期和状态转换 |
| [监控告警](./concepts/Monitoring.md) | 监控指标和告警机制 |

### 模块文档

| 模块 | 描述 |
|--------|------|
| [API 服务](./modules/API.md) | API 网关和路由处理 |
| [任务调度器](./modules/Scheduler.md) | 任务调度和节点分配 |
| [节点管理器](./modules/NodeManager.md) | 节点注册、心跳和状态管理 |
| [流管理器](./modules/StreamManager.md) | 流的 CRUD 操作和状态管理 |
| [配置管理器](./modules/ConfigManager.md) | 输出配置的 CRUD 操作 |
| [监控服务](./modules/Monitor.md) | 统计收集和告警通知 |
| [任务执行器](./modules/TaskExecutor.md) | FFmpeg 任务执行和管理 |
| [FFmpeg 解析器](./modules/FFmpegParser.md) | FFmpeg 命令生成和日志解析 |
| [状态上报器](./modules/StatusReporter.md) | 任务状态上报到管理节点 |

## 快速开始

### 使用 Docker Compose 启动

```bash
docker-compose up -d
```

### 手动部署

```bash
# 1. 安装依赖
go mod download

# 2. 构建二进制文件
go build -o manager ./cmd/manager
go build -o worker ./cmd/worker

# 3. 初始化数据库
psql -U postgres -d video_transcoding -f scripts/init.sql

# 4. 配置服务
cp configs/manager.example.yaml configs/manager.yaml
cp configs/worker.example.yaml configs/worker.yaml

# 5. 启动服务
./manager &
./worker &
```

### 前端开发

```bash
cd web
npm install
npm run dev
```

## 项目结构

```
video-transcoding-system/
├── cmd/                    # 主程序入口
│   ├── manager/            # 管理节点
│   └── worker/             # 转码节点
├── internal/
│   ├── manager/            # 管理节点组件
│   ├── worker/             # 转码节点组件
│   └── common/             # 公共组件
├── web/                    # 前端代码
├── configs/               # 配置文件
├── scripts/               # 部署脚本
└── docker/                # Docker 配置
```

## 相关资源

- [需求文档](../specs/2026-02-04-video-transcoding-system/requirements.md)
- [技术设计](../specs/2026-02-04-video-transcoding-system/design.md)
- [开发进度](../PROGRESS.md)
