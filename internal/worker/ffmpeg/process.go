package ffmpeg

import (
	"context"
	"os/exec"
	"time"
)

type ProcessManager struct {
	ctx    context.Context
	stopCh chan struct{}
}

func NewProcessManager(ctx context.Context) *ProcessManager {
	return &ProcessManager{
		ctx:    ctx,
		stopCh: make(chan struct{}),
	}
}

func (pm *ProcessManager) Start(cmd *exec.Cmd) (int, error) {
	if err := cmd.Start(); err != nil {
		return 0, err
	}
	return cmd.Process.Pid, nil
}

func (pm *ProcessManager) Stop(pid int) error {
	process, err := os.FindProcess(pid)
	if err != nil {
		return err
	}

	return process.Kill()
}

func (pm *ProcessManager) Wait(cmd *exec.Cmd) error {
	return cmd.Wait()
}

func (pm *ProcessManager) Stop() {
	close(pm.stopCh)
}
