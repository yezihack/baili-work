package health

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"github.com/yezihack/baili-work/internal/store"
)

type fakePlatform struct {
	mu              sync.Mutex
	idleSec         int
	enterCalls      []LockOverlaySpec
	exitCount       int
	mediaCalls      []string
	soundCalls      []string
	onSessionChange func(bool)
}

func (f *fakePlatform) Capabilities() Capabilities {
	return Capabilities{
		Platform:               "test",
		KeyboardHookSupported:  true,
		MultiMonitorSupported:  true,
		MediaControlSupported:  true,
		IdleDetectionSupported: true,
		SessionLockSupported:   true,
		NativeAudioSupported:   true,
	}
}

func (f *fakePlatform) IdleSeconds() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.idleSec
}

func (f *fakePlatform) StartSessionMonitor(cb func(bool)) func() {
	f.mu.Lock()
	f.onSessionChange = cb
	f.mu.Unlock()
	return func() {}
}

func (f *fakePlatform) EnterLock(spec LockOverlaySpec) (bool, error) {
	f.mu.Lock()
	f.enterCalls = append(f.enterCalls, spec)
	f.mu.Unlock()
	return spec.BlockKeyboard, nil
}

func (f *fakePlatform) UpdateLockCountdown(string, int, bool, bool) {}

func (f *fakePlatform) ExitLock() {
	f.mu.Lock()
	f.exitCount++
	f.mu.Unlock()
}

func (f *fakePlatform) PauseMedia(_ context.Context, mode string) (bool, error) {
	f.mu.Lock()
	f.mediaCalls = append(f.mediaCalls, mode)
	f.mu.Unlock()
	return mode != MediaModeNone, nil
}

func (f *fakePlatform) PlaySound(preset string, customPath string, _ int) error {
	f.mu.Lock()
	f.soundCalls = append(f.soundCalls, preset+"|"+customPath)
	f.mu.Unlock()
	return nil
}

func TestDefaultHealthConfigMediaAndSitDuration(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.Settings.LockMediaMode != MediaModeAll {
		t.Fatalf("默认锁屏媒体处理必须为全部媒体(all)，实际=%q", cfg.Settings.LockMediaMode)
	}
	if NormalizeMediaMode("") != MediaModeAll || NormalizeMediaMode("unknown") != MediaModeAll {
		t.Fatalf("未知或空媒体模式应默认收敛到 all")
	}
	if NormalizeMediaMode("none") != MediaModeNone || NormalizeMediaMode("video") != MediaModeVideo {
		t.Fatalf("显式设置的 none/video 媒体模式必须原样保留")
	}
	wantTasks := []struct {
		id       string
		interval int
		lockSec  int
		preSec   int
		snooze   int
	}{
		{"sit", 40, 180, 20, 5},
		{"water", 60, 30, 10, 5},
		{"eye", 20, 30, 10, 3},
	}
	if len(cfg.Tasks) != len(wantTasks) {
		t.Fatalf("默认内置任务必须为 3 项，实际=%d", len(cfg.Tasks))
	}
	for i, want := range wantTasks {
		got := cfg.Tasks[i]
		if got.ID != want.id || got.IntervalMinutes != want.interval || got.LockDurationSec != want.lockSec ||
			got.PreNotifySec != want.preSec || got.SnoozeMinutes != want.snooze {
			t.Fatalf("默认任务[%d]不符合严格健康导向配置: want=%+v got=%+v", i, want, got)
		}
	}
}

func TestBuiltinThreeSoundPresetsProduceDistinctValidWAV(t *testing.T) {
	presets := BuiltinSoundPresets()
	if len(presets) != 3 {
		t.Fatalf("默认内置提示音必须提供 3 个，实际=%d", len(presets))
	}

	wavs := make(map[string][]byte, 3)
	for _, p := range presets {
		data := SynthesizePresetWAV(p.ID, 80)
		if len(data) < 44+44100/2 {
			t.Fatalf("提示音 %s 长度过短: %d", p.ID, len(data))
		}
		if string(data[0:4]) != "RIFF" || string(data[8:12]) != "WAVE" {
			t.Fatalf("提示音 %s 缺少有效 RIFF/WAVE 头", p.ID)
		}
		// 检查音频非静音
		var peak int16
		for i := 44; i+1 < len(data); i += 2 {
			s := int16(binary.LittleEndian.Uint16(data[i : i+2]))
			if s < 0 {
				s = -s
			}
			if s > peak {
				peak = s
			}
		}
		if peak < 1000 {
			t.Fatalf("提示音 %s 能量过低(peak=%d)，可能静音", p.ID, peak)
		}
		wavs[p.ID] = data
	}

	if bytes.Equal(wavs[SoundPresetChime], wavs[SoundPresetZen]) ||
		bytes.Equal(wavs[SoundPresetChime], wavs[SoundPresetPulse]) ||
		bytes.Equal(wavs[SoundPresetZen], wavs[SoundPresetPulse]) {
		t.Fatal("3 个默认内置提示音的波形必须互不相同")
	}

	// 音量 0 必须全静音
	muted := SynthesizePresetWAV(SoundPresetChime, 0)
	for i := 44; i+1 < len(muted); i += 2 {
		if binary.LittleEndian.Uint16(muted[i:i+2]) != 0 {
			t.Fatal("音量为 0 时 WAV 采样应全为 0")
		}
	}
}

func TestTimeFreezingZeroDriftAcrossPauseAndLock(t *testing.T) {
	base := time.Date(2026, 12, 17, 10, 0, 0, 0, time.Local)
	e := NewEngine(DefaultConfig(), base)

	// 运行 10 分钟，久坐(40m)应剩余 30m
	t1 := base.Add(10 * time.Minute)
	rt := findRuntime(t, e.Runtimes(t1), "sit")
	if rt.RemainingSec != 30*60 {
		t.Fatalf("运行 10m 后久坐剩余应为 1800s，实际=%d", rt.RemainingSec)
	}

	// 全局暂停 5 分钟，期间读数应严格冻结在 30m
	e.SetPaused(true, t1)
	t2 := t1.Add(5 * time.Minute)
	rtPaused := findRuntime(t, e.Runtimes(t2), "sit")
	if rtPaused.RemainingSec != 30*60 {
		t.Fatalf("暂停期间剩余时间发生漂移: want 1800, got %d", rtPaused.RemainingSec)
	}

	// 恢复后再过 2 分钟，应剩 28m
	e.SetPaused(false, t2)
	t3 := t2.Add(2 * time.Minute)
	rtResumed := findRuntime(t, e.Runtimes(t3), "sit")
	if rtResumed.RemainingSec != 28*60 {
		t.Fatalf("恢复后剩余时间错误: want 1680, got %d", rtResumed.RemainingSec)
	}
}

func TestLockExitDoesNotDoubleCompensateTaskResetDuringLock(t *testing.T) {
	base := time.Date(2026, 12, 17, 10, 0, 0, 0, time.Local)
	e := NewEngine(DefaultConfig(), base)

	// 推进 5 分钟后，手动触发护眼休息（锁屏 20 秒）
	t1 := base.Add(5 * time.Minute)
	if _, _, err := e.TriggerNow("eye", false, 20, t1); err != nil {
		t.Fatalf("TriggerNow 失败: %v", err)
	}

	// 锁屏进行到第 5 秒时，手动重置水提醒(60m)
	tMid := t1.Add(5 * time.Second)
	if err := e.ResetTask("water", tMid); err != nil {
		t.Fatalf("锁屏期间重置任务失败: %v", err)
	}

	// 锁屏满 20 秒自动结束
	tEnd := t1.Add(20 * time.Second)
	fx := e.Tick(tEnd, 0)
	if !fx.LockCompleted {
		t.Fatal("锁屏满 20 秒应自动解锁完成")
	}

	// water 在锁屏期间刚被重置过，解锁后绝不能再把 20s 锁屏时长二次加回（否则剩余会变成 60m+5s）
	rtWater := findRuntime(t, e.Runtimes(tEnd), "water")
	if rtWater.RemainingSec > 60*60 {
		t.Fatalf("锁屏中重置的任务被二次补偿: remaining=%d > 3600", rtWater.RemainingSec)
	}
	// sit 未被重置，应准确保持锁屏前的 35 分钟（40m - 5m）
	rtSit := findRuntime(t, e.Runtimes(tEnd), "sit")
	if rtSit.RemainingSec != 35*60 {
		t.Fatalf("未重置任务的锁屏时长补偿错误: want 2100, got %d", rtSit.RemainingSec)
	}
}

func TestForcedRestModeBlocksEmergencyUnlockAndStrictSnooze(t *testing.T) {
	base := time.Date(2026, 12, 17, 10, 0, 0, 0, time.Local)
	cfg := DefaultConfig()
	cfg.Settings.StrictMode = true
	cfg.Settings.AllowStrictSnooze = false
	cfg.Settings.MaxSnoozeCount = 2
	e := NewEngine(cfg, base)

	lock, _, err := e.TriggerNow("sit", false, 30, base)
	if err != nil {
		t.Fatalf("触发锁屏失败: %v", err)
	}
	if !lock.StrictMode {
		t.Fatal("强制休息模式下 ActiveLock.StrictMode 必须为 true")
	}
	if lock.CanSnooze {
		t.Fatal("AllowStrictSnooze=false 时 CanSnooze 必须为 false")
	}
	// 后端强拒绝紧急解锁
	if _, _, err := e.EmergencyUnlock(base.Add(3 * time.Second)); !errors.Is(err, ErrForcedRestActive) {
		t.Fatalf("强制休息模式下 EmergencyUnlock 必须返回 ErrForcedRestActive，实际=%v", err)
	}
	// 后端强拒绝推迟
	if _, _, err := e.SnoozeActiveLock(base.Add(5 * time.Second)); !errors.Is(err, ErrStrictSnoozeDisabled) {
		t.Fatalf("强制休息且禁止推迟时应返回 ErrStrictSnoozeDisabled，实际=%v", err)
	}
	// 倒计时未结束不允许提前 CompleteActiveLock
	if _, _, err := e.CompleteActiveLock(base.Add(10 * time.Second)); !errors.Is(err, ErrLockCountdownRunning) {
		t.Fatalf("倒计时尚未结束时 CompleteActiveLock 必须被拒绝，实际=%v", err)
	}
}

func TestMaxSnoozeCountEnforcedAndResetAfterCompletion(t *testing.T) {
	base := time.Date(2026, 12, 17, 10, 0, 0, 0, time.Local)
	cfg := DefaultConfig()
	cfg.Settings.StrictMode = false
	cfg.Settings.MaxSnoozeCount = 2
	cfg.Settings.EnableMerge = false
	e := NewEngine(cfg, base)

	// 1st trigger -> snooze #1 ok
	now := base.Add(20 * time.Minute)
	fx := e.Tick(now, 0)
	if fx.LockStarted == nil || fx.LockStarted.PrimaryTaskID != "eye" {
		t.Fatalf("20 分钟应触发护眼提醒，实际=%+v", fx.LockStarted)
	}
	if _, _, err := e.SnoozeActiveLock(now.Add(2 * time.Second)); err != nil {
		t.Fatalf("第 1 次推迟应成功: %v", err)
	}

	// 3 分钟后再次触发 -> snooze #2 ok
	now = now.Add(2*time.Second + 3*time.Minute)
	fx = e.Tick(now, 0)
	if fx.LockStarted == nil || fx.LockStarted.CurrentSnooze != 1 {
		t.Fatalf("推迟到期应再次锁屏且已推迟=1，实际=%+v", fx.LockStarted)
	}
	if _, _, err := e.SnoozeActiveLock(now.Add(2 * time.Second)); err != nil {
		t.Fatalf("第 2 次推迟应成功: %v", err)
	}

	// 再过 3 分钟第 3 次触发 -> 达到 MaxSnoozeCount=2，推迟必须被拒绝
	now = now.Add(2*time.Second + 3*time.Minute)
	fx = e.Tick(now, 0)
	if fx.LockStarted == nil || fx.LockStarted.CanSnooze {
		t.Fatalf("达到最大推迟次数 2 后 CanSnooze 必须为 false: %+v", fx.LockStarted)
	}
	if _, _, err := e.SnoozeActiveLock(now.Add(2 * time.Second)); !errors.Is(err, ErrSnoozeLimitReached) {
		t.Fatalf("超限推迟必须返回 ErrSnoozeLimitReached，实际=%v", err)
	}

	// 正常完成休息后，snoozeCount 清零（护眼默认锁屏 30s）
	fxDone := e.Tick(now.Add(30*time.Second), 0)
	if !fxDone.LockCompleted {
		t.Fatal("休息满 30s 应自动完成")
	}
	rtEye := findRuntime(t, e.Runtimes(now.Add(30*time.Second)), "eye")
	if rtEye.SnoozeCount != 0 {
		t.Fatalf("完成休息后推迟计数应清零，实际=%d", rtEye.SnoozeCount)
	}
}

func TestMergeNearbyTasksAndPreNotifyAndDailySchedule(t *testing.T) {
	base := time.Date(2026, 12, 17, 10, 0, 0, 0, time.Local)
	cfg := DefaultConfig()
	cfg.Settings.EnableMerge = true
	cfg.Settings.MergeThresholdSec = 120
	// 让 sit=21m, eye=20m（差 60s <= 120s 阈值），water=60m
	cfg.Tasks[0].IntervalMinutes = 21
	cfg.Tasks[0].LockDurationSec = 40
	cfg.Tasks[2].IntervalMinutes = 20
	cfg.Tasks[2].LockDurationSec = 20
	cfg.Tasks[2].PreNotifySec = 5
	// 增加一个每日定点任务 10:30
	cfg.Tasks = append(cfg.Tasks, TaskConfig{
		ID:              "stretch",
		Title:           "拉伸",
		Desc:            "伸展肩颈",
		Icon:            "stretch",
		Enabled:         true,
		ScheduleType:    ScheduleDaily,
		IntervalMinutes: 60,
		DailyTimes:      []string{"10:30"},
		LockDurationSec: 15,
		PreNotifySec:    5,
		SnoozeMinutes:   5,
	})
	e := NewEngine(cfg, base)

	// 19m56s -> 距 eye 仅 4s，应发出一次预告
	fxPre := e.Tick(base.Add(19*time.Minute+56*time.Second), 0)
	if len(fxPre.PreNotifications) != 1 || fxPre.PreNotifications[0].TaskID != "eye" {
		t.Fatalf("应触发一次护眼预告，实际=%+v", fxPre.PreNotifications)
	}
	// 19m57s -> 同一周期不得重复预告
	fxPre2 := e.Tick(base.Add(19*time.Minute+57*time.Second), 0)
	if len(fxPre2.PreNotifications) != 0 {
		t.Fatalf("同一周期不得重复预告: %+v", fxPre2.PreNotifications)
	}

	// 20m00s -> eye 到点，同时把剩余 60s 的 sit 合并，锁屏时长取 max(20, 40) = 40s
	fxLock := e.Tick(base.Add(20*time.Minute), 0)
	if fxLock.LockStarted == nil {
		t.Fatal("20m00s 应进入锁屏")
	}
	if len(fxLock.LockStarted.MergedTaskIDs) != 2 {
		t.Fatalf("应合并 eye 与 sit 两项任务，实际=%v", fxLock.LockStarted.MergedTaskIDs)
	}
	if fxLock.LockStarted.TotalSec != 40 {
		t.Fatalf("合并后锁屏时长应取最大值 40s，实际=%d", fxLock.LockStarted.TotalSec)
	}
	// 结束锁屏
	e.Tick(base.Add(20*time.Minute+40*time.Second), 0)

	// 10:30:00 -> 定点任务触发，10:30:10 不得重复触发
	tDaily := time.Date(2026, 12, 17, 10, 30, 0, 0, time.Local)
	fxDaily := e.Tick(tDaily, 0)
	if fxDaily.LockStarted == nil || fxDaily.LockStarted.PrimaryTaskID != "stretch" {
		t.Fatalf("10:30 应触发定点拉伸任务，实际=%+v", fxDaily.LockStarted)
	}
	// 15 秒后自动解锁（仍在 10:30 分内），下一次 tick 不应在同一分钟重复触发
	e.Tick(tDaily.Add(15*time.Second), 0)
	fxSameMin := e.Tick(tDaily.Add(20*time.Second), 0)
	if fxSameMin.LockStarted != nil {
		t.Fatalf("定点任务同一分钟内不得重复触发: %+v", fxSameMin.LockStarted)
	}
}

func TestServicePersistenceMediaModeAndKeyboardHookLifecycle(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "health.db"), store.DefaultKeyProvider)
	if err != nil {
		t.Fatalf("打开测试工作台库失败: %v", err)
	}
	defer st.Close()

	now := time.Date(2026, 12, 17, 14, 0, 0, 0, time.Local)
	plat := &fakePlatform{}
	svc, err := newService(st, plat, zerolog.Nop(), func() time.Time { return now })
	if err != nil {
		t.Fatalf("初始化 health.Service 失败: %v", err)
	}

	var localMediaPaused []string
	var loggedKinds []string
	svc.SetHooks(EventHooks{
		OnPauseLocalMedia: func(mode string) {
			localMediaPaused = append(localMediaPaused, mode)
		},
		OnLogRecorded: func(kind string) {
			loggedKinds = append(loggedKinds, kind)
		},
	})

	// 开启强制休息 + 仅暂停视频 + 最大推迟 1 次 + 提示音 zen
	s := DefaultSettings()
	s.StrictMode = true
	s.LockMediaMode = MediaModeVideo
	s.MaxSnoozeCount = 1
	s.SoundPreset = SoundPresetZen
	snap, err := svc.UpdateSettings(s)
	if err != nil {
		t.Fatalf("UpdateSettings 失败: %v", err)
	}
	if !snap.Config.Settings.StrictMode || snap.Config.Settings.LockMediaMode != MediaModeVideo {
		t.Fatalf("设置未生效: %+v", snap.Config.Settings)
	}

	// 触发锁屏 -> 应激活键盘底层锁 + 仅调用 PauseMedia("video") 且不打断内置音乐
	snap, err = svc.TriggerNow("eye", false, 15, )
	if err != nil {
		t.Fatalf("TriggerNow 失败: %v", err)
	}
	if snap.ActiveLock == nil || !snap.ActiveLock.KeyboardLocked {
		t.Fatalf("强制休息模式下 KeyboardLocked 必须为 true: %+v", snap.ActiveLock)
	}
	if len(plat.enterCalls) != 1 || !plat.enterCalls[0].BlockKeyboard {
		t.Fatalf("EnterLock 必须收到 BlockKeyboard=true: %+v", plat.enterCalls)
	}
	if len(plat.mediaCalls) != 1 || plat.mediaCalls[0] != MediaModeVideo {
		t.Fatalf("应按 video 模式调用 PauseMedia，实际=%v", plat.mediaCalls)
	}
	if len(localMediaPaused) != 0 {
		t.Fatalf("video 模式不应暂停内置音乐播放器，实际=%v", localMediaPaused)
	}

	// 推进 15 秒自动完成 -> ExitLock 必须被调用且统计落库
	now = now.Add(15 * time.Second)
	svc.StepOnce()
	if plat.exitCount != 1 {
		t.Fatalf("锁屏结束必须释放原生锁屏与键盘钩子，exitCount=%d", plat.exitCount)
	}
	after := svc.Snapshot()
	if after.TodayStats.EyeRests != 1 || after.TodayStats.TotalRests != 1 {
		t.Fatalf("护眼休息统计未落库: %+v", after.TodayStats)
	}
	if len(loggedKinds) != 1 || loggedKinds[0] != LogKindCompleted {
		t.Fatalf("完成休息后必须触发 OnLogRecorded(completed)，实际=%v", loggedKinds)
	}

	// 切换为暂停全部媒体 (all) -> 外部与内置音乐都要暂停
	s.LockMediaMode = MediaModeAll
	if _, err := svc.UpdateSettings(s); err != nil {
		t.Fatalf("切换媒体模式失败: %v", err)
	}
	if _, err := svc.TriggerNow("water", false, 10); err != nil {
		t.Fatalf("再次触发失败: %v", err)
	}
	if len(localMediaPaused) != 1 || localMediaPaused[0] != MediaModeAll {
		t.Fatalf("all 模式必须通知暂停内置音乐播放器，实际=%v", localMediaPaused)
	}

	// Close 兜底释放：即使正在锁屏中关闭服务，也必须调用 ExitLock 绝不遗留键盘钩子！
	if err := svc.Close(); err != nil {
		t.Fatalf("Close 失败: %v", err)
	}
	if plat.exitCount < 2 {
		t.Fatalf("Close 必须兜底释放键盘钩子与锁屏，exitCount=%d", plat.exitCount)
	}

	// 重启后配置和日志完整保留
	svc2, err := newService(st, plat, zerolog.Nop(), func() time.Time { return now })
	if err != nil {
		t.Fatalf("重建 Service 失败: %v", err)
	}
	snap2 := svc2.Snapshot()
	if !snap2.Config.Settings.StrictMode || snap2.Config.Settings.SoundPreset != SoundPresetZen {
		t.Fatalf("重启后持久化设置丢失: %+v", snap2.Config.Settings)
	}
	if snap2.TodayStats.EyeRests != 1 {
		t.Fatalf("重启后历史统计丢失: %+v", snap2.TodayStats)
	}
}

func TestServiceConcurrencyRaceSafe(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "race.db"), store.DefaultKeyProvider)
	if err != nil {
		t.Fatalf("打开库失败: %v", err)
	}
	defer st.Close()

	svc, err := newService(st, &fakePlatform{}, zerolog.Nop(), time.Now)
	if err != nil {
		t.Fatalf("创建 Service 失败: %v", err)
	}
	defer svc.Close()

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 25; j++ {
				svc.StepOnce()
				_ = svc.Snapshot()
				if j%5 == 0 {
					svc.SetPaused(id%2 == 0)
				}
				if j%7 == 0 {
					_, _ = svc.ResetTask("sit")
				}
			}
		}(i)
	}
	wg.Wait()
}

func TestRestoreDefaultTasksPreservesCustomTasksAndPersists(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "restore-defaults.db"), store.DefaultKeyProvider)
	if err != nil {
		t.Fatalf("打开测试工作台库失败: %v", err)
	}
	defer st.Close()

	now := time.Date(2026, 12, 17, 13, 0, 0, 0, time.Local)
	svc, err := newService(st, &fakePlatform{}, zerolog.Nop(), func() time.Time { return now })
	if err != nil {
		t.Fatalf("初始化 health.Service 失败: %v", err)
	}
	defer svc.Close()

	// 修改内置 3 项（间隔、锁屏时长、停用、改定点、单任务暂停）并新建自定义任务 + 修改全局设置
	snap0 := svc.Snapshot()
	sit := snap0.Config.Tasks[0]
	sit.IntervalMinutes = 30
	sit.LockDurationSec = 30
	sit.Enabled = false
	if _, err := svc.SaveTask(sit); err != nil {
		t.Fatalf("修改 sit 失败: %v", err)
	}
	water := snap0.Config.Tasks[1]
	water.ScheduleType = ScheduleDaily
	water.DailyTimes = []string{"15:30"}
	water.LockDurationSec = 45
	if _, err := svc.SaveTask(water); err != nil {
		t.Fatalf("修改 water 失败: %v", err)
	}
	eye := snap0.Config.Tasks[2]
	eye.IntervalMinutes = 15
	eye.LockDurationSec = 60
	if _, err := svc.SaveTask(eye); err != nil {
		t.Fatalf("修改 eye 失败: %v", err)
	}
	if _, err := svc.PauseTask("eye"); err != nil {
		t.Fatalf("暂停 eye 失败: %v", err)
	}
	if _, err := svc.SaveTask(TaskConfig{
		ID:              "custom-stretch",
		Title:           "肩颈拉伸",
		Desc:            "转动肩颈",
		Icon:            "stretch",
		Enabled:         true,
		ScheduleType:    ScheduleInterval,
		IntervalMinutes: 90,
		LockDurationSec: 40,
		PreNotifySec:    5,
		SnoozeMinutes:   5,
		AutoResetOnIdle: true,
	}); err != nil {
		t.Fatalf("新增自定义任务失败: %v", err)
	}
	gs := svc.Snapshot().Config.Settings
	gs.StrictMode = true
	gs.SoundPreset = SoundPresetZen
	if _, err := svc.UpdateSettings(gs); err != nil {
		t.Fatalf("更新全局设置失败: %v", err)
	}

	now = now.Add(10 * time.Minute)
	stateUpdates := 0
	svc.SetHooks(EventHooks{
		OnStateUpdate: func(Snapshot) { stateUpdates++ },
	})

	restored, err := svc.RestoreDefaultTasks()
	if err != nil {
		t.Fatalf("RestoreDefaultTasks 失败: %v", err)
	}
	if stateUpdates != 1 {
		t.Fatalf("恢复初始设置后应广播一次状态更新，实际=%d", stateUpdates)
	}
	if len(restored.Config.Tasks) != 4 {
		t.Fatalf("应保留 3 项内置 + 1 项自定义共 4 项任务，实际=%d", len(restored.Config.Tasks))
	}

	expect := []struct {
		id       string
		interval int
		lockSec  int
		preSec   int
		snooze   int
	}{
		{"sit", 40, 180, 20, 5},
		{"water", 60, 30, 10, 5},
		{"eye", 20, 30, 10, 3},
	}
	for i, want := range expect {
		got := restored.Config.Tasks[i]
		if got.ID != want.id || !got.Builtin || !got.Enabled || got.ScheduleType != ScheduleInterval ||
			got.IntervalMinutes != want.interval || got.LockDurationSec != want.lockSec ||
			got.PreNotifySec != want.preSec || got.SnoozeMinutes != want.snooze {
			t.Fatalf("内置任务[%d]恢复结果不符合初始默认: want=%+v got=%+v", i, want, got)
		}
		rt := findRuntime(t, restored.Runtimes, want.id)
		if !rt.Enabled || rt.TaskPaused || rt.RemainingSec != want.interval*60 {
			t.Fatalf("内置任务 %s 运行时未重置为初始倒计时: %+v", want.id, rt)
		}
	}
	if restored.Config.Tasks[3].ID != "custom-stretch" || restored.Config.Tasks[3].IntervalMinutes != 90 {
		t.Fatalf("自定义提醒应完整保留，实际=%+v", restored.Config.Tasks[3])
	}
	if !restored.Config.Settings.StrictMode || restored.Config.Settings.SoundPreset != SoundPresetZen {
		t.Fatalf("全局提醒设置不应被恢复内置闹钟覆盖: %+v", restored.Config.Settings)
	}

	// 重启后持久化生效
	svc2, err := newService(st, &fakePlatform{}, zerolog.Nop(), func() time.Time { return now })
	if err != nil {
		t.Fatalf("重启服务失败: %v", err)
	}
	defer svc2.Close()
	reloaded := svc2.Snapshot()
	if len(reloaded.Config.Tasks) != 4 || reloaded.Config.Tasks[0].IntervalMinutes != 40 || reloaded.Config.Tasks[0].LockDurationSec != 180 || reloaded.Config.Tasks[2].LockDurationSec != 30 {
		t.Fatalf("重启后恢复的默认排程未持久化: %+v", reloaded.Config.Tasks)
	}
}

func findRuntime(t *testing.T, list []TaskRuntime, id string) TaskRuntime {
	t.Helper()
	for _, r := range list {
		if r.ID == id {
			return r
		}
	}
	t.Fatalf("未找到任务 %s 的运行时状态", id)
	return TaskRuntime{}
}
