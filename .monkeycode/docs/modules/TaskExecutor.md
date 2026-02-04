# 任务执行器

## 概述

任务执行器是转码节点的核心组件，负责管理 FFmpeg 转码任务的完整生命周期。

## 组件结构

```go
type TaskExecutor struct {
    ctx        context.Context
    cfg        *config.WorkerConfig
    parser     *parser.FFmpegParser
    reporter   *reporter.StatusReporter
    tasks      map[string]*TranscodingTask
    tasksMut   sync.RWMutex
    stopCh     chan struct{}
}

type TranscodingTask struct {
    ID          string
    StreamID    string
    InputURL    string
    Profiles    []ProfileInfo
    FFmpegCmd   *exec.Cmd
    FFmpegPid   int
    Status      string
    Stats       *TaskStats
    Error       string
    CancelFunc  context.CancelFunc
}
```

## 任务状态

```mermaid
stateDiagram-v2
    [*] --> pending: 任务创建
    pending --> running: 启动 FFmpeg
    running --> running: 转码进行中
    running --> stopped: 停止命令
    running --> completed: FFmpeg 正常退出
    running --> failed: FFmpeg 异常退出
    stopped --> [*]
    completed --> [*]
    failed --> [*]
```

## 核心操作

### 启动执行器

```go
func (te *TaskExecutor) Start() {
    log.Info().Msg("Task executor started")
}
```

### 执行任务

```go
func (te *TaskExecutor) ExecuteTask(taskID, streamID, inputURL string, profiles []ProfileInfo) error {
    task := &TranscodingTask{
        ID:       taskID,
        StreamID: streamID,
        InputURL: inputURL,
        Profiles: profiles,
        Status:   "pending",
        Stats:    &TaskStats{},
    }

    // 生成 FFmpeg 命令
    cmd, err := te.parser.BuildFFmpegCommand(inputURL, profiles)
    if err != nil {
        return fmt.Errorf("failed to build FFmpeg command: %w", err)
    }

    task.FFmpegCmd = cmd
    taskCtx, taskCancel := context.WithCancel(te.ctx)
    task.CancelFunc = taskCancel
    task.Status = "running"

    log.Info().
        Str("taskId", taskID).
        Str("streamId", streamID).
        Str("inputUrl", inputURL).
        Msg("Starting transcoding task")

    te.tasksMut.Lock()
    te.tasks[taskID] = task
    te.tasksMut.Unlock()

    go te.runTask(task)

    return nil
}
```

### 运行任务

```go
func (te *TaskExecutor) runTask(task *TranscodingTask) {
    defer func() {
        if r := recover(); r != nil {
            log.Error().
                Interface("panic", r).
                Str("taskId", task.ID).
                Msg("Task execution panic")
            task.Status = "failed"
            task.Error = fmt.Sprintf("panic: %v", r)
        }
    }()

    // 启动 FFmpeg 进程
    output, err := task.FFmpegCmd.CombinedOutput()
    if err != nil {
        log.Error().
            Err(err).
            Str("taskId", task.ID).
            Bytes("output", output).
            Msg("FFmpeg process failed")

        task.Status = "failed"
        task.Error = err.Error()

        te.reporter.ReportStatus(task.ID, task.StreamID, "failed", task.Stats, task.Error)
        return
    }

    task.Status = "completed"
    log.Info().
        Str("taskId", task.ID).
        Msg("Transcoding task completed")

    te.reporter.ReportStatus(task.ID, task.StreamID, "completed", task.Stats, "")
}
```

### 停止任务

```go
func (te *TaskExecutor) StopTask(taskID string) error {
    te.tasksMut.Lock()
    defer te.tasksMut.Unlock()

    task, exists := te.tasks[taskID]
    if !exists {
        return ErrTaskNotFound
    }

    te.stopTask(task)
    delete(te.tasks, taskID)

    return nil
}
```

### 停止任务内部实现

```go
func (te *TaskExecutor) stopTask(task *TranscodingTask) {
    log.Info().Str("taskId", task.ID).Msg("Stopping transcoding task")

    // 取消上下文
    if task.CancelFunc != nil {
        task.CancelFunc()
    }

    // 终止 FFmpeg 进程
    if task.FFmpegCmd != nil && task.FFmpegCmd.Process != nil {
        if err := task.FFmpegCmd.Process.Kill(); err != nil {
            log.Error().
                Err(err).
                Str("taskId", task.ID).
                Msg("Failed to kill FFmpeg process")
        }
    }

    task.Status = "stopped"
}
```

### 查询任务

```go
func (te *TaskExecutor) GetTask(taskID string) (*TranscodingTask, error) {
    te.tasksMut.RLock()
    defer te.tasksMut.RUnlock()

    task, exists := te.tasks[taskID]
    if !exists {
        return nil, ErrTaskNotFound
    }

    return task, nil
}
```

### 获取活跃任务

```go
func (te *TaskExecutor) GetActiveTasks() []*TranscodingTask {
    te.tasksMut.RLock()
    defer te.tasksMut.RUnlock()

    var active []*TranscodingTask
    for _, task := range te.tasks {
        if task.Status == "running" {
            active = append(active, task)
        }
    }

    return active
}
```

## 停止执行器

```go
func (te *TaskExecutor) Stop() {
    close(te.stopCh)

    te.tasksMut.Lock()
    defer te.tasksMut.Unlock()

    for _, task := range te.tasks {
        te.stopTask(task)
    }
}
```

## 资源管理

### 并发限制

```go
func (te *TaskExecutor) canStartTask() bool {
    activeCount := len(te.GetActiveTasks())
    maxTasks := te.cfg.Node.MaxConcurrentTasks
    return activeCount < maxTasks
}
```

### 内存限制

监控 FFmpeg 进程的内存使用，防止 OOM：

```go
func (te *TaskExecutor) monitorMemoryUsage(pid int) {
    // 使用 /proc/<pid>/stat 读取内存使用
    // 超过阈值时发送告警
}
```

## 错误处理

### 错误分类

| 错误类型 | 处理方式 |
|---------|----------|
| FFmpeg 启动失败 | 重试 3 次，记录错误日志 |
| FFmpeg 运行时异常 | 标记任务为 failed，上报状态 |
| 输入流不可访问 | 等待 10 秒重连 |
| 磁盘空间不足 | 停止任务，发送告警 |
| 进程被杀死 | 标记任务为 failed |

### 错误上报

```go
func (te *TaskExecutor) reportError(task *TranscodingTask, err error) {
    task.Error = err.Error()

    te.reporter.ReportStatus(task.ID, task.StreamID, "failed", task.Stats, err.Error())
}
```

## 性能优化

### 日志缓冲

避免过多的日志输出影响性能：

```go
// 只在 DEBUG 模式下输出详细日志
if te.cfg.Debug {
    log.Debug().Str("taskId", taskID).Msg("...")
}
```

### 资源清理

及时释放不再需要的资源：

```go
defer func() {
    // 清理临时文件
    // 关闭文件描述符
    // 释放内存
}()
```

## 配置参数

```yaml
node:
  max_concurrent_tasks: 8

ffmpeg:
  path: "/usr/bin/ffmpeg"
  nice_level: 0
  log_level: "info"
  log_output: "/var/log/worker/ffmpeg.log"
```

## 扩展点

### 任务优先级

支持任务优先级调度：

```go
type TranscodingTask struct {
    ...
    Priority int
}

const (
    PriorityHigh   = 1
    PriorityMedium = 2
    PriorityLow    = 3
)
```

### 任务依赖

支持任务依赖关系：

```go
type TranscodingTask struct {
    ...
    DependsOn []string  // 依赖的任务 ID
}
```

### 任务超时

支持设置任务超时时间：

```go
type TranscodingTask struct {
    ...
    Timeout time.Duration
}
```
