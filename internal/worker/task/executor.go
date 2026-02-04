package task

import (
	"context"
	"fmt"
	"os/exec"
	"sync"

	"github.com/google/uuid"
	"github.com/monkeycode-ai/video-transcoding-system/internal/common/config"
	"github.com/monkeycode-ai/video-transcoding-system/internal/worker/parser"
	"github.com/monkeycode-ai/video-transcoding-system/internal/worker/reporter"
	"github.com/rs/zerolog/log"
)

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

type ProfileInfo struct {
	Name   string
	Params OutputProfileParams
}

type TaskStats struct {
	FPS          float64
	Bitrate      string
	DroppedFrames int
	EncodedFrames int
	Latency      float64
}

func NewTaskExecutor(ctx context.Context, cfg *config.WorkerConfig, parser *parser.FFmpegParser, reporter *reporter.StatusReporter) *TaskExecutor {
	return &TaskExecutor{
		ctx:      ctx,
		cfg:      cfg,
		parser:   parser,
		reporter: reporter,
		tasks:    make(map[string]*TranscodingTask),
		stopCh:   make(chan struct{}),
	}
}

func (te *TaskExecutor) Start() {
	log.Info().Msg("Task executor started")
}

func (te *TaskExecutor) Stop() {
	close(te.stopCh)

	te.tasksMut.Lock()
	defer te.tasksMut.Unlock()

	for _, task := range te.tasks {
		te.stopTask(task)
	}
}

func (te *TaskExecutor) ExecuteTask(taskID, streamID, inputURL string, profiles []ProfileInfo) error {
	task := &TranscodingTask{
		ID:       taskID,
		StreamID: streamID,
		InputURL: inputURL,
		Profiles: profiles,
		Status:   "pending",
		Stats:    &TaskStats{},
	}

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

func (te *TaskExecutor) stopTask(task *TranscodingTask) {
	log.Info().Str("taskId", task.ID).Msg("Stopping transcoding task")

	if task.CancelFunc != nil {
		task.CancelFunc()
	}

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

func (te *TaskExecutor) GetTask(taskID string) (*TranscodingTask, error) {
	te.tasksMut.RLock()
	defer te.tasksMut.RUnlock()

	task, exists := te.tasks[taskID]
	if !exists {
		return nil, ErrTaskNotFound
	}

	return task, nil
}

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

var ErrTaskNotFound = errors.New("task not found")
