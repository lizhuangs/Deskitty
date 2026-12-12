package app

import (
	"context"
	"time"
)

func (s *desktopVideo) watchBackground() {
	ctx, cancel := context.WithCancel(context.Background())
	s.stopBackgroundPoll = cancel
	monitor, workspace, uri := s.monitor, s.workspace, s.background.URI
	go func() {
		s.pollSessionLock(ctx)
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.pollSessionLock(ctx)
				current, err := readWorkspaceBackground(monitor, workspace)
				if ctx.Err() != nil {
					return
				}
				if err == nil && !sameBackground(current, uri) {
					s.backgroundChanged.Store(true)
					return
				}
			}
		}
	}()
}

func (s *desktopVideo) backgroundOverridden() bool {
	return s != nil && s.backgroundChanged.Load()
}
