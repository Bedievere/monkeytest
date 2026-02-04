# 监控告警

## 概述

监控服务负责收集系统各组件的运行数据，生成统计指标，并在检测到异常情况时触发告警通知。

## 监控架构

```mermaid
graph TB
    subgraph "数据采集"
        Worker[转码节点]
        NodeManager[节点管理器]
        StreamManager[流管理器]
    end

    subgraph "监控服务"
        Collector[数据采集器]
        Analyzer[数据分析器]
        Threshold[阈值检测]
        Alerter[告警生成器]
    end

    subgraph "存储"
        DB[(历史数据库)]
        Redis[(实时缓存)]
    end

    subgraph "通知"
        WebSocket[实时推送]
        Email[邮件通知]
        Webhook[Webhook]
    end

    Worker --> Collector
    NodeManager --> Collector
    StreamManager --> Collector

    Collector --> Analyzer
    Analyzer --> DB
    Analyzer --> Redis

    Analyzer --> Threshold
    Threshold --> Alerter

    Alerter --> WebSocket
    Alerter --> Email
    Alerter --> Webhook
```

## 监控指标

### 系统级指标

| 指标 | 类型 | 采集频率 | 阈值 |
|------|------|----------|------|
| 活跃流数量 | Gauge | 5s | - |
| 总节点数量 | Gauge | 5s | - |
| 在线节点数量 | Gauge | 5s | - |
| 平均 CPU 使用率 | Gauge | 5s | 告警: 80%, 严重: 90% |
| 平均内存使用率 | Gauge | 5s | 告警: 85%, 严重: 95% |
| 平均转码延迟 | Gauge | 5s | 告警: 2s, 严重: 3s |
| 错误数量 | Counter | 实时 | - |

### 节点级指标

| 指标 | 类型 | 说明 |
|------|------|------|
| CPU 使用率 | Gauge | 节点 CPU 使用百分比 |
| 内存使用率 | Gauge | 节点内存使用百分比 |
| 当前任务数 | Gauge | 节点当前执行的任务数 |
| 最后心跳时间 | Gauge | 节点最后发送心跳的时间 |

### 流级指标

| 指标 | 类型 | 说明 |
|------|------|------|
| 实时帧率 | Gauge | FFmpeg 输出的当前帧率 |
| 实时码率 | Gauge | 当前转码码率 |
| 丢帧数 | Counter | 累计丢帧数量 |
| 编码帧数 | Counter | 累计编码帧数 |
| 转码延迟 | Gauge | 从输入到输出的延迟 |

## 阈值配置

### 默认阈值

```yaml
monitor:
  cpu_threshold: 80
  latency_threshold: 2.0
  memory_threshold: 90
  offline_threshold: 45
```

### 阈值级别

| 级别 | 严重程度 | 动作 |
|------|----------|------|
| info | 信息 | 记录日志 |
| warning | 警告 | 记录日志 + 推送通知 |
| critical | 严重 | 记录日志 + 推送通知 + 发送邮件 |

## 告警类型

### CPU 告警

#### 告警条件

- 单个节点 CPU > 90%
- 平均 CPU > 80%
- CPU > 90% 持续 5 分钟

#### 告警内容

```json
{
  "type": "cpu_high",
  "severity": "warning",
  "message": "节点 worker-001 CPU 使用率 92% 超过阈值",
  "context": {
    "nodeId": "worker-001",
    "cpuUsage": 92,
    "threshold": 90
  }
}
```

### 内存告警

#### 告警条件

- 单个节点内存 > 95%
- 平均内存 > 85%

#### 告警内容

```json
{
  "type": "memory_high",
  "severity": "warning",
  "message": "节点 worker-001 内存使用率 96% 超过阈值",
  "context": {
    "nodeId": "worker-001",
    "memoryUsage": 96,
    "threshold": 95
  }
}
```

### 延迟告警

#### 告警条件

- 单个流延迟 > 3s
- 平均延迟 > 2s
- 延迟 > 2s 持续 3 分钟

#### 告警内容

```json
{
  "type": "latency_high",
  "severity": "warning",
  "message": "流 stream-xxx 转码延迟 2.5s 超过阈值",
  "context": {
    "streamId": "stream-xxx",
    "latency": 2.5,
    "threshold": 2.0
  }
}
```

### 节点离线告警

#### 告警条件

- 节点超过 45 秒未发送心跳

#### 告警内容

```json
{
  "type": "node_offline",
  "severity": "critical",
  "message": "节点 worker-001 已离线",
  "context": {
    "nodeId": "worker-001",
    "lastHeartbeat": "2026-02-04T12:00:00Z",
    "affectedTasks": 3
  }
}
```

### 流断连告警

#### 告警条件

- 流 1 分钟内断连超过 3 次

#### 告警内容

```json
{
  "type": "stream_disconnected",
  "severity": "warning",
  "message": "流 stream-xxx 在 1 分钟内断连 4 次",
  "context": {
    "streamId": "stream-xxx",
    "disconnectionCount": 4,
    "timeWindow": "1m"
  }
}
```

## 告警通知

### 实时推送

通过 WebSocket 实时推送告警到前端：

```go
func (m *Monitor) sendAlert(alert *Alert) {
    m.notifyEvent(&MonitorEvent{
        Type:  "alert",
        Alert: alert,
    })
}
```

### 邮件通知（可选）

配置 SMTP 发送告警邮件：

```yaml
notification:
  email:
    enabled: true
    smtp_server: "smtp.example.com"
    smtp_port: 587
    smtp_username: "noreply@example.com"
    smtp_password: "<password>"
    from_address: "noreply@example.com"
    to_addresses: ["admin@example.com"]
```

### Webhook（可选）

支持自定义 Webhook 接收告警：

```yaml
notification:
  webhook:
    enabled: true
    url: "https://example.com/webhook"
    secret: "<webhook_secret>"
```

## 数据存储

### 实时数据

使用 Redis 存储实时监控数据：

```
monitor:stats:system  -> Hash {
    "activeStreams": 10,
    "onlineNodes": 4,
    "averageLatency": 1.5,
    ...
}

monitor:stats:node:{nodeId} -> Hash {
    "cpuUsage": 45.5,
    "memoryUsage": 60.2,
    ...
}
```

### 历史数据

使用 PostgreSQL 存储历史统计数据：

```sql
-- 保存历史统计
INSERT INTO stream_stats (
    stream_id, timestamp, fps, bitrate,
    dropped_frames, encoded_frames, latency
) VALUES ($1, $2, $3, $4, $5, $6, $7);

INSERT INTO node_stats (
    node_id, timestamp, cpu_usage, memory_usage, current_tasks
) VALUES ($1, $2, $3, $4, $5);
```

## 可视化

### 前端图表

前端使用 ECharts 展示监控数据：

1. CPU 使用率趋势图
2. 内存使用率趋势图
3. 转码延迟趋势图
4. 活跃流数量图
5. 节点负载分布图

### 图表类型

| 图表 | 类型 | 描述 |
|------|------|------|
| 趋势图 | Line | 显示指标随时间变化 |
| 节点分布图 | Bar | 各节点的负载对比 |
| 分辨率分布图 | Pie | 不同分辨率输出占比 |
| 错误分布图 | Bar | 各类错误数量 |

## 告警管理

### 告警确认

管理员可以确认已处理的告警：

```go
POST /api/v1/alerts/:id/acknowledge
```

### 告警历史

查询历史告警：

```sql
SELECT * FROM alerts
WHERE acknowledged = false
ORDER BY created_at DESC
LIMIT 100;
```

### 告警聚合

短时间内相同类型的告警进行聚合：

- 相同节点 CPU 告警：聚合为一条
- 相同流断连告警：聚合为一条
- 聚合时间窗口：5 分钟
