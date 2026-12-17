//go:build !windows

package health

import (
	"context"
	"runtime"

	"github.com/rs/zerolog"
)

type stubPlatform struct{}

func newDefaultPlatform(_ zerolog.Logger) Platform {
	return &stubPlatform{}
}

func (p *stubPlatform) Capabilities() Capabilities {
	return Capabilities{
		Platform: runtime.GOOS,
	}
}

func (p *stubPlatform) IdleSeconds() int { return 0 }

func (p *stubPlatform) StartSessionMonitor(_ func(bool)) func() {
	return func() {}
}

func (p *stubPlatform) EnterLock(_ LockOverlaySpec) (bool, error) {
	return false, nil
}

func (p *stubPlatform) UpdateLockCountdown(_ string, _ int, _ bool, _ bool) {}

func (p *stubPlatform) ExitLock() {}

func (p *stubPlatform) PauseMedia(_ context.Context, _ string) (bool, error) {
	return false, nil
}

func (p *stubPlatform) PlaySound(_ string, _ string, _ int) error {
	return nil
}
