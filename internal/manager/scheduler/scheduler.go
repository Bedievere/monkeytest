package scheduler

import (
	"context"
	"sync"

	"github.com/monkeycode-ai/video-transcoding-system/internal/common/config"
	"github.com/monkeycode-ai/video-transcoding-system/internal/manager/nodemgr"
	"github.com/monkeycode-ai/video-transcoding-system/internal/manager/streammgr"
	"github.com/rs/zerolog/log"
)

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

func NewScheduler(ctx context.Context, cfg *config.ManagerConfig, nodeMgr *nodemgr.NodeManager, streamMgr *streammgr.StreamManager) *Scheduler {
	return &Scheduler{
		ctx:       ctx,
		cfg:       cfg,
		nodeMgr:   nodeMgr,
		streamMgr: streamMgr,
		taskQueue: make(chan *TaskAssignment, 1000),
		stopCh:    make(chan struct{}),
		workers:   cfg.Scheduler.Workers,
	}
}

func (s *Scheduler) Start() {
	for i := 0; i < s.workers; i++ {
		go s.runWorker()
	}
	log.Info().Int("workers", s.workers).Msg("Scheduler started")
}

func (s *Scheduler) Stop() {
	s.once.Do(func() {
		close(s.stopCh)
	})
}

func (s *Scheduler) AssignTask(task *TaskAssignment) error {
	select {
	case s.taskQueue <- task:
		return nil
	default:
		return ErrTaskQueueFull
	}
}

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

func (s *Scheduler) processTask(task *TaskAssignment) {
	node := s.selectNode()
	if node == nil {
		log.Warn().
			Str("taskID", task.TaskID).
			Msg("No available nodes for task")
		s.streamMgr.UpdateTaskStatus(task.TaskID, "failed", "No available nodes")
		return
	}

	if err := s.nodeMgr.AssignTask(node.ID, task); err != nil {
		log.Error().
			Err(err).
			Str("taskID", task.TaskID).
			Str("nodeID", node.ID).
			Msg("Failed to assign task to node")
		s.streamMgr.UpdateTaskStatus(task.TaskID, "failed", err.Error())
		return
	}

	log.Info().
		Str("taskID", task.TaskID).
		Str("nodeID", node.ID).
		Msg("Task assigned to node")
}

func (s *Scheduler) selectNode() *nodemgr.Node {
	nodes := s.nodeMgr.GetOnlineNodes()
	if len(nodes) == 0 {
		return nil
	}

	var bestNode *nodemgr.Node
	bestScore := float64(1.0)

	for _, node := range nodes {
		if !s.nodeMgr.CanAcceptTask(node.ID) {
			continue
		}

		score := s.calculateNodeScore(node)
		if score < bestScore {
			bestScore = score
			bestNode = node
		}
	}

	return bestNode
}

func (s *Scheduler) calculateNodeScore(node *nodemgr.Node) float64 {
	stats := node.Stats
	return stats.CPUUsage*0.4 + stats.MemoryUsage*0.3 +
		float64(stats.CurrentTasks)/float64(node.Capabilities.MaxConcurrentTasks)*0.3
}

var ErrTaskQueueFull = errors.New("task queue is full")
