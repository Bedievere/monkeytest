# 转码节点

## 概述

转码节点 (Transcoding Node) 是系统中执行实际视频流转码任务的工作服务器。它通过 RabbitMQ 接收来自管理节点的任务分配，使用 FFmpeg 进行实时转码，并将转码状态上报回管理节点。

## 功能

### 核心功能

| 功能 | 描述 |
|------|------|
| 节点注册 | 启动时向管理节点注册并报告处理能力 |
| 心跳上报 | 定期（每 15 秒）上报节点状态 |
| 任务接收 | 接收来自管理节点的转码任务 |
| FFmpeg 执行 | 启动和管理 FFmpeg 转码进程 |
| 状态上报 | 定期（每 5 秒）上报转码状态 |
| 资源监控 | 监控 CPU 和内存使用率 |
| 异常处理 | 处理 FFmpeg 进程异常和任务失败 |

## 工作流程

```mermaid
stateDiagram-v2
    [*] --> Starting: 节点启动
    Starting --> Registering: 向管理节点注册
    Registering --> Online: 注册成功
    Online --> Receiving: 接收任务
    Receiving --> Transcoding: 执行转码
    Transcoding --> Reporting: 上报状态
    Reporting --> Transcoding: 继续转码
    Transcoding --> Stopping: 接收停止命令
    Stopping --> Cleanup: 清理资源
    Cleanup --> Online: 等待下一个任务
    Transcoding --> Error: FFmpeg 异常
    Error --> Reporting: 上报错误
    Reporting --> Online: 等待重试
    Online --> Offline: 管理节点离线
```

## 组件结构

```
internal/worker/
├── task/
│   ├── executor.go        # 任务执行器
│   └── manager.go         # 节点管理器
├── parser/
│   ├── ffmpeg_parser.go  # FFmpeg 命令解析
│   └── log_parser.go     # FFmpeg 日志解析
├── reporter/
│   └── reporter.go       # 状态上报器
└── ffmpeg/
    └── process.go        # FFmpeg 进程管理
```

## 任务执行器

负责 FFmpeg 任务的生命周期管理。

### 方法

| 方法 | 描述 |
|------|------|
| `NewTaskExecutor()` | 创建任务执行器实例 |
| `Start()` | 启动任务执行器 |
| `Stop()` | 停止所有任务 |
| `ExecuteTask()` | 执行指定的转码任务 |
| `StopTask()` | 停止指定的任务 |
| `GetTask()` | 获取任务状态 |
| `GetActiveTasks()` | 获取所有活跃任务 |

### 任务状态

| 状态 | 描述 |
|------|------|
| `pending` | 任务已创建，等待执行 |
| `running` | FFmpeg 进程正在运行 |
| `stopped` | 任务被主动停止 |
| `failed` | 任务执行失败 |

## FFmpeg 解析器

负责将转码参数转换为 FFmpeg 命令。

### 方法

| 方法 | 描述 |
|------|------|
| `NewFFmpegParser()` | 创建解析器实例 |
| `BuildFFmpegCommand()` | 构建 FFmpeg 命令 |
| `PrettyPrintCommand()` | 格式化输出命令用于调试 |

### 命令生成规则

FFmpeg 命令格式：

```
ffmpeg -i <input_url> \
  -c:v <video_encoder> -preset <preset> -b:v <bitrate> \
  -maxrate <max_bitrate> -bufsize <buffer_size> \
  -r <fps> -s <width>x<height> \
  -c:a <audio_encoder> -b:a <bitrate> \
  -ar <sample_rate> -ac <channels> \
  -f hls -hls_time <segment_duration> -hls_list_size <playlist_size> \
  -hls_segment_filename <segment_pattern> <playlist_path> \
  -f flv <rtmp_url>
```

### 码率计算

- 最大码率：目标码率 x 1.1
- 缓冲区大小：目标码率 x 1.5

## 日志解析器

负责解析 FFmpeg 输出日志以获取转码统计信息。

### 解析规则

| 正则表达式 | 提取内容 |
|-----------|-----------|
| `frame=\s*(\d+)` | 编码帧数 |
| `fps=\s*([\d.]+)` | 实时帧率 |
| `bitrate=\s*([\d.]+[KMG]bits/s)` | 当前码率 |
| `time=\s*([\d:]+)` | 编码时长 |

### 检测错误

检测包含 `[error]` 或 `[fatal]` 的日志行。

## 状态上报器

负责向管理节点上报任务状态。

### 上报格式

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

### 上报间隔

- 正常状态：每 5 秒
- 状态变化：立即上报

## 节点配置

转码节点配置项：

```yaml
node:
  id: "worker-001"
  hostname: "worker-001"
  ip: "192.168.1.100"
  cpu_cores: 16
  memory_gb: 32
  max_concurrent_tasks: 8

ffmpeg:
  path: "/usr/bin/ffmpeg"
  nice_level: 0
  log_level: "info"

rabbitmq:
  url: "amqp://guest:guest@localhost:5672/"
```

## 错误处理

### 错误类型

| 错误 | 处理方式 |
|--------|----------|
| FFmpeg 进程异常退出 | 上报错误状态，清理资源 |
| FFmpeg 命令构建失败 | 记录错误，不创建任务 |
| FFmpeg 未找到 | 使用备用路径或记录错误 |
| 输入流不可访问 | 等待 10 秒重试，最多 3 次 |

### 资源清理

- 终止 FFmpeg 进程
- 关闭文件描述符
- 删除临时文件
- 停止状态上报定时器

## 性能考虑

| 因素 | 建议 |
|------|--------|
| CPU 限制 | 单个转码任务不应占用超过 1 个 CPU 核心的 100% |
| 内存限制 | 监控内存使用，避免 OOM |
| 并发任务数 | 根据 CPU 核心数和内存大小设置最大并发数 |
| 网络带宽 | 确保有足够的带宽进行推流 |
