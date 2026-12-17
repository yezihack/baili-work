package health

import (
	"context"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog"

	"github.com/yezihack/baili-work/internal/store"
)

// EventHooks 允许宿主（internal/app）订阅健康引擎的实时状态与事件广播。
type EventHooks struct {
	OnStateUpdate     func(snap Snapshot)
	OnPreNotify       func(ev PreNotifyEvent)
	OnLockStart       func(lock ActiveLock)
	OnLockTick        func(lock ActiveLock)
	OnLockEnd         func()
	OnDynamicAdjust   func(ev DynamicAdjustEvent)
	OnIdleReset       func(ev IdleResetEvent)
	OnPauseLocalMedia func(mode string)
	OnShowWindow      func()
	// OnLogRecorded 在休息完成/推迟记录写入工作台库后触发（在解锁状态机之后调用），
	// 供宿主联动修行徽章判定等旁路荣誉，不阻塞健康锁屏主链路。
	OnLogRecorded func(kind string)
}

// Service 健康管理模块核心服务：持有排程引擎、工作台库持久化与原生平台能力。
type Service struct {
	mu       sync.Mutex
	engine   *Engine
	repo     *repo
	platform Platform
	log      zerolog.Logger
	nowFn    func() time.Time
	hooks    EventHooks

	stopCh       chan struct{}
	doneCh       chan struct{}
	stopSession  func()
	running      bool
	closed       bool
}

// NewWithStore 使用共享工作台库创建健康管理服务。st 为 nil 时优雅降级为纯内存模式。
func NewWithStore(st *store.Store, log zerolog.Logger) (*Service, error) {
	return newService(st, newDefaultPlatform(log), log, time.Now)
}

func newService(st *store.Store, plat Platform, log zerolog.Logger, nowFn func() time.Time) (*Service, error) {
	r, err := newRepo(st)
	if err != nil {
		return nil, err
	}
	if plat == nil {
		plat = newDefaultPlatform(log)
	}
	if nowFn == nil {
		nowFn = time.Now
	}
	cfg := r.loadConfig()
	return &Service{
		engine:   NewEngine(cfg, nowFn()),
		repo:     r,
		platform: plat,
		log:      log,
		nowFn:    nowFn,
	}, nil
}

// SetHooks 注册宿主事件回调（应在 Start 之前调用）。
func (s *Service) SetHooks(hooks EventHooks) {
	s.mu.Lock()
	s.hooks = hooks
	s.mu.Unlock()
}

// Start 启动 1 秒精度后台计时器与系统锁屏监听。幂等。
func (s *Service) Start() {
	s.mu.Lock()
	if s.running || s.closed {
		s.mu.Unlock()
		return
	}
	s.running = true
	stop := make(chan struct{})
	done := make(chan struct{})
	s.stopCh = stop
	s.doneCh = done
	plat := s.platform
	s.mu.Unlock()

	if plat != nil {
		stopSess := plat.StartSessionMonitor(func(locked bool) {
			s.SetSystemLocked(locked)
		})
		s.mu.Lock()
		s.stopSession = stopSess
		s.mu.Unlock()
	}

	go func() {
		defer close(done)
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				s.StepOnce()
			}
		}
	}()
}

// Close 停止后台定时器、系统锁屏监听，并无条件解除任何残留锁屏与键盘钩子。
func (s *Service) Close() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	stop := s.stopCh
	done := s.doneCh
	stopSess := s.stopSession
	s.stopCh = nil
	s.doneCh = nil
	s.stopSession = nil
	s.running = false
	plat := s.platform
	wasLocked := s.engine.ActiveLockView() != nil
	if wasLocked {
		s.engine.ForceAbortLock(s.nowFn())
	}
	s.mu.Unlock()

	if stop != nil {
		close(stop)
		<-done
	}
	if stopSess != nil {
		stopSess()
	}
	if plat != nil {
		// 无论是否处于锁屏态，退出前一律安全释放原生键盘钩子与副屏遮罩
		plat.ExitLock()
	}
	return nil
}

// IsLockActive 返回当前是否处于健康锁屏状态（供 OnBeforeClose 拦截误关窗口）。
func (s *Service) IsLockActive() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.engine.ActiveLockView() != nil
}

// Snapshot 返回前端所需的完整实时快照。
func (s *Service) Snapshot() Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.snapshotLocked(s.nowFn())
}

func (s *Service) snapshotLocked(now time.Time) Snapshot {
	today := now.Format("2006-01-02")
	return Snapshot{
		Config:          s.engine.Config(),
		Runtimes:        s.engine.Runtimes(now),
		Paused:          s.engine.paused,
		SystemLocked:    s.engine.systemLocked,
		IsIdle:          s.engine.isIdle,
		IdleSeconds:     s.engine.idleSeconds,
		ActiveLock:      s.engine.ActiveLockView(),
		DynamicSchedule: s.engine.DynamicScheduleState(now),
		TodayStats:      s.repo.queryDailyStats(today),
		Trend7Days:      s.repo.queryTrend(now, 7),
		RecentLogs:      s.repo.queryRecentLogs(30),
		SoundPresets:    BuiltinSoundPresets(),
		Capabilities:    s.platform.Capabilities(),
	}
}

func (s *Service) currentBgImagePath() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return strings.TrimSpace(s.engine.cfg.Settings.LockBgImagePath)
}

// UpdateSettings 校验、应用并持久化全局设置。
func (s *Service) UpdateSettings(settings Settings) (Snapshot, error) {
	s.mu.Lock()
	if _, err := s.engine.UpdateSettings(settings); err != nil {
		s.mu.Unlock()
		return Snapshot{}, err
	}
	cfg := s.engine.Config()
	if err := s.repo.saveConfig(cfg); err != nil {
		s.mu.Unlock()
		return Snapshot{}, err
	}
	snap := s.snapshotLocked(s.nowFn())
	hooks := s.hooks
	s.mu.Unlock()

	if hooks.OnStateUpdate != nil {
		hooks.OnStateUpdate(snap)
	}
	return snap, nil
}

// SaveTask 新增或编辑任务并持久化。
func (s *Service) SaveTask(task TaskConfig) (Snapshot, error) {
	s.mu.Lock()
	if _, err := s.engine.UpsertTask(task, s.nowFn()); err != nil {
		s.mu.Unlock()
		return Snapshot{}, err
	}
	cfg := s.engine.Config()
	if err := s.repo.saveConfig(cfg); err != nil {
		s.mu.Unlock()
		return Snapshot{}, err
	}
	snap := s.snapshotLocked(s.nowFn())
	hooks := s.hooks
	s.mu.Unlock()

	if hooks.OnStateUpdate != nil {
		hooks.OnStateUpdate(snap)
	}
	return snap, nil
}

// DeleteTask 删除自定义任务并持久化。
func (s *Service) DeleteTask(taskID string) (Snapshot, error) {
	s.mu.Lock()
	if err := s.engine.DeleteTask(taskID); err != nil {
		s.mu.Unlock()
		return Snapshot{}, err
	}
	cfg := s.engine.Config()
	if err := s.repo.saveConfig(cfg); err != nil {
		s.mu.Unlock()
		return Snapshot{}, err
	}
	snap := s.snapshotLocked(s.nowFn())
	hooks := s.hooks
	s.mu.Unlock()

	if hooks.OnStateUpdate != nil {
		hooks.OnStateUpdate(snap)
	}
	return snap, nil
}

// SetPaused 切换全局暂停状态。
func (s *Service) SetPaused(paused bool) Snapshot {
	s.mu.Lock()
	s.engine.SetPaused(paused, s.nowFn())
	snap := s.snapshotLocked(s.nowFn())
	hooks := s.hooks
	s.mu.Unlock()

	if hooks.OnStateUpdate != nil {
		hooks.OnStateUpdate(snap)
	}
	return snap
}

// PauseTask 暂停单个任务。
func (s *Service) PauseTask(taskID string) (Snapshot, error) {
	s.mu.Lock()
	if err := s.engine.PauseTask(taskID, s.nowFn()); err != nil {
		s.mu.Unlock()
		return Snapshot{}, err
	}
	snap := s.snapshotLocked(s.nowFn())
	hooks := s.hooks
	s.mu.Unlock()

	if hooks.OnStateUpdate != nil {
		hooks.OnStateUpdate(snap)
	}
	return snap, nil
}

// ResumeTask 恢复单个任务。
func (s *Service) ResumeTask(taskID string) (Snapshot, error) {
	s.mu.Lock()
	if err := s.engine.ResumeTask(taskID, s.nowFn()); err != nil {
		s.mu.Unlock()
		return Snapshot{}, err
	}
	snap := s.snapshotLocked(s.nowFn())
	hooks := s.hooks
	s.mu.Unlock()

	if hooks.OnStateUpdate != nil {
		hooks.OnStateUpdate(snap)
	}
	return snap, nil
}

// ResetTask 重置单个任务。
func (s *Service) ResetTask(taskID string) (Snapshot, error) {
	s.mu.Lock()
	if err := s.engine.ResetTask(taskID, s.nowFn()); err != nil {
		s.mu.Unlock()
		return Snapshot{}, err
	}
	snap := s.snapshotLocked(s.nowFn())
	hooks := s.hooks
	s.mu.Unlock()

	if hooks.OnStateUpdate != nil {
		hooks.OnStateUpdate(snap)
	}
	return snap, nil
}

// ResetAll 重置所有任务。
func (s *Service) ResetAll() Snapshot {
	s.mu.Lock()
	s.engine.ResetAll(s.nowFn())
	snap := s.snapshotLocked(s.nowFn())
	hooks := s.hooks
	s.mu.Unlock()

	if hooks.OnStateUpdate != nil {
		hooks.OnStateUpdate(snap)
	}
	return snap
}

// RestoreDefaultTasks 将内置 3 项闹钟恢复为初始推荐排程并落盘保存（保留自定义提醒与历史记录）。
func (s *Service) RestoreDefaultTasks() (Snapshot, error) {
	s.mu.Lock()
	now := s.nowFn()
	s.engine.RestoreDefaultTasks(now)
	cfg := s.engine.Config()
	if err := s.repo.saveConfig(cfg); err != nil {
		s.mu.Unlock()
		return Snapshot{}, err
	}
	snap := s.snapshotLocked(now)
	hooks := s.hooks
	s.mu.Unlock()

	if hooks.OnStateUpdate != nil {
		hooks.OnStateUpdate(snap)
	}
	return snap, nil
}

// SetSystemLocked 更新系统锁屏态（由 Windows WTS 会话监控回调）。
func (s *Service) SetSystemLocked(locked bool) {
	s.mu.Lock()
	s.engine.SetSystemLocked(locked, s.nowFn())
	snap := s.snapshotLocked(s.nowFn())
	hooks := s.hooks
	s.mu.Unlock()

	if hooks.OnStateUpdate != nil {
		hooks.OnStateUpdate(snap)
	}
}

// TriggerNow 手动触发任务休息或快速锁屏测试（testMode=true 时不污染业务计数）。
func (s *Service) TriggerNow(taskID string, testMode bool, overrideDurationSec int) (Snapshot, error) {
	s.mu.Lock()
	now := s.nowFn()
	lock, mediaMode, err := s.engine.TriggerNow(taskID, testMode, overrideDurationSec, now)
	if err != nil {
		s.mu.Unlock()
		return Snapshot{}, err
	}
	soundEnabled := s.engine.cfg.Settings.SoundEnabled
	soundPreset := s.engine.cfg.Settings.SoundPreset
	soundCustom := s.engine.cfg.Settings.CustomSoundPath
	soundVol := s.engine.cfg.Settings.SoundVolume
	hooks := s.hooks
	s.mu.Unlock()

	s.activatePlatformLock(lock, mediaMode, soundEnabled, soundPreset, soundCustom, soundVol, hooks)

	s.mu.Lock()
	snap := s.snapshotLocked(s.nowFn())
	s.mu.Unlock()
	if hooks.OnStateUpdate != nil {
		hooks.OnStateUpdate(snap)
	}
	return snap, nil
}

// SnoozeActiveLock 推迟当前锁屏会话（后端严格强制最大推迟次数与强制模式规则）。
func (s *Service) SnoozeActiveLock() (Snapshot, error) {
	s.mu.Lock()
	now := s.nowFn()
	snoozedTasks, snoozeMin, err := s.engine.SnoozeActiveLock(now)
	if err != nil {
		s.mu.Unlock()
		return Snapshot{}, err
	}
	day := now.Format("2006-01-02")
	for _, t := range snoozedTasks {
		_ = s.repo.appendLog(LogEntry{
			Day:         day,
			TaskID:      t.ID,
			TaskTitle:   t.Title,
			TaskIcon:    t.Icon,
			Kind:        LogKindSnoozed,
			DurationSec: snoozeMin * 60,
			CreatedAt:   now.Unix(),
		})
	}
	plat := s.platform
	hooks := s.hooks
	snap := s.snapshotLocked(now)
	s.mu.Unlock()

	if plat != nil {
		plat.ExitLock()
	}
	if hooks.OnLockEnd != nil {
		hooks.OnLockEnd()
	}
	if len(snoozedTasks) > 0 && hooks.OnLogRecorded != nil {
		hooks.OnLogRecorded(LogKindSnoozed)
	}
	if hooks.OnStateUpdate != nil {
		hooks.OnStateUpdate(snap)
	}
	return snap, nil
}

// CompleteActiveLock 在休息倒计时结束后确认完成并退出锁屏。
func (s *Service) CompleteActiveLock() (Snapshot, error) {
	s.mu.Lock()
	now := s.nowFn()
	completed, durSec, err := s.engine.CompleteActiveLock(now)
	if err != nil {
		s.mu.Unlock()
		return Snapshot{}, err
	}
	s.recordCompletedLogsLocked(completed, durSec, now)
	dynEv := s.engine.ConsumePendingDynamicEvent()
	plat := s.platform
	hooks := s.hooks
	snap := s.snapshotLocked(now)
	s.mu.Unlock()

	if plat != nil {
		plat.ExitLock()
	}
	if hooks.OnLockEnd != nil {
		hooks.OnLockEnd()
	}
	if dynEv != nil && hooks.OnDynamicAdjust != nil {
		hooks.OnDynamicAdjust(*dynEv)
	}
	if len(completed) > 0 && hooks.OnLogRecorded != nil {
		hooks.OnLogRecorded(LogKindCompleted)
	}
	if hooks.OnStateUpdate != nil {
		hooks.OnStateUpdate(snap)
	}
	return snap, nil
}

// EmergencyUnlock 普通锁屏模式下的 3 秒长按紧急解锁；强制休息模式下后端直接拒绝。
func (s *Service) EmergencyUnlock() (Snapshot, error) {
	s.mu.Lock()
	now := s.nowFn()
	completed, durSec, err := s.engine.EmergencyUnlock(now)
	if err != nil {
		s.mu.Unlock()
		return Snapshot{}, err
	}
	day := now.Format("2006-01-02")
	for _, t := range completed {
		_ = s.repo.appendLog(LogEntry{
			Day:         day,
			TaskID:      t.ID,
			TaskTitle:   t.Title,
			TaskIcon:    t.Icon,
			Kind:        LogKindSkipped,
			DurationSec: durSec,
			CreatedAt:   now.Unix(),
		})
	}
	plat := s.platform
	hooks := s.hooks
	snap := s.snapshotLocked(now)
	s.mu.Unlock()

	if plat != nil {
		plat.ExitLock()
	}
	if hooks.OnLockEnd != nil {
		hooks.OnLockEnd()
	}
	if hooks.OnStateUpdate != nil {
		hooks.OnStateUpdate(snap)
	}
	return snap, nil
}

// PreviewSound 试听指定内置提示音或自定义音频文件。
func (s *Service) PreviewSound(preset string, customPath string, volume int) error {
	if !IsValidSoundPreset(preset) {
		return ErrInvalidSoundPreset
	}
	trimmed := strings.TrimSpace(customPath)
	if trimmed != "" {
		if _, ok := AllowedAudioContentType(trimmed); !ok {
			return ErrInvalidAssetType
		}
		if _, err := os.Stat(trimmed); err != nil {
			return err
		}
	}
	return s.platform.PlaySound(preset, trimmed, volume)
}

// StepOnce 推进 1 秒时钟并执行副作用（由后台 ticker 每秒调用，也供测试确定性驱动）。
func (s *Service) StepOnce() {
	idleSec := 0
	if s.platform != nil {
		idleSec = s.platform.IdleSeconds()
	}

	s.mu.Lock()
	now := s.nowFn()
	fx := s.engine.Tick(now, idleSec)
	if fx.WorkDeltaSec > 0 && fx.WorkDay != "" {
		_ = s.repo.addWorkSeconds(fx.WorkDay, fx.WorkDeltaSec, now.Unix())
	}
	if fx.LockCompleted {
		s.recordCompletedLogsLocked(fx.CompletedTasks, fx.CompletedDurSec, now)
	}
	soundPreset := s.engine.cfg.Settings.SoundPreset
	soundCustom := s.engine.cfg.Settings.CustomSoundPath
	soundVol := s.engine.cfg.Settings.SoundVolume
	hooks := s.hooks
	plat := s.platform
	snap := s.snapshotLocked(now)
	s.mu.Unlock()

	// 先处理提前预告
	for _, ev := range fx.PreNotifications {
		if hooks.OnPreNotify != nil {
			hooks.OnPreNotify(ev)
		}
	}
	if fx.IdleReset != nil && hooks.OnIdleReset != nil {
		hooks.OnIdleReset(*fx.IdleReset)
	}

	// 新锁屏触发
	if fx.LockStarted != nil {
		s.activatePlatformLock(fx.LockStarted, fx.PauseMediaMode, fx.PlaySound, soundPreset, soundCustom, soundVol, hooks)
		s.mu.Lock()
		snap = s.snapshotLocked(s.nowFn())
		s.mu.Unlock()
	} else if fx.LockTicked != nil {
		if plat != nil {
			plat.UpdateLockCountdown(fx.LockTicked.Title, fx.LockTicked.RemainingSec, fx.LockTicked.WaitingConfirm, fx.LockTicked.StrictMode)
		}
		if hooks.OnLockTick != nil {
			hooks.OnLockTick(*fx.LockTicked)
		}
	} else if fx.LockCompleted {
		if plat != nil {
			plat.ExitLock()
		}
		if hooks.OnLockEnd != nil {
			hooks.OnLockEnd()
		}
		if fx.DynamicAdjust != nil && hooks.OnDynamicAdjust != nil {
			hooks.OnDynamicAdjust(*fx.DynamicAdjust)
		}
		if len(fx.CompletedTasks) > 0 && hooks.OnLogRecorded != nil {
			hooks.OnLogRecorded(LogKindCompleted)
		}
	}

	if hooks.OnStateUpdate != nil {
		hooks.OnStateUpdate(snap)
	}
}

func (s *Service) activatePlatformLock(
	lock *ActiveLock,
	mediaMode string,
	playSound bool,
	soundPreset string,
	customSound string,
	soundVol int,
	hooks EventHooks,
) {
	if lock == nil {
		return
	}
	// 1) 提示音（异步不阻塞锁屏弹出）
	if playSound && s.platform != nil {
		go func() {
			if err := s.platform.PlaySound(soundPreset, customSound, soundVol); err != nil {
				s.log.Warn().Err(err).Msg("播放健康提醒提示音失败")
			}
		}()
	}

	// 2) 锁屏媒体处理：限时 800ms，绝不因外部播放器无响应而拖延锁屏。
	mode := NormalizeMediaMode(mediaMode)
	if mode != MediaModeNone {
		if mode == MediaModeAll && hooks.OnPauseLocalMedia != nil {
			hooks.OnPauseLocalMedia(mode)
		}
		if s.platform != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 800*time.Millisecond)
			if _, err := s.platform.PauseMedia(ctx, mode); err != nil {
				s.log.Debug().Err(err).Str("mode", mode).Msg("锁屏暂停外部媒体未全部成功")
			}
			cancel()
		}
	}

	// 3) 唤醒主窗口并启用多屏全屏锁屏 +（强制休息模式下）底层全局键盘屏蔽。
	if hooks.OnShowWindow != nil {
		hooks.OnShowWindow()
	}
	kbLocked := false
	if s.platform != nil {
		locked, err := s.platform.EnterLock(LockOverlaySpec{
			Title:         lock.Title,
			Desc:          lock.Desc,
			RemainingSec:  lock.RemainingSec,
			StrictMode:    lock.StrictMode,
			BlockKeyboard: lock.StrictMode,
		})
		if err != nil {
			s.log.Warn().Err(err).Msg("激活系统原生多屏锁屏遇到问题，已由全屏覆层兜底")
		}
		kbLocked = locked
	}

	s.mu.Lock()
	s.engine.SetKeyboardLocked(kbLocked)
	updatedLock := s.engine.ActiveLockView()
	s.mu.Unlock()

	if updatedLock != nil && hooks.OnLockStart != nil {
		hooks.OnLockStart(*updatedLock)
	}
}

func (s *Service) recordCompletedLogsLocked(completed []TaskConfig, durSec int, now time.Time) {
	day := now.Format("2006-01-02")
	for _, t := range completed {
		_ = s.repo.appendLog(LogEntry{
			Day:         day,
			TaskID:      t.ID,
			TaskTitle:   t.Title,
			TaskIcon:    t.Icon,
			Kind:        LogKindCompleted,
			DurationSec: durSec,
			CreatedAt:   now.Unix(),
		})
	}
}
