# 节点管理器

## 概述

节点管理器负责管理转码节点的注册、心跳、状态监控和离线检测。

## 组件结构

```go
type NodeManager struct {
    ctx        context.Context
    cfg        *config.ManagerConfig
    mq         *rabbitmq.Client
    nodes      map[string]*Node
    nodesMutex sync.RWMutex
    stopCh     chan struct{}
    subCh      <-chan amqp.Delivery
}
```

## 节点注册

### 注册流程

```mermaid
sequenceDiagram
    participant Worker
    participant RabbitMQ
    participant NodeManager
    participant DB

    Worker->>Worker: 启动节点
    Worker->>RabbitMQ: 发送 node.register
    RabbitMQ->>NodeManager: 投递消息
    NodeManager->>NodeManager: 创建节点记录
    NodeManager->>DB: INSERT INTO nodes
    NodeManager->>NodeManager: 更新状态为 online
```

### 注册消息格式

```json
{
  "type": "node.register",
  "nodeId": "worker-001",
  "payload": {
    "hostname": "worker-001",
    "ip": "192.168.1.100",
    "cpuCores": "16",
    "memoryGB": "32",
    "maxConcurrentTasks": "8"
  },
  "timestamp": "2026-02-04T00:00:00Z"
}
```

### 注册处理

```go
func (nm *NodeManager) handleNodeRegister(event *models.NodeEvent) {
    nm.nodesMutex.Lock()
    defer nm.nodesMutex.Unlock()

    node := &Node{
        Node: &models.Node{
            ID:       event.NodeID,
            Hostname: event.Payload["hostname"],
            IP:       event.Payload["ip"],
            Status:   "online",
            Capabilities: &models.Capabilities{
                MaxConcurrentTasks: parseInt(event.Payload["maxConcurrentTasks"]),
                CPUCores:          parseInt(event.Payload["cpuCores"]),
                MemoryGB:          parseInt(event.Payload["memoryGB"]),
            },
            LastHeartbeat: time.Now(),
        },
    }

    nm.nodes[node.ID] = node

    log.Info().
        Str("nodeId", node.ID).
        Str("hostname", node.Hostname).
        Msg("Node registered")
}
```

## 心跳机制

### 心跳流程

```mermaid
sequenceDiagram
    participant Worker
    participant RabbitMQ
    participant NodeManager
    participant DB

    loop 每 15 秒
        Worker->>RabbitMQ: 发送 node.heartbeat
        RabbitMQ->>NodeManager: 投递消息
        NodeManager->>NodeManager: 更新节点状态
        NodeManager->>DB: UPDATE nodes SET ...
    end
```

### 心跳消息格式

```json
{
  "type": "node.heartbeat",
  "nodeId": "worker-001",
  "payload": {
    "cpuUsage": "45.5",
    "memoryUsage": "60.2",
    "currentTasks": "3"
  },
  "timestamp": "2026-02-04T12:00:00Z"
}
```

### 心跳处理

```go
func (nm *NodeManager) handleNodeHeartbeat(event *models.NodeEvent) {
    nm.nodesMutex.Lock()
    defer nm.nodesMutex.Unlock()

    node, exists := nm.nodes[event.NodeID]
    if !exists {
        log.Warn().
            Str("nodeId", event.NodeID).
            Msg("Received heartbeat from unknown node")
        return
    }

    node.Stats.CPUUsage = parseFloat(event.Payload["cpuUsage"])
    node.Stats.MemoryUsage = parseFloat(event.Payload["memoryUsage"])
    node.Stats.CurrentTasks = parseInt(event.Payload["currentTasks"])
    node.LastHeartbeat = time.Now()

    log.Debug().
        Str("nodeId", node.ID).
        Float64("cpu", node.Stats.CPUUsage).
        Float64("memory", node.Stats.MemoryUsage).
        Int("tasks", node.Stats.CurrentTasks).
        Msg("Node heartbeat updated")
}
```

## 离线检测

### 检测逻辑

```go
func (nm *NodeManager) checkNodeHealth() {
    nm.nodesMutex.Lock()
    defer nm.nodesMutex.Unlock()

    now := time.Now()
    offlineThreshold := time.Duration(nm.cfg.NodeManager.OfflineThreshold) * time.Second

    for id, node := range nm.nodes {
        if now.Sub(node.LastHeartbeat) > offlineThreshold {
            log.Warn().
                Str("nodeId", id).
                Time("lastHeartbeat", node.LastHeartbeat).
                Msg("Node marked as offline")

            node.Status = "offline"

            nm.handleNodeOffline(node)
        }
    }
}
```

### 离线处理

```go
func (nm *NodeManager) handleNodeOffline(node *Node) {
    // 1. 获取该节点上的所有任务
    tasks := nm.GetNodeTasks(node.ID)

    // 2. 标记任务为节点故障
    for _, task := range tasks {
        nm.reassignTask(task.ID)
    }

    // 3. 通知监控服务
    // 发送节点离线告警
}
```

## 任务分配

### 分配流程

```go
func (nm *NodeManager) AssignTask(nodeID string, task interface{}) error {
    return nm.mq.PublishTask(nodeID, task)
}
```

### 任务消息格式

```json
{
  "type": "task.assign",
  "taskId": "task-xxx",
  "streamId": "stream-xxx",
  "inputUrl": "rtsp://example.com/live/stream",
  "outputProfiles": [...]
}
```

## 节点查询

### 获取在线节点

```go
func (nm *NodeManager) GetOnlineNodes() []*Node {
    nm.nodesMutex.RLock()
    defer nm.nodesMutex.RUnlock()

    var online []*Node
    for _, node := range nm.nodes {
        if node.Status == "online" {
            online = append(online, node)
        }
    }
    return online
}
```

### 检查节点可接受任务

```go
func (nm *NodeManager) CanAcceptTask(nodeID string) bool {
    nm.nodesMutex.RLock()
    defer nm.nodesMutex.RUnlock()

    node, exists := nm.nodes[nodeID]
    if !exists || node.Status != "online" {
        return false
    }

    // 检查资源阈值
    if node.Stats.CPUUsage >= float64(nm.cfg.NodeManager.CPUThreshold) {
        return false
    }

    if node.Stats.MemoryUsage >= float64(nm.cfg.NodeManager.MemoryThreshold) {
        return false
    }

    if node.Stats.CurrentTasks >= node.Capabilities.MaxConcurrentTasks {
        return false
    }

    return true
}
```

## 启动停止

### 启动管理器

```go
func (nm *NodeManager) Start() {
    go nm.processMessages()
    go nm.runHealthChecker()
    log.Info().Msg("Node manager started")
}
```

### 停止管理器

```go
func (nm *NodeManager) Stop() {
    close(nm.stopCh)
    nm.mq.Close()
    log.Info().Msg("Node manager stopped")
}
```

## 配置参数

```yaml
node_manager:
  offline_threshold: 45    # 离线检测阈值（秒）
  cpu_threshold: 85        # CPU 使用率阈值（%）
  memory_threshold: 90     # 内存使用率阈值（%）
```

## 监控指标

### 节点指标

| 指标 | 说明 |
|------|------|
| 总节点数 | 所有注册的节点数量 |
| 在线节点数 | 状态为 online 的节点数 |
| 离线节点数 | 状态为 offline 的节点数 |
| 平均 CPU 使用率 | 在线节点的平均 CPU |
| 平均内存使用率 | 在线节点的平均内存 |
| 总任务容量 | 所有节点的最大并发任务数 |
| 已用任务数 | 当前正在执行的任务数 |

### 节点利用率

```go
利用率 = 已用任务数 / 总任务容量
```

## 数据持久化

### 数据库表

```sql
CREATE TABLE nodes (
    id VARCHAR(64) PRIMARY KEY,
    hostname VARCHAR(100) NOT NULL,
    ip VARCHAR(50) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'offline',
    cpu_cores INTEGER NOT NULL,
    memory_gb INTEGER NOT NULL,
    max_concurrent_tasks INTEGER NOT NULL,
    cpu_usage DECIMAL(5,2) DEFAULT 0,
    memory_usage DECIMAL(5,2) DEFAULT 0,
    current_tasks INTEGER DEFAULT 0,
    last_heartbeat TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
```

### 历史统计

```sql
CREATE TABLE node_stats (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    node_id VARCHAR(64) REFERENCES nodes(id) ON DELETE CASCADE,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL,
    cpu_usage DECIMAL(5,2),
    memory_usage DECIMAL(5,2),
    current_tasks INTEGER
);

CREATE INDEX idx_node_stats_node_id_timestamp
ON node_stats(node_id, timestamp DESC);
```

## 扩展点

### 节点分组

支持按标签或机房分组节点：

```go
type Node struct {
    ...
    Group string // 节点分组
    Region string // 地区
}
```

### 亲和性调度

支持任务与节点的亲和性：

```go
type TaskAssignment struct {
    ...
    Affinity *AffinityRule
}

type AffinityRule struct {
    NodeGroup string // 指定节点组
    Region    string // 指定地区
}
```

### 节点预热

节点注册时进行预热：

```go
func (nm *NodeManager) handleNodeRegister(event *models.NodeEvent) {
    // 注册节点后
    // 发送预热任务
    if err := nm.mq.PublishTask(event.NodeID, warmupTask); err != nil {
        log.Warn().Err(err).Msg("Failed to send warmup task")
    }
}
```
