package health

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// taskState 保存单个任务的运行时状态（单调时间口径由 now 参数驱动，确保测试零抖动）。
type taskState struct {
	cfg               TaskConfig
	resetAt           time.Time
	triggered         bool
	preNotified       bool
	disabledAt        *time.Time // 停用或单任务暂停的冻结时间点
	snoozed           bool
	snoozeCount       int
	dailyLastTrigger  string
	frozenRemaining   *int
	frozenTotal       *int
	resetDuringLock   bool
	dynamicShiftSec   int
	dynamicShiftCount int
	dynamicReason     string
}

// lockSession 记录当前激活的锁屏休息会话内部状态。
type lockSession struct {
	id              string
	primaryTaskID   string
	mergedTaskIDs   []string
	title           string
	desc            string
	icon            string
	totalSec        int
	remainingSec    int
	strictMode      bool
	allowStrictSnz  bool
	maxSnoozeCount  int
	snoozeMinutes   int
	currentSnooze   int
	waitingConfirm  bool
	keyboardLocked  bool
	startedAt       time.Time
	endsAt          time.Time
	bgImageURL      string
	isTest          bool // 立即预览测试锁屏：结束时不污染业务任务计数
}

// TickEffect 描述 engine.Tick() 一次 1 秒推进后需要外部执行的副作用。
type TickEffect struct {
	PreNotifications []PreNotifyEvent
	LockStarted      *ActiveLock
	LockTicked       *ActiveLock
	LockCompleted    bool
	CompletedTasks   []TaskConfig
	CompletedDurSec  int
	DynamicAdjust    *DynamicAdjustEvent
	IdleReset        *IdleResetEvent
	WorkDeltaSec     int
	WorkDay          string
	PauseMediaMode   string // 非空时通知平台层执行媒体暂停
	PlaySound        bool
}

// Engine 纯内存健康排程与锁屏状态机（无 IO、无 goroutine、时钟可注入）。
// 外部 Service 持互斥锁保护调用，确保并发绝对安全。
type Engine struct {
	cfg            Config
	tasks          map[string]*taskState
	order          []string // 保持任务展示顺序稳定
	paused         bool
	pauseStart     *time.Time
	systemLocked   bool
	isIdle         bool
	idleStart      *time.Time
	idleSeconds    int
	activeLock     *lockSession
	lockStart      *time.Time
	sessionSeq          uint64
	workAccumSec        int
	workAccumDay        string
	dynamicAdjustCount  int
	lastDynamicEvent    *DynamicAdjustEvent
	pendingDynamicEvent *DynamicAdjustEvent
}

// NewEngine 使用初始配置和当前时刻构建排程引擎。
func NewEngine(cfg Config, now time.Time) *Engine {
	norm := normalizeConfig(cfg)
	e := &Engine{
		cfg:   norm,
		tasks: make(map[string]*taskState, len(norm.Tasks)),
		order: make([]string, 0, len(norm.Tasks)),
	}
	for _, t := range norm.Tasks {
		ts := &taskState{
			cfg:     t,
			resetAt: now,
		}
		if !t.Enabled {
			tNow := now
			ts.disabledAt = &tNow
			freezeTask(ts, now)
		}
		e.tasks[t.ID] = ts
		e.order = append(e.order, t.ID)
	}
	return e
}

// Config 返回当前配置的深拷贝。
func (e *Engine) Config() Config {
	cp := e.cfg
	cp.Tasks = make([]TaskConfig, 0, len(e.order))
	for _, id := range e.order {
		if ts, ok := e.tasks[id]; ok {
			t := ts.cfg
			t.DailyTimes = append([]string(nil), t.DailyTimes...)
			cp.Tasks = append(cp.Tasks, t)
		}
	}
	return cp
}

// UpdateSettings 校验并更新全局设置；不会清空正在运行的任务进度。
func (e *Engine) UpdateSettings(s Settings) (Settings, error) {
	norm := normalizeSettings(s)
	if !IsValidSoundPreset(norm.SoundPreset) {
		return e.cfg.Settings, ErrInvalidSoundPreset
	}
	e.cfg.Settings = norm
	return norm, nil
}

// UpsertTask 新增或更新单个任务配置，尽可能保留既有倒计时进度（仅在调度周期变化时重置）。
func (e *Engine) UpsertTask(t TaskConfig, now time.Time) (TaskConfig, error) {
	norm, err := validateAndNormalizeTask(t)
	if err != nil {
		return TaskConfig{}, err
	}
	globallyFrozen := e.isGloballyFrozen()

	if existing, ok := e.tasks[norm.ID]; ok {
		norm.Builtin = existing.cfg.Builtin // 保护内置标志不被篡改
		scheduleChanged := existing.cfg.IntervalMinutes != norm.IntervalMinutes ||
			existing.cfg.ScheduleType != norm.ScheduleType ||
			!equalStringSlices(existing.cfg.DailyTimes, norm.DailyTimes)
		wasEnabled := existing.cfg.Enabled
		isNowEnabled := norm.Enabled

		existing.cfg = norm
		if scheduleChanged {
			existing.resetAt = now
			existing.triggered = false
			existing.preNotified = false
			existing.snoozed = false
			existing.snoozeCount = 0
			existing.dailyLastTrigger = ""
			existing.resetDuringLock = e.activeLock != nil
			clearTaskDynamic(existing)
			if !isNowEnabled {
				tNow := now
				existing.disabledAt = &tNow
				freezeTask(existing, now)
			} else {
				existing.disabledAt = nil
				if globallyFrozen {
					freezeTask(existing, now)
				} else {
					clearTaskFreeze(existing)
				}
			}
		} else if !wasEnabled && isNowEnabled {
			if existing.disabledAt != nil {
				dur := now.Sub(*existing.disabledAt)
				if dur > 0 {
					existing.resetAt = existing.resetAt.Add(dur)
				}
				existing.disabledAt = nil
			}
			if globallyFrozen {
				freezeTask(existing, now)
			} else {
				clearTaskFreeze(existing)
			}
		} else if wasEnabled && !isNowEnabled {
			tNow := now
			existing.disabledAt = &tNow
			freezeTask(existing, now)
		}
		e.syncCfgTasks()
		return norm, nil
	}

	if norm.ID == "" {
		norm.ID = fmt.Sprintf("custom-%d", now.UnixNano())
	}
	ts := &taskState{
		cfg:     norm,
		resetAt: now,
	}
	if !norm.Enabled {
		tNow := now
		ts.disabledAt = &tNow
		freezeTask(ts, now)
	} else if globallyFrozen {
		freezeTask(ts, now)
	}
	e.tasks[norm.ID] = ts
	e.order = append(e.order, norm.ID)
	e.syncCfgTasks()
	return norm, nil
}

// DeleteTask 删除自定义任务（内置任务返回 ErrBuiltinTaskProtected）。
func (e *Engine) DeleteTask(taskID string) error {
	ts, ok := e.tasks[taskID]
	if !ok {
		return ErrTaskNotFound
	}
	if ts.cfg.Builtin {
		return ErrBuiltinTaskProtected
	}
	delete(e.tasks, taskID)
	newOrder := make([]string, 0, len(e.order))
	for _, id := range e.order {
		if id != taskID {
			newOrder = append(newOrder, id)
		}
	}
	e.order = newOrder
	e.syncCfgTasks()
	return nil
}

// SetPaused 切换全局暂停/继续，零漂移冻结与补偿。
func (e *Engine) SetPaused(paused bool, now time.Time) {
	if paused && !e.paused {
		e.freezeAll(now)
		e.paused = true
		tNow := now
		e.pauseStart = &tNow
		return
	}
	if !paused && e.paused {
		if e.pauseStart != nil {
			dur := now.Sub(*e.pauseStart)
			keepFrozen := e.systemLocked || e.activeLock != nil || e.isIdle
			for _, ts := range e.tasks {
				if dur > 0 {
					ts.resetAt = ts.resetAt.Add(dur)
					if ts.disabledAt != nil {
						d := ts.disabledAt.Add(dur)
						ts.disabledAt = &d
					}
				}
				if ts.disabledAt == nil {
					if keepFrozen {
						freezeTask(ts, now)
					} else {
						clearTaskFreeze(ts)
					}
				}
			}
		}
		e.paused = false
		if !e.systemLocked {
			e.pauseStart = nil
		}
	}
}

// PauseTask 暂停单个启用中的任务。
func (e *Engine) PauseTask(taskID string, now time.Time) error {
	ts, ok := e.tasks[taskID]
	if !ok {
		return ErrTaskNotFound
	}
	if ts.cfg.Enabled && ts.disabledAt == nil {
		freezeTask(ts, now)
		tNow := now
		ts.disabledAt = &tNow
	}
	return nil
}

// ResumeTask 恢复单个被暂停的任务并补偿其暂停时长。
func (e *Engine) ResumeTask(taskID string, now time.Time) error {
	ts, ok := e.tasks[taskID]
	if !ok {
		return ErrTaskNotFound
	}
	if !ts.cfg.Enabled || ts.disabledAt == nil {
		return nil
	}
	dur := now.Sub(*ts.disabledAt)
	if dur > 0 {
		ts.resetAt = ts.resetAt.Add(dur)
	}
	ts.disabledAt = nil
	if e.isGloballyFrozen() {
		freezeTask(ts, now)
	} else {
		clearTaskFreeze(ts)
	}
	return nil
}

// ResetTask 重置单个任务倒计时与推迟计数。
// 若在锁屏期间重置，标记 resetDuringLock 避免退出锁屏时二次补偿延长下一轮计时。
func (e *Engine) ResetTask(taskID string, now time.Time) error {
	ts, ok := e.tasks[taskID]
	if !ok {
		return ErrTaskNotFound
	}
	e.resetOne(ts, now)
	return nil
}

// ResetAll 重置所有任务倒计时与推迟计数。
func (e *Engine) ResetAll(now time.Time) {
	for _, ts := range e.tasks {
		e.resetOne(ts, now)
	}
}

// RestoreDefaultTasks 将内置 3 项健康闹钟（久坐 40m/180s、喝水 60m/30s、护眼 20m/30s）
// 恢复为初始严格健康推荐排程配置并重置其倒计时；保留用户自行创建的自定义提醒与全局设置。
func (e *Engine) RestoreDefaultTasks(now time.Time) {
	defaults := DefaultTasks()
	builtinIDs := make(map[string]bool, len(defaults))
	newOrder := make([]string, 0, len(defaults)+len(e.order))

	for _, def := range defaults {
		builtinIDs[def.ID] = true
		ts, ok := e.tasks[def.ID]
		if !ok {
			ts = &taskState{cfg: def, resetAt: now}
			e.tasks[def.ID] = ts
		} else {
			ts.cfg = def
		}
		ts.disabledAt = nil
		ts.dailyLastTrigger = ""
		e.resetOne(ts, now)
		newOrder = append(newOrder, def.ID)
	}

	for _, id := range e.order {
		if builtinIDs[id] {
			continue
		}
		if _, ok := e.tasks[id]; ok {
			newOrder = append(newOrder, id)
		}
	}
	e.order = newOrder
	e.syncCfgTasks()
}

func (e *Engine) resetOne(ts *taskState, now time.Time) {
	ts.resetAt = now
	ts.resetDuringLock = e.activeLock != nil
	ts.triggered = false
	ts.preNotified = false
	ts.snoozed = false
	ts.snoozeCount = 0
	clearTaskDynamic(ts)
	if ts.disabledAt != nil {
		tNow := now
		ts.disabledAt = &tNow
		freezeTask(ts, now)
	} else if e.isGloballyFrozen() {
		freezeTask(ts, now)
	} else {
		clearTaskFreeze(ts)
	}
}

// SetSystemLocked 处理 Windows 系统锁屏（Win+L）与解锁事件。
func (e *Engine) SetSystemLocked(locked bool, now time.Time) {
	if locked && !e.systemLocked {
		e.freezeAll(now)
		e.systemLocked = true
		if e.pauseStart == nil {
			tNow := now
			e.pauseStart = &tNow
		}
		return
	}
	if !locked && e.systemLocked {
		var dur time.Duration
		if e.pauseStart != nil {
			dur = now.Sub(*e.pauseStart)
		}
		keepFrozen := e.paused || e.activeLock != nil || e.isIdle
		for _, ts := range e.tasks {
			if e.cfg.Settings.ResetOnIdle && ts.cfg.AutoResetOnIdle {
				ts.resetAt = now
				ts.triggered = false
				ts.preNotified = false
				ts.snoozed = false
				ts.snoozeCount = 0
				clearTaskDynamic(ts)
				if ts.disabledAt != nil {
					tNow := now
					ts.disabledAt = &tNow
					freezeTask(ts, now)
				} else if keepFrozen {
					freezeTask(ts, now)
				} else {
					clearTaskFreeze(ts)
				}
				continue
			}
			if dur > 0 {
				ts.resetAt = ts.resetAt.Add(dur)
				if ts.disabledAt != nil {
					d := ts.disabledAt.Add(dur)
					ts.disabledAt = &d
				}
			}
			if ts.disabledAt == nil {
				if keepFrozen {
					freezeTask(ts, now)
				} else {
					clearTaskFreeze(ts)
				}
			}
		}
		e.systemLocked = false
		if !e.paused {
			e.pauseStart = nil
		}
	}
}

// TriggerNow 立即手动触发某任务的休息锁屏（或 testMode=true 进行快速锁屏预览测试）。
func (e *Engine) TriggerNow(taskID string, testMode bool, overrideDurationSec int, now time.Time) (*ActiveLock, string, error) {
	if e.activeLock != nil {
		return e.buildActiveLock(), "", nil
	}
	var primary *taskState
	if taskID != "" {
		ts, ok := e.tasks[taskID]
		if !ok {
			return nil, "", ErrTaskNotFound
		}
		primary = ts
	} else {
		for _, id := range e.order {
			if ts, ok := e.tasks[id]; ok {
				primary = ts
				break
			}
		}
		if primary == nil {
			return nil, "", ErrTaskNotFound
		}
	}

	merged := []*taskState{primary}
	if !testMode && e.cfg.Settings.EnableMerge {
		merged = e.collectMergedTasks(primary, now)
	}
	lock := e.beginLockSession(primary, merged, testMode, overrideDurationSec, now)
	return lock, e.cfg.Settings.LockMediaMode, nil
}

// SnoozeActiveLock 推迟当前正在锁屏休息的任务（受最大推迟次数与强制休息策略严格约束）。
func (e *Engine) SnoozeActiveLock(now time.Time) ([]TaskConfig, int, error) {
	if e.activeLock == nil {
		return nil, 0, ErrNoActiveLock
	}
	sess := e.activeLock
	if sess.isTest {
		// 测试锁屏下推迟仅结束测试，受同样上限检查提示语义
		if sess.strictMode && !sess.allowStrictSnz {
			return nil, 0, ErrStrictSnoozeDisabled
		}
		if sess.maxSnoozeCount <= 0 {
			return nil, 0, ErrSnoozeDisabled
		}
		e.exitLockInternal(now, true)
		return nil, sess.snoozeMinutes, nil
	}

	if err := e.checkCanSnooze(sess); err != nil {
		return nil, 0, err
	}

	snoozeMin := sess.snoozeMinutes
	if snoozeMin <= 0 {
		snoozeMin = 5
	}
	snoozedTasks := make([]TaskConfig, 0, len(sess.mergedTaskIDs))
	snoozeDur := time.Duration(snoozeMin) * time.Minute

	for _, id := range sess.mergedTaskIDs {
		ts, ok := e.tasks[id]
		if !ok {
			continue
		}
		ts.resetAt = now.Add(snoozeDur)
		ts.resetDuringLock = false
		ts.triggered = false
		ts.preNotified = false
		ts.snoozed = true
		ts.snoozeCount++
		snoozedTasks = append(snoozedTasks, ts.cfg)
	}

	e.exitLockInternal(now, true)
	return snoozedTasks, snoozeMin, nil
}

// CompleteActiveLock 在休息倒计时归零后确认完成休息并退出锁屏。
func (e *Engine) CompleteActiveLock(now time.Time) ([]TaskConfig, int, error) {
	if e.activeLock == nil {
		return nil, 0, ErrNoActiveLock
	}
	if e.activeLock.remainingSec > 0 && !e.activeLock.waitingConfirm {
		return nil, 0, ErrLockCountdownRunning
	}
	dur := e.lastCompletedDuration()
	completed, _ := e.finishLockAsCompleted(now, true)
	return completed, dur, nil
}

// EmergencyUnlock 紧急解锁（长按 3 秒触发）：
// 强制休息模式（strictMode=true）下后端直接拒绝，返回 ErrForcedRestActive！
func (e *Engine) EmergencyUnlock(now time.Time) ([]TaskConfig, int, error) {
	if e.activeLock == nil {
		return nil, 0, ErrNoActiveLock
	}
	if e.activeLock.strictMode {
		return nil, 0, ErrForcedRestActive
	}
	dur := int(now.Sub(e.activeLock.startedAt).Seconds())
	if dur < 0 {
		dur = 0
	}
	tasks, _ := e.finishLockAsCompleted(now, false)
	return tasks, dur, nil
}

// ForceAbortLock 应用关闭时的紧急清理路径（仅限 Shutdown 兜底，不暴露给前端 API）。
func (e *Engine) ForceAbortLock(now time.Time) {
	if e.activeLock != nil {
		e.exitLockInternal(now, false)
	}
}

// SetKeyboardLocked 更新当前锁屏会话是否已由 Windows 底层钩子锁死键盘。
func (e *Engine) SetKeyboardLocked(locked bool) {
	if e.activeLock != nil {
		e.activeLock.keyboardLocked = locked
	}
}

// ActiveLockView 返回当前锁屏视图副本（未锁屏返回 nil）。
func (e *Engine) ActiveLockView() *ActiveLock {
	if e.activeLock == nil {
		return nil
	}
	return e.buildActiveLock()
}

// Tick 推进 1 秒时钟：检查锁屏倒计时、空闲检测、提前预告与到点触发。
func (e *Engine) Tick(now time.Time, idleSeconds int) TickEffect {
	var fx TickEffect
	e.idleSeconds = idleSeconds

	// 1. 若当前正在锁屏休息，驱动后端权威锁屏倒计时。
	if e.activeLock != nil {
		rem := int(e.activeLock.endsAt.Sub(now).Seconds())
		if e.activeLock.endsAt.After(now) && e.activeLock.endsAt.Sub(now)%time.Second > 0 {
			rem++
		}
		if rem < 0 {
			rem = 0
		}
		e.activeLock.remainingSec = rem
		if rem <= 0 {
			if e.cfg.Settings.AutoUnlock {
				dur := e.activeLock.totalSec
				completed, dynEv := e.finishLockAsCompleted(now, true)
				e.pendingDynamicEvent = nil
				fx.LockCompleted = true
				fx.CompletedTasks = completed
				fx.CompletedDurSec = dur
				fx.DynamicAdjust = dynEv
				return fx
			}
			e.activeLock.waitingConfirm = true
		}
		fx.LockTicked = e.buildActiveLock()
		return fx
	}

	// 2. 全局暂停或系统锁屏时不推进计时。
	if e.paused || e.systemLocked {
		return fx
	}

	// 3. 空闲检测（仅当启用 ResetOnIdle 且阈值 > 0）。
	if e.cfg.Settings.ResetOnIdle && e.cfg.Settings.IdleThresholdSec > 0 {
		isNowIdle := idleSeconds >= e.cfg.Settings.IdleThresholdSec
		if isNowIdle && !e.isIdle {
			e.isIdle = true
			tNow := now
			e.idleStart = &tNow
			for _, ts := range e.tasks {
				if !ts.cfg.Enabled {
					continue
				}
				if ts.cfg.AutoResetOnIdle {
					ts.resetAt = now
					ts.triggered = false
					ts.preNotified = false
					ts.snoozed = false
					ts.snoozeCount = 0
					clearTaskDynamic(ts)
				}
				freezeTask(ts, now)
			}
			return fx
		}
		if !isNowIdle && e.isIdle {
			var idleDur int
			if e.idleStart != nil {
				idleDur = int(now.Sub(*e.idleStart).Seconds())
			}
			var resetNames []string
			for _, id := range e.order {
				ts := e.tasks[id]
				if ts == nil {
					continue
				}
				if ts.cfg.Enabled && ts.cfg.AutoResetOnIdle {
					ts.resetAt = now
					ts.triggered = false
					ts.preNotified = false
					ts.snoozed = false
					ts.snoozeCount = 0
					clearTaskDynamic(ts)
					resetNames = append(resetNames, ts.cfg.Title)
					if ts.disabledAt != nil {
						tNow := now
						ts.disabledAt = &tNow
						freezeTask(ts, now)
					}
				}
				if ts.disabledAt == nil {
					clearTaskFreeze(ts)
				}
			}
			e.isIdle = false
			e.idleStart = nil
			if len(resetNames) > 0 {
				fx.IdleReset = &IdleResetEvent{
					IdleSeconds: idleDur,
					ResetTasks:  resetNames,
				}
			}
		}
	} else if e.isIdle {
		// 用户在空闲期间关闭了空闲检测：平滑解冻
		e.isIdle = false
		e.idleStart = nil
		for _, ts := range e.tasks {
			if ts.disabledAt == nil {
				clearTaskFreeze(ts)
			}
		}
	}

	if e.isIdle {
		return fx
	}

	// 4. 活跃工作时长累计（每满 60 秒向持久化汇报一次，减少 SQLite 写频率）。
	day := now.Format("2006-01-02")
	if e.workAccumDay != "" && e.workAccumDay != day {
		if e.workAccumSec > 0 {
			fx.WorkDeltaSec = e.workAccumSec
			fx.WorkDay = e.workAccumDay
			e.workAccumSec = 0
		}
	}
	e.workAccumDay = day
	e.workAccumSec++
	if e.workAccumSec >= 60 {
		fx.WorkDeltaSec = e.workAccumSec
		fx.WorkDay = day
		e.workAccumSec = 0
	}

	// 5. 逐任务检查提前预告与到点触发。
	var duePrimary *taskState
	for _, id := range e.order {
		ts := e.tasks[id]
		if ts == nil || !ts.cfg.Enabled || ts.disabledAt != nil {
			continue
		}

		// 检查是否到点
		due := false
		if ts.snoozed {
			if !now.Before(ts.resetAt) {
				due = true
				ts.snoozed = false
			}
		} else if isDailyTask(ts.cfg) {
			if key, ok := currentDailyTriggerKey(ts.cfg, now); ok && ts.dailyLastTrigger != key {
				due = true
				ts.dailyLastTrigger = key
			}
		} else if !ts.triggered {
			rem, _, _ := calcCountdown(ts, now, true)
			if rem <= 0 {
				due = true
			}
		}

		if due {
			ts.triggered = true
			if duePrimary == nil {
				duePrimary = ts
			}
			continue
		}

		// 检查提前预告（未触发且距离到期 <= preNotifySec）
		if ts.cfg.PreNotifySec > 0 && !ts.preNotified {
			rem, _, _ := calcCountdown(ts, now, true)
			if rem > 0 && rem <= ts.cfg.PreNotifySec {
				ts.preNotified = true
				fx.PreNotifications = append(fx.PreNotifications, PreNotifyEvent{
					TaskID:           ts.cfg.ID,
					Title:            ts.cfg.Title,
					Desc:             ts.cfg.Desc,
					RemainingSeconds: rem,
				})
			}
		}
	}

	// 6. 有到点任务 → 合并临近任务并直接进入锁屏休息态。
	if duePrimary != nil {
		merged := []*taskState{duePrimary}
		if e.cfg.Settings.EnableMerge {
			merged = e.collectMergedTasks(duePrimary, now)
		}
		lock := e.beginLockSession(duePrimary, merged, false, 0, now)
		fx.LockStarted = lock
		fx.PauseMediaMode = e.cfg.Settings.LockMediaMode
		fx.PlaySound = e.cfg.Settings.SoundEnabled
	}

	return fx
}

// Runtimes 返回按配置顺序排列的各任务实时倒计时快照。
func (e *Engine) Runtimes(now time.Time) []TaskRuntime {
	frozenNow := e.effectiveRuntimeNow(now)
	globallyFrozen := e.isGloballyFrozen()
	previewMap, previewSource, _ := e.previewNextDynamicAdjustments(now)

	out := make([]TaskRuntime, 0, len(e.order))
	for _, id := range e.order {
		ts := e.tasks[id]
		if ts == nil {
			continue
		}
		effectiveNow := frozenNow
		if ts.disabledAt != nil {
			effectiveNow = *ts.disabledAt
		}
		taskFrozen := globallyFrozen || ts.disabledAt != nil

		var rem, total, snoozeRem int
		if taskFrozen && ts.frozenRemaining != nil && ts.frozenTotal != nil {
			rem = *ts.frozenRemaining
			total = *ts.frozenTotal
			if ts.snoozed {
				snoozeRem = rem
			}
		} else {
			rem, total, snoozeRem = calcCountdown(ts, effectiveNow, !taskFrozen)
		}

		nextAt := ""
		if ts.cfg.Enabled && !taskFrozen && rem > 0 {
			nextAt = now.Add(time.Duration(rem) * time.Second).Format("15:04")
		}
		previewAdd := 0
		previewSrc := ""
		if adj, ok := previewMap[ts.cfg.ID]; ok && adj.AddedSec > 0 {
			previewAdd = adj.AddedSec
			previewSrc = previewSource
		}
		out = append(out, TaskRuntime{
			ID:                   ts.cfg.ID,
			RemainingSec:         rem,
			TotalSec:             total,
			Enabled:              ts.cfg.Enabled,
			TaskPaused:           ts.cfg.Enabled && ts.disabledAt != nil,
			Snoozed:              ts.snoozed,
			SnoozeRemaining:      snoozeRem,
			SnoozeCount:          ts.snoozeCount,
			NextTriggerAt:        nextAt,
			DynamicShiftSec:      ts.dynamicShiftSec,
			DynamicShiftCount:    ts.dynamicShiftCount,
			DynamicReason:        ts.dynamicReason,
			DynamicPreviewAddSec: previewAdd,
			DynamicPreviewSource: previewSrc,
		})
	}
	return out
}

func (e *Engine) effectiveRuntimeNow(now time.Time) time.Time {
	if e.paused || e.systemLocked {
		if e.pauseStart != nil {
			return *e.pauseStart
		}
	} else if e.activeLock != nil {
		if e.lockStart != nil {
			return *e.lockStart
		}
	} else if e.isIdle {
		if e.idleStart != nil {
			return *e.idleStart
		}
	}
	return now
}

// ---------------------------------------------------------------------------
// 内部辅助函数
// ---------------------------------------------------------------------------

func (e *Engine) isGloballyFrozen() bool {
	return e.paused || e.systemLocked || e.activeLock != nil || e.isIdle
}

func (e *Engine) freezeAll(now time.Time) {
	for _, ts := range e.tasks {
		freezeTask(ts, now)
	}
}

func (e *Engine) collectMergedTasks(primary *taskState, now time.Time) []*taskState {
	merged := []*taskState{primary}
	threshold := e.cfg.Settings.MergeThresholdSec
	if threshold <= 0 {
		return merged
	}
	for _, id := range e.order {
		ts := e.tasks[id]
		if ts == nil || ts.cfg.ID == primary.cfg.ID || !ts.cfg.Enabled || ts.disabledAt != nil {
			continue
		}
		rem, _, _ := calcCountdown(ts, now, true)
		if rem <= threshold {
			ts.triggered = true
			ts.snoozed = false
			merged = append(merged, ts)
		}
	}
	return merged
}

func (e *Engine) beginLockSession(primary *taskState, merged []*taskState, isTest bool, overrideDur int, now time.Time) *ActiveLock {
	e.freezeAll(now)
	tNow := now
	e.lockStart = &tNow
	e.sessionSeq++

	dur := primary.cfg.LockDurationSec
	ids := make([]string, 0, len(merged))
	titles := make([]string, 0, len(merged))
	maxSnoozeUsed := primary.snoozeCount
	for _, ts := range merged {
		ids = append(ids, ts.cfg.ID)
		titles = append(titles, ts.cfg.Title)
		if ts.cfg.LockDurationSec > dur {
			dur = ts.cfg.LockDurationSec
		}
		if ts.snoozeCount > maxSnoozeUsed {
			maxSnoozeUsed = ts.snoozeCount
		}
	}
	if overrideDur > 0 {
		dur = overrideDur
	}
	if dur < 5 {
		dur = 5
	}

	title := strings.Join(titles, " + ")
	desc := primary.cfg.Desc
	if len(merged) > 1 {
		desc = fmt.Sprintf("已合并 %d 项临近健康提醒，一并放松身心", len(merged))
	}
	bgURL := ""
	if strings.TrimSpace(e.cfg.Settings.LockBgImagePath) != "" {
		bgURL = fmt.Sprintf("%s?v=%d", AssetBgPath, now.UnixNano())
	}

	e.activeLock = &lockSession{
		id:             fmt.Sprintf("lock-%d-%d", now.Unix(), e.sessionSeq),
		primaryTaskID:  primary.cfg.ID,
		mergedTaskIDs:  ids,
		title:          title,
		desc:           desc,
		icon:           primary.cfg.Icon,
		totalSec:       dur,
		remainingSec:   dur,
		strictMode:     e.cfg.Settings.StrictMode,
		allowStrictSnz: e.cfg.Settings.AllowStrictSnooze,
		maxSnoozeCount: e.cfg.Settings.MaxSnoozeCount,
		snoozeMinutes:  primary.cfg.SnoozeMinutes,
		currentSnooze:  maxSnoozeUsed,
		startedAt:      now,
		endsAt:         now.Add(time.Duration(dur) * time.Second),
		bgImageURL:     bgURL,
		isTest:         isTest,
	}
	return e.buildActiveLock()
}

func (e *Engine) lastCompletedDuration() int {
	if e.activeLock != nil {
		return e.activeLock.totalSec
	}
	return 0
}

func (e *Engine) finishLockAsCompleted(now time.Time, applyDynamic bool) ([]TaskConfig, *DynamicAdjustEvent) {
	sess := e.activeLock
	if sess == nil {
		return nil, nil
	}
	completed := make([]TaskConfig, 0, len(sess.mergedTaskIDs))
	completedIDs := make(map[string]bool, len(sess.mergedTaskIDs))
	if !sess.isTest {
		for _, id := range sess.mergedTaskIDs {
			ts, ok := e.tasks[id]
			if !ok {
				continue
			}
			completed = append(completed, ts.cfg)
			completedIDs[id] = true
			e.resetOne(ts, now)
		}
	}
	triggerTitle := sess.title
	restDur := sess.totalSec
	isTest := sess.isTest

	e.exitLockInternal(now, false)

	var dynEv *DynamicAdjustEvent
	if !isTest && applyDynamic && len(completedIDs) > 0 {
		dynEv = e.applyDynamicSpacing(completedIDs, triggerTitle, restDur, now)
	}
	return completed, dynEv
}

func (e *Engine) exitLockInternal(now time.Time, snoozed bool) {
	var lockDur time.Duration
	if e.lockStart != nil {
		lockDur = now.Sub(*e.lockStart)
		if lockDur < 0 {
			lockDur = 0
		}
	}
	e.activeLock = nil
	e.lockStart = nil

	keepFrozen := e.paused || e.systemLocked || e.isIdle
	for _, ts := range e.tasks {
		if ts.snoozed {
			ts.resetDuringLock = false
			if ts.disabledAt == nil && !keepFrozen {
				clearTaskFreeze(ts)
			}
			continue
		}
		if !ts.resetDuringLock {
			ts.resetAt = ts.resetAt.Add(lockDur)
			if ts.disabledAt != nil {
				d := ts.disabledAt.Add(lockDur)
				ts.disabledAt = &d
			}
		} else if ts.disabledAt != nil {
			d := ts.resetAt
			ts.disabledAt = &d
		}
		ts.resetDuringLock = false
		if ts.disabledAt == nil {
			if keepFrozen {
				freezeTask(ts, now)
			} else {
				clearTaskFreeze(ts)
			}
		}
	}
}

func (e *Engine) checkCanSnooze(sess *lockSession) error {
	if sess.strictMode && !sess.allowStrictSnz {
		return ErrStrictSnoozeDisabled
	}
	if sess.maxSnoozeCount <= 0 {
		return ErrSnoozeDisabled
	}
	for _, id := range sess.mergedTaskIDs {
		if ts, ok := e.tasks[id]; ok {
			if ts.snoozeCount >= sess.maxSnoozeCount {
				return ErrSnoozeLimitReached
			}
		}
	}
	return nil
}

func (e *Engine) buildActiveLock() *ActiveLock {
	sess := e.activeLock
	if sess == nil {
		return nil
	}
	canSnooze := true
	hint := ""
	if err := e.checkCanSnooze(sess); err != nil {
		canSnooze = false
		hint = err.Error()
	}
	planned := e.planDynamicForActiveLock(sess)
	if planned == nil {
		planned = []DynamicAdjustmentItem{}
	}
	return &ActiveLock{
		SessionID:                 sess.id,
		PrimaryTaskID:             sess.primaryTaskID,
		MergedTaskIDs:             append([]string(nil), sess.mergedTaskIDs...),
		Title:                     sess.title,
		Desc:                      sess.desc,
		Icon:                      sess.icon,
		TotalSec:                  sess.totalSec,
		RemainingSec:              sess.remainingSec,
		StrictMode:                sess.strictMode,
		KeyboardLocked:            sess.keyboardLocked,
		WaitingConfirm:            sess.waitingConfirm,
		CanSnooze:                 canSnooze,
		SnoozeBlockedHint:         hint,
		SnoozeMinutes:             sess.snoozeMinutes,
		CurrentSnooze:             sess.currentSnooze,
		MaxSnoozeCount:            sess.maxSnoozeCount,
		BgImageURL:                sess.bgImageURL,
		StartedAt:                 sess.startedAt.Unix(),
		PlannedDynamicAdjustments: planned,
	}
}

func (e *Engine) syncCfgTasks() {
	list := make([]TaskConfig, 0, len(e.order))
	for _, id := range e.order {
		if ts, ok := e.tasks[id]; ok {
			list = append(list, ts.cfg)
		}
	}
	e.cfg.Tasks = list
}

func freezeTask(ts *taskState, now time.Time) {
	if !ts.cfg.Enabled && ts.disabledAt == nil {
		tNow := now
		ts.disabledAt = &tNow
	}
	if ts.disabledAt == nil && !ts.snoozed && isDailyTask(ts.cfg) {
		ts.resetAt = now.Add(time.Duration(dailyRemainingSeconds(ts.cfg, now)) * time.Second)
	}
	eff := now
	if ts.disabledAt != nil {
		eff = *ts.disabledAt
	}
	rem, total, _ := calcCountdown(ts, eff, false)
	ts.frozenRemaining = &rem
	ts.frozenTotal = &total
}

func clearTaskFreeze(ts *taskState) {
	ts.frozenRemaining = nil
	ts.frozenTotal = nil
}

func clearTaskDynamic(ts *taskState) {
	ts.dynamicShiftSec = 0
	ts.dynamicShiftCount = 0
	ts.dynamicReason = ""
}

func calcCountdown(ts *taskState, effNow time.Time, liveDaily bool) (remaining, total, snoozeRem int) {
	isDaily := isDailyTask(ts.cfg)
	if isDaily {
		total = 24 * 3600
	} else {
		total = ts.cfg.IntervalMinutes * 60
		if total < 60 {
			total = 60
		}
	}

	if ts.snoozed {
		diff := int(ts.resetAt.Sub(effNow).Seconds())
		if diff < 0 {
			diff = 0
		}
		snoozeTotal := ts.cfg.SnoozeMinutes * 60
		if snoozeTotal < diff {
			snoozeTotal = diff
		}
		if snoozeTotal < 1 {
			snoozeTotal = 1
		}
		return diff, snoozeTotal, diff
	}

	if isDaily {
		if liveDaily {
			return dailyRemainingSeconds(ts.cfg, effNow), total, 0
		}
		diff := int(ts.resetAt.Sub(effNow).Seconds())
		if diff < 0 {
			diff = 0
		}
		return diff, total, 0
	}

	if ts.resetAt.After(effNow) {
		wait := int(ts.resetAt.Sub(effNow).Seconds())
		return total + wait, total, 0
	}
	elapsed := int(effNow.Sub(ts.resetAt).Seconds())
	rem := total - elapsed
	if rem < 0 {
		rem = 0
	}
	return rem, total, 0
}

func isDailyTask(t TaskConfig) bool {
	return t.ScheduleType == ScheduleDaily && len(t.DailyTimes) > 0
}

// ParseDailyTime 解析并校验 HH:mm（00:00–23:59）。
func ParseDailyTime(raw string) (int, int, bool) {
	trimmed := strings.TrimSpace(raw)
	parts := strings.Split(trimmed, ":")
	if len(parts) != 2 {
		return 0, 0, false
	}
	h, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, 0, false
	}
	return h, m, true
}

func currentDailyTriggerKey(t TaskConfig, now time.Time) (string, bool) {
	if !isDailyTask(t) {
		return "", false
	}
	for _, v := range t.DailyTimes {
		h, m, ok := ParseDailyTime(v)
		if ok && now.Hour() == h && now.Minute() == m {
			return fmt.Sprintf("%s:%02d:%02d", now.Format("2006-01-02"), h, m), true
		}
	}
	return "", false
}

func dailyRemainingSeconds(t TaskConfig, now time.Time) int {
	nowSec := now.Hour()*3600 + now.Minute()*60 + now.Second()
	best := -1
	for _, v := range t.DailyTimes {
		h, m, ok := ParseDailyTime(v)
		if !ok {
			continue
		}
		target := h*3600 + m*60
		rem := target - nowSec
		if rem < 0 {
			rem += 24 * 3600
		}
		if best < 0 || rem < best {
			best = rem
		}
	}
	if best < 0 {
		return t.IntervalMinutes * 60
	}
	return best
}

func normalizeConfig(cfg Config) Config {
	cfg.Settings = normalizeSettings(cfg.Settings)
	if len(cfg.Tasks) == 0 {
		cfg.Tasks = DefaultTasks()
		return cfg
	}
	seen := make(map[string]bool, len(cfg.Tasks))
	out := make([]TaskConfig, 0, len(cfg.Tasks))
	for _, t := range cfg.Tasks {
		nt, err := validateAndNormalizeTask(t)
		if err != nil {
			continue
		}
		if nt.ID == "" || seen[nt.ID] {
			continue
		}
		seen[nt.ID] = true
		out = append(out, nt)
	}
	if len(out) == 0 {
		cfg.Tasks = DefaultTasks()
	} else {
		cfg.Tasks = out
	}
	return cfg
}

func normalizeSettings(s Settings) Settings {
	s.LockMediaMode = NormalizeMediaMode(s.LockMediaMode)
	s.DynamicSpacingStrategy = NormalizeDynamicStrategy(s.DynamicSpacingStrategy)
	if s.MaxSnoozeCount < 0 {
		s.MaxSnoozeCount = 0
	}
	if s.MaxSnoozeCount > 10 {
		s.MaxSnoozeCount = 10
	}
	if s.MergeThresholdSec < 10 {
		s.MergeThresholdSec = 10
	}
	if s.MergeThresholdSec > 600 {
		s.MergeThresholdSec = 600
	}
	if s.IdleThresholdSec < 60 {
		s.IdleThresholdSec = 60
	}
	if s.IdleThresholdSec > 3600 {
		s.IdleThresholdSec = 3600
	}
	if !IsValidSoundPreset(s.SoundPreset) {
		s.SoundPreset = SoundPresetChime
	}
	if s.SoundVolume < 0 {
		s.SoundVolume = 0
	}
	if s.SoundVolume > 100 {
		s.SoundVolume = 100
	}
	s.CustomSoundPath = strings.TrimSpace(s.CustomSoundPath)
	s.LockBgImagePath = strings.TrimSpace(s.LockBgImagePath)
	return s
}

func validateAndNormalizeTask(t TaskConfig) (TaskConfig, error) {
	t.ID = strings.TrimSpace(t.ID)
	t.Title = strings.TrimSpace(t.Title)
	if t.Title == "" {
		return t, ErrInvalidTaskTitle
	}
	t.Desc = strings.TrimSpace(t.Desc)
	if t.Icon == "" {
		t.Icon = "custom"
	}
	if t.ScheduleType != ScheduleDaily {
		t.ScheduleType = ScheduleInterval
	}
	if t.IntervalMinutes < 1 {
		t.IntervalMinutes = 1
	}
	if t.IntervalMinutes > 720 {
		t.IntervalMinutes = 720
	}
	if t.LockDurationSec < 5 {
		t.LockDurationSec = 5
	}
	if t.LockDurationSec > 600 {
		t.LockDurationSec = 600
	}
	if t.PreNotifySec < 0 {
		t.PreNotifySec = 0
	}
	if t.PreNotifySec > 60 {
		t.PreNotifySec = 60
	}
	if t.SnoozeMinutes < 1 {
		t.SnoozeMinutes = 1
	}
	if t.SnoozeMinutes > 60 {
		t.SnoozeMinutes = 60
	}

	if t.ScheduleType == ScheduleDaily {
		cleaned := make([]string, 0, len(t.DailyTimes))
		seen := make(map[string]bool)
		for _, raw := range t.DailyTimes {
			raw = strings.TrimSpace(raw)
			if raw == "" {
				continue
			}
			h, m, ok := ParseDailyTime(raw)
			if !ok {
				return t, ErrInvalidDailyTime
			}
			canon := fmt.Sprintf("%02d:%02d", h, m)
			if !seen[canon] {
				seen[canon] = true
				cleaned = append(cleaned, canon)
			}
		}
		if len(cleaned) == 0 {
			return t, ErrInvalidDailyTime
		}
		sort.Strings(cleaned)
		t.DailyTimes = cleaned
	} else {
		t.DailyTimes = []string{}
	}
	return t, nil
}

func equalStringSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
