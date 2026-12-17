package app

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/rs/zerolog"

	"github.com/yezihack/baili-work/internal/autostart"
	"github.com/yezihack/baili-work/internal/config"
	"github.com/yezihack/baili-work/internal/store"
)

type fakeAutoStartManager struct {
	supported bool
	enabled   bool
	setCalls  []bool
	syncCalls []bool
	setErr    error
	syncErr   error
}

func (f *fakeAutoStartManager) Supported() bool          { return f.supported }
func (f *fakeAutoStartManager) IsEnabled() (bool, error) { return f.enabled, nil }
func (f *fakeAutoStartManager) Set(enabled bool) error {
	f.setCalls = append(f.setCalls, enabled)
	if f.setErr != nil {
		return f.setErr
	}
	f.enabled = enabled
	return nil
}
func (f *fakeAutoStartManager) SyncOnStartup(enabled bool) error {
	f.syncCalls = append(f.syncCalls, enabled)
	if f.syncErr != nil {
		return f.syncErr
	}
	if enabled {
		f.enabled = true
	}
	return nil
}

func newAutoStartTestApp(t *testing.T, mgr autostart.Manager) (*App, *store.Store) {
	t.Helper()
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "autostart.db"), nil)
	if err != nil {
		t.Fatalf("打开测试库失败: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	cfg := config.Default()
	cfg.ConfigFilePath = filepath.Join(dir, "config.yaml")
	a := &App{
		cfg:          cfg,
		store:        st,
		log:          zerolog.Nop(),
		autoStartMgr: mgr,
	}
	a.initAutoStartState()
	return a, st
}

func TestAutoStartDefaultsEnabledAndSyncsOnStartup(t *testing.T) {
	mgr := &fakeAutoStartManager{supported: true}
	a, _ := newAutoStartTestApp(t, mgr)

	if !a.GetAutoStart() {
		t.Fatal("全新配置下开机启动应默认开启")
	}
	s := a.GetSettings()
	if !s.AutoStart || !s.AutoStartSupported {
		t.Fatalf("GetSettings 应返回默认开启且支持: %+v", s)
	}

	a.syncAutoStartOnStartup()
	if len(mgr.syncCalls) != 1 || !mgr.syncCalls[0] || !mgr.enabled {
		t.Fatalf("启动期应自动调用 SyncOnStartup(true): syncCalls=%v enabled=%v", mgr.syncCalls, mgr.enabled)
	}
}

func TestSetAutoStartPersistsAndRespectsDisableOnNextStartup(t *testing.T) {
	mgr := &fakeAutoStartManager{supported: true, enabled: true}
	a, st := newAutoStartTestApp(t, mgr)

	if err := a.SetAutoStart(false); err != nil {
		t.Fatalf("关闭开机启动失败: %v", err)
	}
	if a.GetAutoStart() {
		t.Fatal("关闭后 GetAutoStart 应返回 false")
	}
	if mgr.enabled {
		t.Fatal("关闭后底层管理器应已移除启动项")
	}
	raw, ok, err := st.GetSetting(store.SettingAutoStart)
	if err != nil || !ok || raw != "false" {
		t.Fatalf("SQLite 应持久化 false: ok=%v raw=%q err=%v", ok, raw, err)
	}

	// 模拟下次重启：只读同一数据库，不应重新开启系统启动项
	mgr2 := &fakeAutoStartManager{supported: true}
	a2 := &App{cfg: config.Default(), store: st, log: zerolog.Nop(), autoStartMgr: mgr2}
	a2.syncAutoStartOnStartup()
	if a2.GetAutoStart() {
		t.Fatal("重启后应保持关闭")
	}
	if len(mgr2.syncCalls) != 0 {
		t.Fatalf("关闭状态重启后不应调用 SyncOnStartup，实际: %v", mgr2.syncCalls)
	}
}

func TestSetAutoStartHandlesEphemeralAndRealErrors(t *testing.T) {
	// 1. 开发/临时构建跳过系统写入时，应仍成功落库，不阻断设置保存与托盘切换
	devMgr := &fakeAutoStartManager{supported: true, setErr: autostart.ErrEphemeralBinary}
	a, st := newAutoStartTestApp(t, devMgr)
	if err := a.SetAutoStart(true); err != nil {
		t.Fatalf("ErrEphemeralBinary 不应向上返回错误: %v", err)
	}
	if raw, ok, _ := st.GetSetting(store.SettingAutoStart); !ok || raw != "true" {
		t.Fatalf("偏好仍应落库: ok=%v raw=%q", ok, raw)
	}

	// 2. 真实系统错误（如注册表权限拒绝）应返回错误且不篡改内存/持久化状态
	errMgr := &fakeAutoStartManager{supported: true, setErr: errors.New("access denied")}
	a2, _ := newAutoStartTestApp(t, errMgr)
	if err := a2.SetAutoStart(false); err == nil {
		t.Fatal("真实系统错误必须返回给调用方")
	}
	if !a2.GetAutoStart() {
		t.Fatal("系统切换失败时不应反转已生效状态")
	}
}

func TestSaveSettingsAutoStartBehavior(t *testing.T) {
	mgr := &fakeAutoStartManager{supported: true}
	a, _ := newAutoStartTestApp(t, mgr)

	// 首次保存其他设置、保持 autoStart=true：走幂等 SyncOnStartup 而非显式 Set(true)
	s := a.GetSettings()
	s.AutoRefreshMinutes = 5
	if err := a.SaveSettings(s); err != nil {
		t.Fatalf("首次保存设置失败: %v", err)
	}
	if len(mgr.setCalls) != 0 || len(mgr.syncCalls) != 1 {
		t.Fatalf("未变动默认开启时应只调用 SyncOnStartup: set=%v sync=%v", mgr.setCalls, mgr.syncCalls)
	}

	// 用户显式关闭并保存：应触发 Set(false)
	s.AutoStart = false
	if err := a.SaveSettings(s); err != nil {
		t.Fatalf("关闭开机启动保存失败: %v", err)
	}
	if len(mgr.setCalls) != 1 || mgr.setCalls[0] != false {
		t.Fatalf("显式关闭应调用 Set(false): %v", mgr.setCalls)
	}

	// 再次保存无关字段：不再重复调用 Set
	s.AutoRefreshMinutes = 10
	if err := a.SaveSettings(s); err != nil {
		t.Fatalf("再次保存无关字段失败: %v", err)
	}
	if len(mgr.setCalls) != 1 {
		t.Fatalf("开关未变化时不应重复调用 Set: %v", mgr.setCalls)
	}
}
