package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/monkeycode-ai/video-transcoding-system/internal/common/config"
	"github.com/monkeycode-ai/video-transcoding-system/internal/worker/parser"
	"github.com/monkeycode-ai/video-transcoding-system/internal/worker/reporter"
	"github.com/monkeycode-ai/video-transcoding-system/internal/worker/task"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	ctx := context.Background()

	log.Logger = zerolog.New(os.Stdout).With().Timestamp().Logger()

	cfg, err := config.LoadWorkerConfig()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load config")
	}

	log.Info().
		Str("version", cfg.Version).
		Str("nodeId", cfg.NodeID).
		Msg("Starting Video Transcoding System Worker")

	ffmpegParser := parser.NewFFmpegParser()
	ffmpegReporter := reporter.NewStatusReporter(ctx, cfg)
	taskExecutor := task.NewTaskExecutor(ctx, cfg, ffmpegParser, ffmpegReporter)

	nodeManager := task.NewNodeManager(ctx, cfg, taskExecutor)

	if err := nodeManager.Register(); err != nil {
		log.Fatal().Err(err).Msg("Failed to register worker node")
	}

	nodeManager.Start()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	<-sigCh

	log.Info().Msg("Received shutdown signal")

	nodeManager.Stop()

	log.Info().Msg("Worker shutdown complete")
}
