package task

import (
	"context"
	"sync"
	"time"

	"github.com/monkeycode-ai/video-transcoding-system/internal/common/config"
	"github.com/monkeycode-ai/video-transcoding-system/internal/common/rabbitmq"
	amqp "github.com/streadway/amqp"
	"github.com/rs/zerolog/log"
)

type NodeManager struct {
	ctx         context.Context
	cfg         *config.WorkerConfig
	mq          *rabbitmq.Client
	taskExecutor *TaskExecutor
	stopCh      chan struct{}
}

func NewNodeManager(ctx context.Context, cfg *config.WorkerConfig, taskExecutor *TaskExecutor) *NodeManager {
	mq, err := rabbitmq.NewClient(cfg.RabbitMQ)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to create RabbitMQ client")
	}

	return &NodeManager{
		ctx:         ctx,
		cfg:         cfg,
		mq:          mq,
		taskExecutor: taskExecutor,
		stopCh:      make(chan struct{}),
	}
}

func (nm *NodeManager) Register() error {
	payload := map[string]string{
		"hostname": nm.cfg.Node.Hostname,
		"ip":       nm.cfg.Node.IP,
		"cpuCores": fmt.Sprintf("%d", nm.cfg.Node.CPUCores),
		"memoryGB": fmt.Sprintf("%d", nm.cfg.Node.MemoryGB),
		"maxConcurrentTasks": fmt.Sprintf("%d", nm.cfg.Node.MaxConcurrentTasks),
	}

	event := map[string]interface{}{
		"type":      "node.register",
		"nodeId":    nm.cfg.Node.ID,
		"payload":   payload,
		"timestamp": time.Now().Format(time.RFC3339),
	}

	return nm.mq.PublishNodeEvent(event)
}

func (nm *NodeManager) Start() {
	go nm.runHeartbeat()
	go nm.listenForTasks()
	log.Info().Msg("Node manager started")
}

func (nm *NodeManager) Stop() {
	close(nm.stopCh)
	nm.mq.Close()
	log.Info().Msg("Node manager stopped")
}

func (nm *NodeManager) runHeartbeat() {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			nm.sendHeartbeat()
		case <-nm.stopCh:
			return
		case <-nm.ctx.Done():
			return
		}
	}
}

func (nm *NodeManager) sendHeartbeat() {
	activeTasks := nm.taskExecutor.GetActiveTasks()

	cpuUsage, memUsage := nm.getSystemStats()

	payload := map[string]string{
		"cpuUsage":      fmt.Sprintf("%.2f", cpuUsage),
		"memoryUsage":   fmt.Sprintf("%.2f", memUsage),
		"currentTasks":  fmt.Sprintf("%d", len(activeTasks)),
	}

	event := map[string]interface{}{
		"type":      "node.heartbeat",
		"nodeId":    nm.cfg.Node.ID,
		"payload":   payload,
		"timestamp": time.Now().Format(time.RFC3339),
	}

	if err := nm.mq.PublishNodeEvent(event); err != nil {
		log.Error().Err(err).Msg("Failed to send heartbeat")
	}
}

func (nm *NodeManager) listenForTasks() {
	queueName := "worker." + nm.cfg.Node.ID + ".tasks"
	subCh, err := nm.mq.Subscribe(queueName, queueName)
	if err != nil {
		log.Error().Err(err).Msg("Failed to subscribe to task queue")
		return
	}

	for {
		select {
		case msg := <-subCh:
			nm.handleTaskMessage(msg)
		case <-nm.stopCh:
			return
		case <-nm.ctx.Done():
			return
		}
	}
}

func (nm *NodeManager) handleTaskMessage(msg amqp.Delivery) {
	defer msg.Ack(false)

	var taskMsg TaskMessage
	if err := msg.Unmarshal(&taskMsg); err != nil {
		log.Error().Err(err).Msg("Failed to unmarshal task message")
		return
	}

	log.Info().
		Str("type", taskMsg.Type).
		Str("taskId", taskMsg.TaskID).
		Msg("Received task message")

	switch taskMsg.Type {
	case "task.assign":
		nm.handleTaskAssign(&taskMsg)
	case "task.stop":
		nm.handleTaskStop(&taskMsg)
	}
}

func (nm *NodeManager) handleTaskAssign(msg *TaskMessage) {
	profiles := make([]ProfileInfo, len(msg.OutputProfiles))
	for i, p := range msg.OutputProfiles {
		profiles[i] = ProfileInfo{
			Name:   p.Name,
			Params: p.Params,
		}
	}

	if err := nm.taskExecutor.ExecuteTask(msg.TaskID, msg.StreamID, msg.InputURL, profiles); err != nil {
		log.Error().Err(err).
			Str("taskId", msg.TaskID).
			Msg("Failed to execute task")
	}
}

func (nm *NodeManager) handleTaskStop(msg *TaskMessage) {
	if err := nm.taskExecutor.StopTask(msg.TaskID); err != nil {
		log.Error().Err(err).
			Str("taskId", msg.TaskID).
			Msg("Failed to stop task")
	}
}

func (nm *NodeManager) getSystemStats() (cpu, memory float64) {
	return 45.0, 60.0
}

type TaskMessage struct {
	Type           string          `json:"type"`
	TaskID         string          `json:"taskId"`
	StreamID       string          `json:"streamId"`
	InputURL       string          `json:"inputUrl"`
	OutputProfiles []ProfileInfoMsg `json:"outputProfiles"`
}

type ProfileInfoMsg struct {
	Name   string                `json:"name"`
	Params OutputProfileParams    `json:"params"`
}

type OutputProfileParams struct {
	Video VideoParams `json:"video"`
	Audio AudioParams `json:"audio"`
}

type VideoParams struct {
	Encoder string `json:"encoder"`
	Width   int    `json:"width"`
	Height  int    `json:"height"`
	Bitrate string `json:"bitrate"`
	FPS     int    `json:"fps"`
	Preset  string `json:"preset"`
}

type AudioParams struct {
	Encoder    string `json:"encoder"`
	Bitrate    string `json:"bitrate"`
	SampleRate int    `json:"sampleRate"`
	Channels   int    `json:"channels"`
}
