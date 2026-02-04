package nodemgr

import (
	"context"
	"sync"
	"time"

	"github.com/monkeycode-ai/video-transcoding-system/internal/common/config"
	"github.com/monkeycode-ai/video-transcoding-system/internal/common/models"
	"github.com/monkeycode-ai/video-transcoding-system/internal/common/rabbitmq"
	"github.com/rs/zerolog/log"
	amqp "github.com/streadway/amqp"
)

type NodeManager struct {
	ctx        context.Context
	cfg        *config.ManagerConfig
	mq         *rabbitmq.Client
	nodes      map[string]*Node
	nodesMutex sync.RWMutex
	stopCh     chan struct{}
	subCh      <-chan amqp.Delivery
}

type Node struct {
	*models.Node
}

func NewNodeManager(ctx context.Context, cfg *config.ManagerConfig) (*NodeManager, error) {
	mq, err := rabbitmq.NewClient(cfg.RabbitMQ)
	if err != nil {
		return nil, err
	}

	nm := &NodeManager{
		ctx:   ctx,
		cfg:   cfg,
		mq:    mq,
		nodes: make(map[string]*Node),
		stopCh: make(chan struct{}),
	}

	subCh, err := nm.mq.Subscribe(cfg.RabbitMQ.NodeEventsQueue, cfg.RabbitMQ.NodeEventsQueue)
	if err != nil {
		return nil, err
	}
	nm.subCh = subCh

	go nm.runHealthChecker()

	return nm, nil
}

func (nm *NodeManager) Start() {
	go nm.processMessages()
	log.Info().Msg("Node manager started")
}

func (nm *NodeManager) Stop() {
	close(nm.stopCh)
	nm.mq.Close()
	log.Info().Msg("Node manager stopped")
}

func (nm *NodeManager) processMessages() {
	for {
		select {
		case msg := <-nm.subCh:
			nm.handleNodeMessage(msg)
		case <-nm.stopCh:
			return
		case <-nm.ctx.Done():
			return
		}
	}
}

func (nm *NodeManager) handleNodeMessage(msg amqp.Delivery) {
	defer msg.Ack(false)

	var event models.NodeEvent
	if err := msg.Unmarshal(&event); err != nil {
		log.Error().Err(err).Msg("Failed to unmarshal node event")
		return
	}

	switch event.Type {
	case "node.register":
		nm.handleNodeRegister(&event)
	case "node.heartbeat":
		nm.handleNodeHeartbeat(&event)
	case "node.status":
		nm.handleNodeStatus(&event)
	}
}

func (nm *NodeManager) handleNodeRegister(event *models.NodeEvent) {
	nm.nodesMutex.Lock()
	defer nm.nodesMutex.Unlock()

	node := &Node{
		Node: &models.Node{
			ID:       event.NodeID,
			Hostname: event.Payload["hostname"],
			IP:       event.Payload["ip"],
			Status:   "online",
			LastHeartbeat: time.Now(),
		},
	}

	nm.nodes[node.ID] = node

	log.Info().
		Str("nodeId", node.ID).
		Str("hostname", node.Hostname).
		Msg("Node registered")
}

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
		Msg("Node heartbeat updated")
}

func (nm *NodeManager) handleNodeStatus(event *models.NodeEvent) {
	log.Info().
		Str("nodeId", event.NodeID).
		Str("status", event.Payload["status"]).
		Msg("Node status update")
}

func (nm *NodeManager) runHealthChecker() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			nm.checkNodeHealth()
		case <-nm.stopCh:
			return
		case <-nm.ctx.Done():
			return
		}
	}
}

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

func (nm *NodeManager) handleNodeOffline(node *Node) {
	tasks := nm.GetNodeTasks(node.ID)
	for _, task := range tasks {
		nm.ReassignTask(task.ID)
	}
}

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

func (nm *NodeManager) CanAcceptTask(nodeID string) bool {
	nm.nodesMutex.RLock()
	defer nm.nodesMutex.RUnlock()

	node, exists := nm.nodes[nodeID]
	if !exists || node.Status != "online" {
		return false
	}

	return node.Stats.CurrentTasks < node.Capabilities.MaxConcurrentTasks &&
		node.Stats.CPUUsage < float64(nm.cfg.NodeManager.CPUThreshold)
}

func (nm *NodeManager) AssignTask(nodeID string, task interface{}) error {
	return nm.mq.PublishTask(nodeID, task)
}

func (nm *NodeManager) GetNodeTasks(nodeID string) []*models.Task {
	return nil
}

func (nm *NodeManager) ReassignTask(taskID string) {
	log.Info().Str("taskId", taskID).Msg("Reassigning task")
}

func parseFloat(s string) float64 {
	var f float64
	fmt.Sscanf(s, "%f", &f)
	return f
}

func parseInt(s string) int {
	var i int
	fmt.Sscanf(s, "%d", &i)
	return i
}
