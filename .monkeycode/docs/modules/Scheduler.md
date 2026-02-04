# 任务调度器

## 概述

任务调度器负责将新创建的转码任务分配给最合适的转码节点，实现负载均衡和资源优化。

## 组件结构

```go
type Scheduler struct {
    ctx        context.Context
    cfg        *config.ManagerConfig
    nodeMgr    *nodemgr.NodeManager
    streamMgr  *streammgr.StreamManager
    taskQueue  chan *TaskAssignment
    stopCh     chan struct{}
    once       sync.Once
    workers    int
}

type TaskAssignment struct {
    TaskID     string
    StreamID   string
    InputURL   string
    Profiles   []streammgr.OutputProfileInfo
}
```

## 调度算法

### 负载评分

```go
func (s *Scheduler) calculateNodeScore(node *nodemgr.Node) float64 {
    stats := node.Stats
    return stats.CPUUsage*0.4 +
           stats.MemoryUsage*0.3 +
           float64(stats.CurrentTasks)/float64(node.Capabilities.MaxConcurrentTasks)*0.3
}
```

### 权重说明

| 权重 | 因素 | 说明 |
|------|------|------|
| 0.4 | CPU 使用率 | CPU 负载是最重要的因素 |
| 0.3 | 内存使用率 | 内存使用影响新任务分配 |
| 0.3 | 任务占用率 | 避免过载单个节点 |

### 节点选择流程

```mermaid
flowchart TD
    A[获取任务] --> B[获取在线节点]
    B --> C{有可用节点?}
    C -->|否| D[拒绝任务，返回错误]
    C -->|是| E[过滤不可用节点]
    E --> F[计算每个节点负载评分]
    F --> G[选择评分最低的节点]
    G --> H{节点可接受任务?}
    H -->|否| E
    H -->|是| I[分配任务到节点]
    I --> J[发送到 RabbitMQ]
    J --> K[更新流状态]
    K --> L[记录日志]
```

## 工作协程

### 启动工作协程

```go
func (s *Scheduler) Start() {
    for i := 0; i < s.workers; i++ {
        go s.runWorker()
    }
    log.Info().Int("workers", s.workers).Msg("Scheduler started")
}
```

### 工作协程逻辑

```go
func (s *Scheduler) runWorker() {
    for {
        select {
        case task := <-s.taskQueue:
            s.processTask(task)
        case <-s.stopCh:
            return
        case <-s.ctx.Done():
            return
        }
    }
}
```

## 任务分配

### 任务入队

```go
func (s *Scheduler) AssignTask(task *TaskAssignment) error {
    select {
    case s.taskQueue <- task:
        return nil
    default:
        return ErrTaskQueueFull
    }
}
```

### 队列状态

| 状态 | 说明 |
|------|------|
| 正常 | 队列有空间，任务成功入队 |
| 满队列 | 队列已满（1000 个任务），拒绝任务 |

## 任务处理

### 处理逻辑

```go
func (s *Scheduler) processTask(task *TaskAssignment) {
    // 1. 选择最优节点
    node := s.selectNode()
    if node == nil {
        log.Warn().
            Str("taskId", task.TaskID).
            Msg("No available nodes for task")
        s.streamMgr.UpdateTaskStatus(task.TaskID, "failed", "No available nodes")
        return
    }

    // 2. 分配任务到节点
    if err := s.nodeMgr.AssignTask(node.ID, task); err != nil {
        log.Error().
            Err(err).
            Str("taskId", task.TaskID).
            Str("nodeId", node.ID).
            Msg("Failed to assign task to node")
        s.streamMgr.UpdateTaskStatus(task.TaskID, "failed", err.Error())
        return
    }

    // 3. 记录成功日志
    log.Info().
        Str("taskId", task.TaskID).
        Str("nodeId", node.ID).
        Msg("Task assigned to node")
}
```

## 节点过滤

### 过滤条件

```go
func (s *Scheduler) selectNode() *nodemgr.Node {
    nodes := s.nodeMgr.GetOnlineNodes()
    if len(nodes) == 0 {
        return nil
    }

    var bestNode *nodemgr.Node
    bestScore := float64(1.0)

    for _, node := range nodes {
        // 检查节点是否可接受任务
        if !s.nodeMgr.CanAcceptTask(node.ID) {
            continue
        }

        // 计算负载评分
        score := s.calculateNodeScore(node)
        if score < bestScore {
            bestScore = score
            bestNode = node
        }
    }

    return bestNode
}
```

### 可接受任务条件

| 条件 | 阈值 |
|------|------|
| 节点状态 | online |
| 当前任务数 < 最大并发数 | - |
| CPU 使用率 < 90% | - |
| 内存使用率 < 95% | - |

## 停止调度器

```go
func (s *Scheduler) Stop() {
    s.once.Do(func() {
        close(s.stopCh)
    })
}
```

### 停止流程

1. 关闭停止通道
2. 所有工作协程退出循环
3. 未处理任务留在队列中

## 配置参数

```yaml
scheduler:
  workers: 4              # 调度工作协程数
  task_queue_size: 1000   # 任务队列大小
  task_timeout: 5m        # 任务超时时间
```

### 参数建议

| 环境 | workers 建议 |
|------|------------|
| 低负载 | 2 |
| 中等负载 | 4 |
| 高负载 | 8 |
| 超高负载 | 16 |

## 监控指标

### 调度器指标

| 指标 | 说明 |
|------|------|
| 队列长度 | 当前等待分配的任务数 |
| 分配速率 | 每秒分配的任务数 |
| 平均分配延迟 | 任务创建到分配的时间差 |
| 节点负载分布 | 各节点的负载评分分布 |
| 失败任务数 | 分配失败的任务数 |

### Prometheus 指标（可选）

```go
var (
    taskQueueLength = promauto.NewGauge(prometheus.GaugeOpts{
        Name: "scheduler_task_queue_length",
        Help: "Current task queue length",
    })
    taskAssignmentDuration = promauto.NewHistogram(prometheus.HistogramOpts{
        Name: "scheduler_task_assignment_duration_seconds",
        Help: "Task assignment duration",
    })
    taskAssignmentTotal = promauto.NewCounter(prometheus.CounterOpts{
        Name: "scheduler_task_assignment_total",
        Help: "Total number of task assignments",
    })
    taskAssignmentFailed = promauto.NewCounter(prometheus.CounterOpts{
        Name: "scheduler_task_assignment_failed_total",
        Help: "Total number of failed task assignments",
    })
)
```

## 错误处理

### 错误类型

| 错误 | 处理方式 |
|------|----------|
| `ErrTaskQueueFull` | 返回 503 Service Unavailable |
| 无可用节点 | 标记任务为失败，记录日志 |
| RabbitMQ 发送失败 | 任务返回队列供重试 |

### 重试策略

任务分配失败时的处理：

1. 记录错误日志
2. 将任务状态更新为 failed
3. 通知前端任务失败
4. 任务由用户手动重试

## 扩展点

### 自定义调度算法

实现不同的调度算法：

```go
type NodeSelector interface {
    SelectNode(nodes []*Node) (*Node, error)
}

// 轮询调度
type RoundRobinSelector struct { ... }

// 最少连接调度
type LeastConnectionsSelector struct { ... }

// 地理位置
type GeoLocationSelector struct { ... }
```

### 优先级调度

支持任务优先级：

```go
type Priority int

const (
    PriorityLow Priority = iota
    PriorityMedium
    PriorityHigh
)

type TaskAssignment struct {
    ...
    Priority Priority
}
```
