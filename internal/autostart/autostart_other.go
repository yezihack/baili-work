//go:build !windows && !darwin && !linux

package autostart

type noopManager struct{}

func newPlatformManager() Manager { return noopManager{} }

func (noopManager) Supported() bool          { return false }
func (noopManager) IsEnabled() (bool, error) { return false, nil }
func (noopManager) Set(bool) error           { return ErrUnsupported }
func (noopManager) SyncOnStartup(bool) error { return nil }
