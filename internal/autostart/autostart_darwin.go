//go:build darwin

package autostart

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type darwinManager struct {
	homeFn func() (string, error)
	exeFn  func() (string, error)
	label  string
}

func newPlatformManager() Manager {
	return &darwinManager{
		homeFn: os.UserHomeDir,
		exeFn:  os.Executable,
		label:  MacLabel,
	}
}

func (m *darwinManager) Supported() bool { return true }

func (m *darwinManager) plistPath() (string, error) {
	home, err := m.homeFn()
	if err != nil || strings.TrimSpace(home) == "" {
		return "", fmt.Errorf("无法定位用户主目录: %w", err)
	}
	return filepath.Join(home, "Library", "LaunchAgents", m.label+".plist"), nil
}

func (m *darwinManager) IsEnabled() (bool, error) {
	p, err := m.plistPath()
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

func (m *darwinManager) Set(enabled bool) error {
	exe, err := resolveExecutable(m.exeFn)
	if err != nil {
		return err
	}
	if IsTestOrGoRunBinary(exe) {
		return ErrEphemeralBinary
	}
	p, err := m.plistPath()
	if err != nil {
		return err
	}
	if !enabled {
		if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("移除 macOS 开机启动项失败: %w", err)
		}
		return nil
	}
	if IsEphemeralExecutable(exe) {
		return ErrEphemeralBinary
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return fmt.Errorf("创建 LaunchAgents 目录失败: %w", err)
	}
	if err := os.WriteFile(p, []byte(RenderLaunchAgentPlist(m.label, exe)), 0o644); err != nil {
		return fmt.Errorf("写入 macOS 开机启动项失败: %w", err)
	}
	return nil
}

func (m *darwinManager) SyncOnStartup(enabled bool) error {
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
	p, err := m.plistPath()
	if err != nil {
		return err
	}
	want := RenderLaunchAgentPlist(m.label, exe)
	if existing, err := os.ReadFile(p); err == nil && string(existing) == want {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return fmt.Errorf("创建 LaunchAgents 目录失败: %w", err)
	}
	if err := os.WriteFile(p, []byte(want), 0o644); err != nil {
		return fmt.Errorf("启动期同步 macOS 开机启动项失败: %w", err)
	}
	return nil
}
