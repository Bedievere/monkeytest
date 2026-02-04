package reporter

import (
	"context"
	"sync"
	"time"

	"github.com/monkeycode-ai/video-transcoding-system/internal/common/config"
	"github.com/monkeycode-ai/video-transcoding-system/internal/common/rabbitmq"
	"github.com/rs/zerolog/log"
)

type StatusReporter struct {
	ctx         context.Context
	cfg         *config.WorkerConfig
	mq          *rabbitmq.Client
	stopCh      chan struct{}
	tickers     map[string]*time.Ticker
	tickersMut  sync.Mutex
}

func NewStatusReporter(ctx context.Context, cfg *config.WorkerConfig) *StatusReporter {
	mq, err := rabbitmq.NewClient(cfg.RabbitMQ)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to create RabbitMQ client for reporter")
	}

	return &StatusReporter{
		ctx:     ctx,
		cfg:     cfg,
		mq:      mq,
		stopCh:  make(chan struct{}),
		tickers: make(map[string]*time.Ticker),
	}
}

func (sr *StatusReporter) Start(taskID string) {
	sr.tickersMut.Lock()
	defer sr.tickersMut.Unlock()

	if _, exists := sr.tickers[taskID]; exists {
		return
	}

	ticker := time.NewTicker(5 * time.Second)
	sr.tickers[taskID] = ticker

	go sr.runReporter(taskID, ticker)

	log.Debug().Str("taskId", taskID).Msg("Started status reporter")
}

func (sr *StatusReporter) Stop(taskID string) {
	sr.tickersMut.Lock()
	defer sr.tickersMut.Unlock()

	ticker, exists := sr.tickers[taskID]
	if !exists {
		return
	}

	ticker.Stop()
	delete(sr.tickers, taskID)

	log.Debug().Str("taskId", taskID).Msg("Stopped status reporter")
}

func (sr *StatusReporter) StopAll() {
	sr.tickersMut.Lock()
	defer sr.tickersMut.Unlock()

	for taskID, ticker := range sr.tickers {
		ticker.Stop()
		delete(sr.tickers, taskID)
	}
}

func (sr *StatusReporter) runReporter(taskID string, ticker *time.Ticker) {
	for {
		select {
		case <-ticker.C:
			log.Debug().Str("taskId", taskID).Msg("Reporting status tick")
		case <-sr.stopCh:
			return
		case <-sr.ctx.Done():
			return
		}
	}
}

func (sr *StatusReporter) ReportStatus(taskID, streamID, status string, stats *task.TaskStats, errorMsg string) error {
	msg := map[string]interface{}{
		"type":      "task.status",
		"taskId":    taskID,
		"streamId":  streamID,
		"nodeId":    sr.cfg.Node.ID,
		"timestamp": time.Now().Format(time.RFC3339),
		"status": map[string]interface{}{
			"state": status,
			"stats": map[string]interface{}{
				"fps":           stats.FPS,
				"bitrate":       stats.Bitrate,
				"droppedFrames": stats.DroppedFrames,
				"encodedFrames": stats.EncodedFrames,
				"latency":       stats.Latency,
			},
		},
	}

	if errorMsg != "" {
		msg["status"].(map[string]interface{})["error"] = errorMsg
	}

	if err := sr.mq.PublishTaskStatus(msg); err != nil {
		log.Error().Err(err).
			Str("taskId", taskID).
			Msg("Failed to report status")
		return err
	}

	return nil
}
