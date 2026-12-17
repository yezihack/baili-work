//go:build windows

package autostart

import (
	"errors"
	"path/filepath"
	"testing"
)

type fakeReg struct {
	values      map[string]map[string]string
	setCalls    int
	deleteCalls int
	setErr      error
}

func newFakeReg() *fakeReg {
	return &fakeReg{values: map[string]map[string]string{}}
}

func (f *fakeReg) GetString(keyPath, name string) (string, bool, error) {
	if m, ok := f.values[keyPath]; ok {
		v, exists := m[name]
		return v, exists, nil
	}
	return "", false, nil
}

func (f *fakeReg) SetString(keyPath, name, value string) error {
	f.setCalls++
	if f.setErr != nil {
		return f.setErr
	}
	if f.values[keyPath] == nil {
		f.values[keyPath] = map[string]string{}
	}
	f.values[keyPath][name] = value
	return nil
}

func (f *fakeReg) DeleteValue(keyPath, name string) error {
	f.deleteCalls++
	if m, ok := f.values[keyPath]; ok {
		delete(m, name)
	}
	return nil
}

func TestWindowsManagerLifecycle(t *testing.T) {
	reg := newFakeReg()
	exe := `C:\Program Files\bailiwork\bailiwork.exe`
	mgr := &windowsManager{
		reg:       reg,
		exeFn:     func() (string, error) { return exe, nil },
		runKey:    winRunKeyPath,
		appKey:    winApprovedKeyPath,
		valueName: ValueName,
	}

	if !mgr.Supported() {
		t.Fatal("Windows 应支持开机启动")
	}
	enabled, err := mgr.IsEnabled()
	if err != nil || enabled {
		t.Fatalf("初始应未登记: enabled=%v err=%v", enabled, err)
	}

	// 启动期默认开启同步：自动写入 Run 注册表
	if err := mgr.SyncOnStartup(true); err != nil {
		t.Fatalf("SyncOnStartup(true) 失败: %v", err)
	}
	if reg.setCalls != 1 {
		t.Fatalf("首次同步应写入 1 次，实际 %d", reg.setCalls)
	}
	if got, ok, _ := reg.GetString(winRunKeyPath, ValueName); !ok || got != FormatWindowsCommand(exe) {
		t.Fatalf("注册表值不符: ok=%v got=%q", ok, got)
	}

	// 模拟用户在任务管理器手动禁用（写 StartupApproved），再次启动不应覆盖或重复写注册表
	reg.values[winApprovedKeyPath] = map[string]string{ValueName: "disabled-marker"}
	if err := mgr.SyncOnStartup(true); err != nil {
		t.Fatalf("重复 SyncOnStartup(true) 失败: %v", err)
	}
	if reg.setCalls != 1 {
		t.Fatalf("路径未变化时不应重复写注册表，实际 setCalls=%d", reg.setCalls)
	}
	if _, ok, _ := reg.GetString(winApprovedKeyPath, ValueName); !ok {
		t.Fatal("启动期同步不应清除任务管理器的 StartupApproved 标记")
	}

	// 用户在应用内显式重新开启：刷新 Run 并清除 StartupApproved 覆盖项
	if err := mgr.Set(true); err != nil {
		t.Fatalf("Set(true) 失败: %v", err)
	}
	if _, ok, _ := reg.GetString(winApprovedKeyPath, ValueName); ok {
		t.Fatal("显式 Set(true) 应清理 StartupApproved 禁用标记")
	}

	// 便携版移动目录后再次启动：SyncOnStartup 应自动更新为新路径
	moved := `D:\Tools\bailiwork\bailiwork.exe`
	mgr.exeFn = func() (string, error) { return moved, nil }
	if err := mgr.SyncOnStartup(true); err != nil {
		t.Fatalf("路径变更后 SyncOnStartup 失败: %v", err)
	}
	if got, _, _ := reg.GetString(winRunKeyPath, ValueName); got != FormatWindowsCommand(moved) {
		t.Fatalf("移动目录后应更新为新路径: got=%q want=%q", got, FormatWindowsCommand(moved))
	}

	// 用户关闭开机启动：删除 Run 项
	if err := mgr.Set(false); err != nil {
		t.Fatalf("Set(false) 失败: %v", err)
	}
	if enabled, err := mgr.IsEnabled(); err != nil || enabled {
		t.Fatalf("关闭后应返回未启用: enabled=%v err=%v", enabled, err)
	}

	// 关闭状态下 SyncOnStartup(false) 不写注册表
	callsBefore := reg.setCalls
	if err := mgr.SyncOnStartup(false); err != nil {
		t.Fatalf("SyncOnStartup(false) 失败: %v", err)
	}
	if reg.setCalls != callsBefore {
		t.Fatal("SyncOnStartup(false) 不应写入注册表")
	}
}

func TestWindowsManagerSkipsEphemeralBinaries(t *testing.T) {
	reg := newFakeReg()
	// 预先放一条正式版启动项，确保开发/测试构建绝不误覆盖。
	prodCmd := FormatWindowsCommand(`C:\Program Files\bailiwork\bailiwork.exe`)
	reg.values[winRunKeyPath] = map[string]string{ValueName: prodCmd}

	devMgr := &windowsManager{
		reg:       reg,
		exeFn:     func() (string, error) { return filepath.Clean(`G:\repo\build\bin\bailiwork-dev.exe`), nil },
		runKey:    winRunKeyPath,
		appKey:    winApprovedKeyPath,
		valueName: ValueName,
	}
	if err := devMgr.SyncOnStartup(true); !errors.Is(err, ErrEphemeralBinary) {
		t.Fatalf("dev 构建 SyncOnStartup 应返回 ErrEphemeralBinary，实际: %v", err)
	}
	if err := devMgr.Set(true); !errors.Is(err, ErrEphemeralBinary) {
		t.Fatalf("dev 构建 Set(true) 应返回 ErrEphemeralBinary，实际: %v", err)
	}
	if got, _, _ := reg.GetString(winRunKeyPath, ValueName); got != prodCmd {
		t.Fatalf("dev 构建不得改写已有正式版注册表值: %q", got)
	}

	testMgr := &windowsManager{
		reg:       reg,
		exeFn:     func() (string, error) { return `C:\Temp\app.test.exe`, nil },
		runKey:    winRunKeyPath,
		appKey:    winApprovedKeyPath,
		valueName: ValueName,
	}
	if err := testMgr.Set(false); !errors.Is(err, ErrEphemeralBinary) {
		t.Fatalf("test 构建 Set(false) 应返回 ErrEphemeralBinary，实际: %v", err)
	}
	if got, _, _ := reg.GetString(winRunKeyPath, ValueName); got != prodCmd {
		t.Fatalf("test 构建不得删除宿主机启动项: %q", got)
	}
}
