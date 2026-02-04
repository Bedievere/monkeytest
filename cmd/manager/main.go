package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/monkeycode-ai/video-transcoding-system/internal/common/config"
	"github.com/monkeycode-ai/video-transcoding-system/internal/manager/api"
	"github.com/monkeycode-ai/video-transcoding-system/internal/manager/monitor"
	"github.com/monkeycode-ai/video-transcoding-system/internal/manager/nodemgr"
	"github.com/monkeycode-ai/video-transcoding-system/internal/manager/scheduler"
	"github.com/monkeycode-ai/video-transcoding-system/internal/manager/streammgr"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	ctx := context.Background()

	log.Logger = zerolog.New(os.Stdout).With().Timestamp().Logger()

	cfg, err := config.LoadManagerConfig()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load config")
	}

	log.Info().
		Str("version", cfg.Version).
		Msg("Starting Video Transcoding System Manager")

	nodeMgr, err := nodemgr.NewNodeManager(ctx, cfg)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to create node manager")
	}

	streamMgr := streammgr.NewStreamManager(ctx, cfg, nodeMgr)

	sched := scheduler.NewScheduler(ctx, cfg, nodeMgr, streamMgr)

	mon := monitor.NewMonitor(ctx, cfg, nodeMgr, streamMgr)

	apiServer := api.NewServer(ctx, cfg, streamMgr, mon)

	nodeMgr.Start()
	sched.Start()
	streamMgr.Start()
	mon.Start()

	apiErr := make(chan error, 1)
	go func() {
		if err := apiServer.Run(); err != nil {
			apiErr <- err
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	select {
	case <-sigCh:
		log.Info().Msg("Received shutdown signal")
	case err := <-apiErr:
		log.Error().Err(err).Msg("API server error")
	}

	sched.Stop()
	streamMgr.Stop()
	mon.Stop()
	nodeMgr.Stop()
	apiServer.Shutdown()

	log.Info().Msg("Manager shutdown complete")
}
