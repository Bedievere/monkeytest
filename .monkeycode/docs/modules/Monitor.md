# 监控服务

## 概述

监控服务负责收集系统中各组件的运行数据，生成统计指标，检测异常情况并触发告警通知。

## 组件结构

```go
type Monitor struct {
    ctx        context.Context
    cfg        *config.ManagerConfig
    nodeMgr    *nodemgr.NodeManager
    streamMgr  *streammgr.StreamManager
    stats      *SystemStats
    statsMut  sync.RWMutex
    subs       map[chan *MonitorEvent]struct{}
    subsMut    sync.RWMutex
    stopCh     chan struct{}
}
```

## 系统统计

```go
type SystemStats struct {
    ActiveStreams  int       `json:"activeStreams"`
    TotalNodes     int       `json:"totalNodes"`
    OnlineNodes    int       `json:"onlineNodes"`
    AverageLatency float64   `json:"averageLatency"`
    AverageCPU     float64   `json:"averageCpu"`
    AverageMemory  float64   `json:"averageMemory"`
    Errors         int       `json:"errors"`
    LastUpdated    time.Time `json:"lastUpdated"`
}
```

## 数据采集

### 节点统计采集

```go
func (m *Monitor) collectNodeStats() {
    nodes := m.nodeMgr.GetOnlineNodes()
    if len(nodes) == 0 {
        return
    }

    var totalCPU, totalMemory, totalTasks float64
    for _, node := range nodes {
        totalCPU += node.Stats.CPUUsage
        totalMemory += node.Stats.MemoryUsage
        totalTasks += float64(node.Stats.CurrentTasks)
    }

    m.statsMut.Lock()
    defer m.statsMut.Unlock()

    m.stats.TotalNodes = len(nodes)
    m.stats.OnlineNodes = len(nodes)
    m.stats.AverageCPU = totalCPU / float64(len(nodes))
    m.stats.AverageMemory = totalMemory / float64(len(nodes))

    m.stats.LastUpdated = time.Now()
}
```

### 流统计采集

```go
func (m *Monitor) collectStreamStats() {
    streams, err := m.streamMgr.ListStreams(context.Background(), models.StreamFilters{Status: "transcoding"})
    if err != nil {
        log.Error().Err(err).Msg("Failed to collect stream stats")
        return
    }

    activeCount := len(streams)
    var totalLatency float64

    for _, stream := range streams {
        if stream.Stats.Latency > 0 {
            totalLatency += stream.Stats.Latency
        }
    }

    if activeCount > 0 {
        totalLatency = totalLatency / float64(activeCount)
    }

    m.statsMut.Lock()
    defer m.statsMut.Unlock()

    m.stats.ActiveStreams = activeCount
    m.stats.AverageLatency = totalLatency
    m.stats.LastUpdated = time.Now()
}
```

## 告警检测

### 阈值检测

```go
func (m *Monitor) checkThresholds() {
    m.statsMut.RLock()
    defer m.statsMut.RUnlock()

    // CPU 告警
    if m.stats.AverageCPU > m.cfg.Monitor.CPUThreshold {
        m.sendAlert(&models.Alert{
            Type:     "cpu_high",
            Severity: "warning",
            Message:  "Average CPU usage exceeds threshold",
            Context: map[string]interface{}{
                "threshold": m.cfg.Monitor.CPUThreshold,
                "value":     m.stats.AverageCPU,
            },
        })
    }

    // 延迟告警
    if m.stats.AverageLatency > m.cfg.Monitor.LatencyThreshold {
        m.sendAlert(&models.Alert{
            Type:     "latency_high",
            Severity: "warning",
            Message: "Average transcoding latency exceeds threshold",
            Context: map[string]interface{}{
                "threshold": m.cfg.Monitor.LatencyThreshold,
                "value":     m.stats.AverageLatency,
            },
        })
    }
}
```

### 节点离线检测

```go
func (m *Monitor) checkNodeOffline() {
    nodes := m.nodeMgr.GetOnlineNodes()
    totalNodes := m.nodeMgr.GetTotalNodes()

    if totalNodes > len(nodes) {
        offlineCount := totalNodes - len(nodes)

        m.sendAlert(&models.Alert{
            Type:     "node_offline",
            Severity: "critical",
            Message: fmt.Sprintf("%d nodes offline", offlineCount),
            Context: map[string]interface{}{
                "offlineNodes": offlineCount,
                "totalNodes":   totalNodes,
            },
        })
    }
}
```

### 延迟异常检测

```go
func (m *Monitor) checkLatencyAnomaly() {
    streams, err := m.streamMgr.ListStreams(context.Background(), models.StreamFilters{Status: "transcoding"})
    if err != nil {
        return
    }

    for _, stream := range streams {
        if stream.Stats.Latency > 5.0 {
            m.sendAlert(&models.Alert{
                Type:     "latency_critical",
                Severity: "critical",
                Message: fmt.Sprintf("Stream %s latency %.2fs exceeds critical threshold", stream.ID, stream.Stats.Latency),
                StreamID: stream.ID,
                NodeID:    stream.AssignedNodeID,
            })
        }
    }
}
```

## 告警发送

### 告警生成

```go
func (m *Monitor) sendAlert(alert *models.Alert) {
    alert.ID = uuid.New().String()
    alert.CreatedAt = time.Now()

    log.Warn().
        Str("type", alert.Type).
        Str("severity", alert.Severity).
        Msg(alert.Message)

    // 1. 记录到数据库
    // 2. 推送到 WebSocket 订阅者
    // 3. 发送邮件通知（可选）
    // 4. 调用 Webhook（可选）
}
```

### WebSocket 推送

```go
func (m *Monitor) notifyEvent(event *models.MonitorEvent) {
    m.subsMut.RLock()
    defer m.subsMut.RUnlock()

    for ch := range m.subs {
        select {
        case ch <- event:
        default:
            log.Warn().Msg("Monitor event channel full, dropping event")
        }
    }
}
```

## 配置参数

```yaml
monitor:
  cpu_threshold: 80
  latency_threshold: 2.0
  memory_threshold: 90
  stats_interval: 5s
  history_size: 360

notification:
  email_enabled: true
  webhook_enabled: false
  email_smtp_server: "smtp.example.com"
  email_smtp_port: 587
  email_smtp_username: "noreply@example.com"
  email_smtp_password: "<password>"
  email_from_address: "noreply@example.com"
  email_to_addresses: ["admin@example.com"]
  webhook_url: "https://example.com/webhook"
  webhook_secret: "<webhook_secret>"
```

## 启动监控

```go
func (m *Monitor) Start() {
    go m.collectStats()
    go m.checkThresholds()
    log.Info().Msg("Monitor started")
}
```

### 统计采集循环

```go
func (m *Monitor) collectStats() {
    ticker := time.NewTicker(m.cfg.Monitor.StatsInterval)
    defer ticker.Stop()

    for {
        select {
        case <-ticker.C:
            m.collectNodeStats()
            m.collectStreamStats()
            m.checkThresholds()
            m.checkNodeOffline()

            // 推送统计更新
            m.notifyEvent(&models.MonitorEvent{
                Type:   "stats.updated",
                Stats: m.getStats(),
            })
        case <-m.stopCh:
            return
        case <-m.ctx.Done():
            return
        }
    }
}
```

### 停止监控

```go
func (m *Monitor) Stop() {
    close(m.stopCh)
    log.Info().Msg("Monitor stopped")
}
```

## 数据存储

### Redis 存储

```go
// 保存实时统计到 Redis
func (m *Monitor) saveStatsToRedis() {
    key := "monitor:stats:system"
    data, _ := json.Marshal(m.stats)
    m.redis.Set(context.Background(), key, data, 10*time.Minute)
}

// 保存告警历史
func (m *Monitor) saveAlertToRedis(alert *models.Alert) {
    key := fmt.Sprintf("monitor:alert:%s", alert.ID)
    data, _ := json.Marshal(alert)
    m.redis.Set(context.Background(), key, data, 24*time.Hour)
}
```

### 数据库存储

```sql
CREATE TABLE alerts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    type VARCHAR(50) NOT NULL,
    severity VARCHAR(20) NOT NULL,
    stream_id VARCHAR(64) REFERENCES streams(id),
    node_id VARCHAR(64) REFERENCES nodes(id),
    message TEXT NOT NULL,
    context JSONB,
    acknowledged BOOLEAN DEFAULT FALSE,
    acknowledged_at TIMESTAMP WITH TIME ZONE,
    acknowledged_by UUID REFERENCES users(id),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
```

## 告警管理

### 告警确认

```go
POST /api/v1/alerts/:id/acknowledge
```

### 告警历史查询

```go
func (m *Monitor) ListAlerts(ctx context.Context, filters AlertFilters) ([]*models.Alert, error) {
    var alerts []*models.Alert
    query := m.db.Model(&models.Alert{})

    if filters.Type != "" {
        query = query.Where("type = ?", filters.Type)
    }
    if filters.Severity != "" {
        query = query.Where("severity = ?", filters.Severity)
    }
    if !filters.Acknowledged {
        query = query.Where("acknowledged = ?", false)
    }

    if err := query.Order("created_at DESC").Limit(filters.Limit).Find(&alerts).Error; err != nil {
        return nil, err
    }

    return alerts, nil
}
```

## 统计查询

### 系统统计

```go
func (m *Monitor) GetSystemStats(ctx context.Context) (*SystemStats, error) {
    m.statsMut.RLock()
    defer m.statsMut.RUnlock()

    // 从 Redis 获取最新统计
    // ...

    return m.stats, nil
}
```

### 历史趋势

```go
func (m *Monitor) GetHistoryStats(ctx context.Context, timeRange string) (*HistoryStats, error) {
    // 从数据库查询历史数据
    // 返回指定时间范围的统计趋势
    return &HistoryStats{}, nil
}
```

## 扩展点

### Prometheus 指标

```go
import (
    "github.com/prometheus/client_golang/prometheus"
)

var (
    activeStreamsGauge = promauto.NewGauge(prometheus.GaugeOpts{
        Name: "transcoding_active_streams",
        Help: "Number of active transcoding streams",
    })

    averageLatencyHistogram = promauto.NewHistogram(prometheus.HistogramOpts{
        Name: "transcoding_latency_seconds",
        Help: "Transcoding latency distribution",
    })
)

func (m *Monitor) recordMetrics() {
    activeStreamsGauge.Set(float64(m.stats.ActiveStreams))
    // ...
}
```

### Grafana 集成

支持导出 Prometheus 格式的指标供 Grafana 可视化。

### 自定义告警规则

支持用户自定义告警规则：

```go
type AlertRule struct {
    ID       string   `json:"id"`
    Name     string   `json:"name"`
    Type     string   `json:"type"`
    Metric   string   `json:"metric"`
    Operator string   `json:"operator"`
    Value    float64  `json:"value"`
    Severity string   `json:"severity"`
    Enabled  bool     `json:"enabled"`
}

type AlertRuleType string

const (
    AlertRuleGreaterThan AlertRuleType = ">"
    AlertRuleLessThan    AlertRuleType = "<"
    AlertRuleEquals      AlertRuleType = "=="
    AlertRuleDuration   AlertRuleType = "duration"
)
```
