package monitor

import (
	"context"
	"sync"
	"time"

	"github.com/monkeycode-ai/video-transcoding-system/internal/common/config"
	"github.com/monkeycode-ai/video-transcoding-system/internal/common/models"
	"github.com/monkeycode-ai/video-transcoding-system/internal/manager/nodemgr"
	"github.com/monkeycode-ai/video-transcoding-system/internal/manager/streammgr"
	"github.com/rs/zerolog/log"
)

type Monitor struct {
	ctx       context.Context
	cfg       *config.ManagerConfig
	nodeMgr   *nodemgr.NodeManager
	streamMgr *streammgr.StreamManager
	stats     *SystemStats
	statsMut  sync.RWMutex
	subs      map[chan *models.MonitorEvent]struct{}
	subsMut   sync.RWMutex
	stopCh    chan struct{}
}

type SystemStats struct {
	ActiveStreams      int
	TotalNodes         int
	OnlineNodes        int
	AverageLatency     float64
	AverageCPU         float64
	AverageMemory      float64
	Errors             int
	LastUpdated        time.Time
}

func NewMonitor(ctx context.Context, cfg *config.ManagerConfig, nodeMgr *nodemgr.NodeManager, streamMgr *streammgr.StreamManager) *Monitor {
	return &Monitor{
		ctx:       ctx,
		cfg:       cfg,
		nodeMgr:   nodeMgr,
		streamMgr: streamMgr,
		stats:     &SystemStats{},
		subs:      make(map[chan *models.MonitorEvent]struct{}),
		stopCh:    make(chan struct{}),
	}
}

func (m *Monitor) Start() {
	go m.collectStats()
	go m.checkThresholds()
	log.Info().Msg("Monitor started")
}

func (m *Monitor) Stop() {
	close(m.stopCh)

	m.subsMut.Lock()
	defer m.subsMut.Unlock()

	for ch := range m.subs {
		close(ch)
		delete(m.subs, ch)
	}

	log.Info().Msg("Monitor stopped")
}

func (m *Monitor) collectStats() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			m.updateStats()
		case <-m.stopCh:
			return
		case <-m.ctx.Done():
			return
		}
	}
}

func (m *Monitor) updateStats() {
	m.statsMut.Lock()
	defer m.statsMut.Unlock()

	nodes := m.nodeMgr.GetOnlineNodes()

	var totalCPU, totalMemory float64
	for _, node := range nodes {
		totalCPU += node.Stats.CPUUsage
		totalMemory += node.Stats.MemoryUsage
	}

	nodeCount := len(nodes)
	if nodeCount > 0 {
		m.stats.AverageCPU = totalCPU / float64(nodeCount)
		m.stats.AverageMemory = totalMemory / float64(nodeCount)
	}

	m.stats.OnlineNodes = nodeCount
	m.stats.TotalNodes = nodeCount

	streams, _ := m.streamMgr.ListStreams(context.Background(), models.StreamFilters{})
	activeCount := 0
	for _, s := range streams {
		if s.Status == "transcoding" {
			activeCount++
		}
	}
	m.stats.ActiveStreams = activeCount

	m.stats.LastUpdated = time.Now()

	m.notifyEvent(&models.MonitorEvent{
		Type:  "stats.updated",
		Stats: m.getStatsSnapshot(),
	})
}

func (m *Monitor) checkThresholds() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			m.performThresholdChecks()
		case <-m.stopCh:
			return
		case <-m.ctx.Done():
			return
		}
	}
}

func (m *Monitor) performThresholdChecks() {
	m.statsMut.RLock()
	defer m.statsMut.RUnlock()

	if m.stats.AverageCPU > float64(m.cfg.Monitor.CPUThreshold) {
		m.sendAlert("cpu_high", "warning", m.stats)
	}

	if m.stats.AverageCPU > 90 {
		m.sendAlert("cpu_critical", "critical", m.stats)
	}

	if m.stats.AverageLatency > 2.0 {
		m.sendAlert("latency_high", "warning", m.stats)
	}

	if m.stats.AverageLatency > 3.0 {
		m.sendAlert("latency_critical", "critical", m.stats)
	}
}

func (m *Monitor) sendAlert(alertType, severity string, stats *SystemStats) {
	log.Warn().
		Str("type", alertType).
		Str("severity", severity).
		Float64("cpu", stats.AverageCPU).
		Float64("latency", stats.AverageLatency).
		Msg("Threshold exceeded")

	m.notifyEvent(&models.MonitorEvent{
		Type: "alert",
		Alert: &models.Alert{
			Type:     alertType,
			Severity: severity,
			Message:  m.formatAlertMessage(alertType, stats),
		},
	})
}

func (m *Monitor) formatAlertMessage(alertType string, stats *SystemStats) string {
	switch alertType {
	case "cpu_high":
		return "CPU usage exceeds threshold"
	case "cpu_critical":
		return "CPU usage critically high"
	case "latency_high":
		return "Transcoding latency exceeds threshold"
	case "latency_critical":
		return "Transcoding latency critically high"
	default:
		return "Unknown alert"
	}
}

func (m *Monitor) GetStats() *SystemStats {
	m.statsMut.RLock()
	defer m.statsMut.RUnlock()

	return m.getStatsSnapshot()
}

func (m *Monitor) getStatsSnapshot() *SystemStats {
	return &SystemStats{
		ActiveStreams:  m.stats.ActiveStreams,
		TotalNodes:     m.stats.TotalNodes,
		OnlineNodes:    m.stats.OnlineNodes,
		AverageLatency: m.stats.AverageLatency,
		AverageCPU:     m.stats.AverageCPU,
		AverageMemory:  m.stats.AverageMemory,
		Errors:         m.stats.Errors,
		LastUpdated:    m.stats.LastUpdated,
	}
}

func (m *Monitor) Subscribe() chan *models.MonitorEvent {
	ch := make(chan *models.MonitorEvent, 100)

	m.subsMut.Lock()
	defer m.subsMut.Unlock()
	m.subs[ch] = struct{}{}

	return ch
}

func (m *Monitor) Unsubscribe(ch chan *models.MonitorEvent) {
	m.subsMut.Lock()
	defer m.subsMut.Unlock()

	if _, exists := m.subs[ch]; exists {
		close(ch)
		delete(m.subs, ch)
	}
}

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
