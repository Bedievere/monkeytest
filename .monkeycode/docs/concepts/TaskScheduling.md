# 任务调度

## 概述

任务调度器负责将新创建的转码任务分配给最合适的转码节点，实现负载均衡和资源优化。

## 调度策略

### 负载评分算法

每个节点计算一个负载评分，分数越低表示负载越轻：

```
负载评分 = CPU使用率 x 0.4 + 内存使用率 x 0.3 + 任务占用率 x 0.3

任务占用率 = 当前任务数 / 最大并发任务数
```

### 节点选择流程

```mermaid
flowchart TD
    A[开始调度] --> B[获取所有在线节点]
    B --> C{有可用节点?}
    C -->|否| D[拒绝任务]
    C -->|是| E[过滤节点]
    E --> F[计算每个节点负载评分]
    F --> G[选择评分最低的节点]
    G --> H{节点可接受任务?}
    H -->|否| E
    H -->|是| I[分配任务到节点]
    I --> J[更新任务状态为 transcoding]
    J --> K[通过 RabbitMQ 发送任务]
    K --> L[完成调度]
```

### 节点过滤条件

节点必须满足以下条件才可被选中：

1. 状态为 `online`
2. 当前任务数 < 最大并发任务数
3. CPU 使用率 < 90%
4. 内存使用率 < 95%

## 任务队列

### 队列特性

| 特性 | 描述 |
|------|------|
| 容量 | 1000 个任务 |
| 缓冲区 | 无界 channel |
| 阻塞策略 | 满队列返回错误 |

### 队列管理

```go
type Scheduler struct {
    taskQueue chan *TaskAssignment
    workers   int
    stopCh    chan struct{}
}
```

任务进入队列：

```go
select {
case s.taskQueue <- task:
    return nil
default:
    return ErrTaskQueueFull
}
```

## 工作协程

调度器使用多个工作协程从队列中取出任务并处理：

```go
func (s *Scheduler) Start() {
    for i := 0; i < s.workers; i++ {
        go s.runWorker()
    }
}
```

### 工作协程逻辑

```mermaid
flowchart TD
    A[工作协程启动] --> B[等待任务]
    B --> C{任务队列有数据?}
    C -->|是| D[取出任务]
    C -->|否| E{停止信号?}
    E -->|否| B
    E -->|是| F[协程退出]
    D --> G[选择节点]
    G --> H[发送任务到 RabbitMQ]
    H --> I[更新流状态]
    I --> J[记录日志]
    J --> B
```

## 故障处理

### 节点不可用

当所有节点都不可用时：

1. 记录警告日志
2. 将任务状态更新为 `failed`
3. 返回服务不可用错误（503）

```go
if node == nil {
    s.streamMgr.UpdateTaskStatus(task.TaskID, "failed", "No available nodes")
    return
}
```

### 任务分配失败

当 RabbitMQ 发送失败时：

1. 记录错误日志
2. 更新任务状态为 `failed`
3. 任务返回队列供重试

### 节点离线处理

节点离线由节点管理器负责处理：

1. 检测到节点离线
2. 将该节点上的任务标记为 `节点故障`
3. 重新分配任务到其他节点

## 性能优化

### 批量分配

对于大量任务，调度器支持批量分配：

- 一次取出多个任务
- 批量分配到同一节点
- 减少网络开销

### 负载预测

基于历史数据预测节点负载：

- 记录节点的负载历史
- 预测未来负载趋势
- 提前进行任务重分配

### 动态调整

根据系统状态动态调整参数：

- 任务队列满时自动增加工作协程数
- 节点负载高时降低分配速率
- 系统空闲时减少工作协程数

## 监控指标

### 调度器指标

| 指标 | 描述 |
|------|------|
| 队列长度 | 当前等待分配的任务数 |
| 分配速率 | 每秒分配的任务数 |
| 平均分配延迟 | 任务创建到分配的时间差 |
| 节点负载分布 | 各节点的负载评分分布 |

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
)
```

## 配置参数

```yaml
scheduler:
  workers: 4              # 调度工作协程数
  task_queue_size: 1000   # 任务队列大小
  task_timeout: 5m        # 任务超时时间
```

## 扩展点

### 自定义调度算法

可通过实现 `NodeSelector` 接口自定义调度算法：

```go
type NodeSelector interface {
    SelectNode(nodes []*Node) (*Node, error)
}
```

### 多机房调度

支持跨机房调度：

- 优先选择同机房节点
- 跨机房时考虑网络延迟
- 故障时自动切换机房
