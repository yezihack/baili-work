//go:build windows

package autostart

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
)

const (
	winRunKeyPath      = `Software\Microsoft\Windows\CurrentVersion\Run`
	winApprovedKeyPath = `Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run`
)

// regBackend 抽象 Windows 注册表读写，便于单测注入内存替身而不触碰宿主注册表。
type regBackend interface {
	GetString(keyPath, name string) (string, bool, error)
	SetString(keyPath, name, value string) error
	DeleteValue(keyPath, name string) error
}

type windowsRegBackend struct{}

func (windowsRegBackend) GetString(keyPath, name string) (string, bool, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, keyPath, registry.QUERY_VALUE)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return "", false, nil
		}
		return "", false, err
	}
	defer func() { _ = k.Close() }()

	val, _, err := k.GetStringValue(name)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return "", false, nil
		}
		return "", false, err
	}
	return val, true, nil
}

func (windowsRegBackend) SetString(keyPath, name, value string) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, keyPath, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer func() { _ = k.Close() }()
	return k.SetStringValue(name, value)
}

func (windowsRegBackend) DeleteValue(keyPath, name string) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, keyPath, registry.SET_VALUE)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		return err
	}
	defer func() { _ = k.Close() }()

	if err := k.DeleteValue(name); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return err
	}
	return nil
}

type windowsManager struct {
	reg       regBackend
	exeFn     func() (string, error)
	runKey    string
	appKey    string
	valueName string
}

func newPlatformManager() Manager {
	return &windowsManager{
		reg:       windowsRegBackend{},
		exeFn:     os.Executable,
		runKey:    winRunKeyPath,
		appKey:    winApprovedKeyPath,
		valueName: ValueName,
	}
}

func (m *windowsManager) Supported() bool { return true }

func (m *windowsManager) IsEnabled() (bool, error) {
	val, ok, err := m.reg.GetString(m.runKey, m.valueName)
	if err != nil {
		return false, fmt.Errorf("读取 Windows 开机启动注册表失败: %w", err)
	}
	return ok && strings.TrimSpace(val) != "", nil
}

func (m *windowsManager) Set(enabled bool) error {
	exe, err := resolveExecutable(m.exeFn)
	if err != nil {
		return err
	}
	if IsTestOrGoRunBinary(exe) {
		return ErrEphemeralBinary
	}
	if !enabled {
		if err := m.reg.DeleteValue(m.runKey, m.valueName); err != nil {
			return fmt.Errorf("移除 Windows 开机启动项失败: %w", err)
		}
		// 同步清理任务管理器 StartupApproved 残留记录（失败不阻断）。
		_ = m.reg.DeleteValue(m.appKey, m.valueName)
		return nil
	}
	if IsEphemeralExecutable(exe) {
		return ErrEphemeralBinary
	}
	if err := m.reg.SetString(m.runKey, m.valueName, FormatWindowsCommand(exe)); err != nil {
		return fmt.Errorf("写入 Windows 开机启动项失败: %w", err)
	}
	// 用户显式重新开启时，清除任务管理器曾经写入的禁用覆盖项，确保下次开机真正生效。
	_ = m.reg.DeleteValue(m.appKey, m.valueName)
	return nil
}

func (m *windowsManager) SyncOnStartup(enabled bool) error {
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
	cur, ok, err := m.reg.GetString(m.runKey, m.valueName)
	if err == nil && ok && strings.EqualFold(ParseWindowsCommand(cur), filepath.Clean(exe)) {
		// 路径完全一致时不再重复写注册表，也不触碰 StartupApproved（尊重用户在任务管理器的手动禁用）。
		return nil
	}
	if err := m.reg.SetString(m.runKey, m.valueName, FormatWindowsCommand(exe)); err != nil {
		return fmt.Errorf("启动期同步 Windows 开机启动项失败: %w", err)
	}
	return nil
}
