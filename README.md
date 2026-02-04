# Video Transcoding System

基于 FFmpeg 的分布式在线视频流实时转码管理系统。

## 功能特性

- 支持 RTSP 和 RTMP 协议拉取输入流
- 多分辨率输出（1080p/720p/480p/360p）
- 支持 H.264/H.265 视频编码器
- HLS 和 RTMP 双格式输出
- 分布式任务调度和负载均衡
- 实时监控和告警
- Web 管理界面

## 系统架构

```
客户端层 (Web/API)
    ↓
API 网关层
    ↓
管理节点 (调度器/节点管理/流管理/监控)
    ↔ RabbitMQ
    ↓
转码节点 (Worker + FFmpeg)
    ↓
存储层 (HLS 分片/日志)
```

## 技术栈

- **后端**: Go 1.21+
- **前端**: Vue 3 + Vite
- **消息队列**: RabbitMQ
- **数据库**: PostgreSQL
- **缓存**: Redis
- **转码引擎**: FFmpeg

## 快速开始

### 使用 Docker Compose

```bash
# 启动所有服务
docker-compose up -d

# 查看日志
docker-compose logs -f

# 停止服务
docker-compose down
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

# 4. 配置管理节点
cp configs/manager.example.yaml configs/manager.yaml
vim configs/manager.yaml

# 5. 配置转码节点
cp configs/worker.example.yaml configs/worker.yaml
vim configs/worker.yaml

# 6. 启动服务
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
│   │   ├── api/           # API 服务
│   │   ├── scheduler/     # 任务调度器
│   │   ├── nodemgr/       # 节点管理器
│   │   ├── streammgr/     # 流管理器
│   │   ├── configmgr/     # 配置管理器
│   │   └── monitor/       # 监控服务
│   ├── worker/             # 转码节点组件
│   │   ├── task/          # 任务执行器
│   │   ├── parser/        # FFmpeg 解析器
│   │   ├── reporter/      # 状态上报器
│   │   └── ffmpeg/        # FFmpeg 进程管理
│   ├── common/             # 公共组件
│   │   ├── config/        # 配置管理
│   │   ├── models/        # 数据模型
│   │   └── rabbitmq/      # RabbitMQ 客户端
│   └── pkg/               # 工具包
├── web/                    # 前端代码
│   ├── src/
│   │   ├── components/    # Vue 组件
│   │   ├── views/        # 页面视图
│   │   ├── stores/       # Pinia 状态管理
│   │   ├── api/          # API 客户端
│   │   └── router/       # 路由配置
│   └── package.json
├── configs/               # 配置文件
├── scripts/               # 部署脚本
├── docker/                # Docker 配置
└── docs/                 # 文档
```

## API 文档

### 创建直播流

```
POST /api/v1/streams
Content-Type: application/json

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

### 获取播放地址

```
GET /api/v1/streams/:id/playback?format=hls
```

## 配置说明

### 管理节点配置

```yaml
api:
  listen_addr: ":8080"
  base_url: "http://localhost:8080"

rabbitmq:
  url: "amqp://guest:guest@localhost:5672/"

database:
  host: "localhost"
  port: 5432
  database: "video_transcoding"
```

### 转码节点配置

```yaml
node:
  id: "worker-001"
  cpu_cores: 16
  memory_gb: 32
  max_concurrent_tasks: 8

ffmpeg:
  path: "/usr/bin/ffmpeg"
```

## 许可证

MIT
