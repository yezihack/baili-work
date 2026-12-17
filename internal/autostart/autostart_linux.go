//go:build linux

package autostart

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type linuxManager struct {
	configDirFn func() (string, error)
	exeFn       func() (string, error)
	fileName    string
}

func newPlatformManager() Manager {
	return &linuxManager{
		configDirFn: os.UserConfigDir,
		exeFn:       os.Executable,
		fileName:    LinuxDesktopName,
	}
}

func (m *linuxManager) Supported() bool { return true }

func (m *linuxManager) desktopPath() (string, error) {
	dir, err := m.configDirFn()
	if err != nil || strings.TrimSpace(dir) == "" {
		return "", fmt.Errorf("无法定位用户配置目录: %w", err)
	}
	return filepath.Join(dir, "autostart", m.fileName), nil
}

func (m *linuxManager) IsEnabled() (bool, error) {
	p, err := m.desktopPath()
	if err != nil {
		return false, err
	}
	_, err = os.Stat(p)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (m *linuxManager) Set(enabled bool) error {
	exe, err := resolveExecutable(m.exeFn)
	if err != nil {
		return err
	}
	if IsTestOrGoRunBinary(exe) {
		return ErrEphemeralBinary
	}
	p, err := m.desktopPath()
	if err != nil {
		return err
	}
	if !enabled {
		if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("移除 Linux 开机启动项失败: %w", err)
		}
		return nil
	}
	if IsEphemeralExecutable(exe) {
		return ErrEphemeralBinary
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return fmt.Errorf("创建 autostart 目录失败: %w", err)
	}
	if err := os.WriteFile(p, []byte(RenderLinuxDesktopEntry(DisplayName, exe)), 0o644); err != nil {
		return fmt.Errorf("写入 Linux 开机启动项失败: %w", err)
	}
	return nil
}

func (m *linuxManager) SyncOnStartup(enabled bool) error {
	if !enabled {
		return nil
	}
	exe, err := resolveExecutable(m.exeFn)
	if err != nil {
		return err
	}
	if IsEphemeralExecutable(exe) {
		return ErrEphemeralBinary
	}
	p, err := m.desktopPath()
	if err != nil {
		return err
	}
	want := RenderLinuxDesktopEntry(DisplayName, exe)
	if existing, err := os.ReadFile(p); err == nil && string(existing) == want {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return fmt.Errorf("创建 autostart 目录失败: %w", err)
	}
	if err := os.WriteFile(p, []byte(want), 0o644); err != nil {
		return fmt.Errorf("启动期同步 Linux 开机启动项失败: %w", err)
	}
	return nil
}
