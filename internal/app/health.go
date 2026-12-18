package app

import (
	"context"
	"fmt"
	"sync"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/yezihack/baili-work/internal/health"
	"github.com/yezihack/baili-work/internal/winui"
)

// ---------------------------------------------------------------------------
// 健康管理模块 Wails 绑定 API 与事件编排
// ---------------------------------------------------------------------------

func (a *App) healthService() (*health.Service, error) {
	if a.healthSvc == nil {
		return nil, fmt.Errorf("健康管理模块尚未加载；若刚在基础设置中开启，请重启应用生效")
	}
	return a.healthSvc, nil
}

// startHealthService 注册事件桥接并启动后台 1 秒精度计时循环。
func (a *App) startHealthService() {
	if a.healthSvc == nil || a.ctx == nil {
		return
	}
	a.ensureNotificationsInit()
	var (
		preLockWindowMu sync.Mutex
		preLockWindow   winui.MainWindowSnapshot
	)
	a.healthSvc.SetHooks(health.EventHooks{
		OnStateUpdate: func(snap health.Snapshot) {
			if a.ctx != nil {
				wailsruntime.EventsEmit(a.ctx, "health:state", snap)
			}
		},
		OnPreNotify: func(ev health.PreNotifyEvent) {
			if a.ctx == nil {
				return
			}
			wailsruntime.EventsEmit(a.ctx, "health:pre-notify", ev)
			snap := a.healthSvc.Snapshot()
			if snap.Config.Settings.PreNotifyToast {
				noticeTitle, noticeBody := localizedHealthPreNotify(a.currentLocale(), ev.Title, ev.RemainingSeconds)
				_ = wailsruntime.SendNotification(a.ctx, wailsruntime.NotificationOptions{
					ID:    fmt.Sprintf("health-pre-%s", ev.TaskID),
					Title: noticeTitle,
					Body:  noticeBody,
				})
			}
		},
		OnLockStart: func(lock health.ActiveLock) {
			if a.ctx != nil {
				wailsruntime.EventsEmit(a.ctx, "health:lock-start", lock)
			}
		},
		OnLockTick: func(lock health.ActiveLock) {
			if a.ctx != nil {
				wailsruntime.EventsEmit(a.ctx, "health:lock-tick", lock)
			}
		},
		OnLockEnd: func() {
			if a.ctx != nil {
				// 先让前端卸载全屏覆层，再由 Wails 自身退出全屏恢复锁屏前的窗口几何/样式。
				// 必须走 Wails 的 WindowFullscreen/WindowUnfullscreen 对称 API，
				// 否则 Wails 内部 isFullscreen 状态与 WebView2 尺寸不同步会出现黑屏。
				wailsruntime.EventsEmit(a.ctx, "health:lock-end", true)
				wailsruntime.WindowUnfullscreen(a.ctx)
				// 按锁屏前记录的主窗口状态收尾：托盘隐藏的仍回托盘，任务栏可见的保持原样。
				preLockWindowMu.Lock()
				prev := preLockWindow
				preLockWindow = winui.MainWindowSnapshot{}
				preLockWindowMu.Unlock()
				applyLockEndWindowState(a.ctx, prev)
			}
		},
		OnDynamicAdjust: func(ev health.DynamicAdjustEvent) {
			if a.ctx != nil {
				wailsruntime.EventsEmit(a.ctx, "health:dynamic-adjust", ev)
			}
		},
		OnIdleReset: func(ev health.IdleResetEvent) {
			if a.ctx != nil {
				wailsruntime.EventsEmit(a.ctx, "health:idle-reset", ev)
			}
		},
		OnPauseLocalMedia: func(mode string) {
			if a.ctx != nil {
				wailsruntime.EventsEmit(a.ctx, "health:pause-local-media", mode)
			}
		},
		OnShowWindow: func() {
			if a.ctx != nil {
				// 在唤出/全屏主窗口之前记录其原始显示状态，供锁屏结束后按原样恢复。
				preLockWindowMu.Lock()
				preLockWindow = winui.CaptureMainWindowState()
				preLockWindowMu.Unlock()
				wailsruntime.WindowUnminimise(a.ctx)
				wailsruntime.WindowShow(a.ctx)
				// 主屏锁屏覆层由前端全屏组件承载，用 Wails 原生全屏 API 让主窗口铺满主屏；
				// 原生锁屏层不再接管主窗口，退出时由 OnLockEnd 对称恢复。
				wailsruntime.WindowFullscreen(a.ctx)
				// 工作台此前隐藏到托盘时，Wails WindowShow 内部的 SetForegroundWindow 会被
				// Windows 前台锁拦截，锁屏窗口虽已是全屏尺寸却停在其它前台应用后面
				// （用户看到“锁屏开始时没有全屏”）。复用托盘唤醒的 AttachThreadInput
				// 置前流程，确保锁屏窗口真正盖住屏幕并拿到焦点。
				winui.BringMainWindowToFront()
			}
		},
		OnLogRecorded: func(kind string) {
			if kind == health.LogKindCompleted || kind == health.LogKindSnoozed {
				a.evaluateBadges()
			}
		},
	})
	a.healthSvc.Start()
}

// lockEndWindowAction 是锁屏结束后对主窗口的收尾动作，由锁屏前记录的显示状态决定。
type lockEndWindowAction int

const (
	lockEndWindowKeep lockEndWindowAction = iota
	lockEndWindowHideToTray
	lockEndWindowMinimise
	lockEndWindowMaximise
)

// decideLockEndWindowAction 依据锁屏前的主窗口状态推导解锁后的动作：
//   - 锁屏前已隐藏到托盘 → 保持托盘隐藏，不弹出主窗口；
//   - 锁屏前在任务栏可见 → 保持原有的普通/最小化/最大化状态；
//   - 没有有效快照（非 Windows 平台等）→ 不做额外操作。
//
// 注意：最大化后隐藏到托盘的窗口同时带有 WS_MAXIMIZE 与不可见，必须先判 !Visible。
func decideLockEndWindowAction(prev winui.MainWindowSnapshot) lockEndWindowAction {
	if !prev.Valid {
		return lockEndWindowKeep
	}
	switch {
	case !prev.Visible:
		return lockEndWindowHideToTray
	case prev.Iconic:
		return lockEndWindowMinimise
	case prev.Zoomed:
		return lockEndWindowMaximise
	default:
		return lockEndWindowKeep
	}
}

// applyLockEndWindowState 在 Wails 退出全屏恢复几何/样式之后，再按动作恢复主窗口显示状态。
func applyLockEndWindowState(ctx context.Context, prev winui.MainWindowSnapshot) {
	switch decideLockEndWindowAction(prev) {
	case lockEndWindowHideToTray:
		wailsruntime.WindowHide(ctx)
	case lockEndWindowMinimise:
		wailsruntime.WindowMinimise(ctx)
	case lockEndWindowMaximise:
		wailsruntime.WindowMaximise(ctx)
	}
}

// stopHealthService 在关闭工作台库前安全停机并无条件卸载任何键盘钩子与副屏遮罩。
func (a *App) stopHealthService() {
	if a.healthSvc != nil {
		if err := a.healthSvc.Close(); err != nil {
			a.log.Warn().Err(err).Msg("关闭健康管理服务失败")
		}
	}
}

// IsHealthLockActive 供窗口关闭拦截使用：锁屏休息期间禁止关闭或隐藏主窗口。
func (a *App) IsHealthLockActive() bool {
	return a.healthSvc != nil && a.healthSvc.IsLockActive()
}

// HealthGetSnapshot 获取健康管理模块完整实时快照。
func (a *App) HealthGetSnapshot() (*health.Snapshot, error) {
	svc, err := a.healthService()
	if err != nil {
		return nil, err
	}
	snap := svc.Snapshot()
	return &snap, nil
}

// HealthUpdateSettings 保存并应用全局健康设置（强制休息、媒体处理、最大推迟次数、提示音等）。
func (a *App) HealthUpdateSettings(settings health.Settings) (*health.Snapshot, error) {
	svc, err := a.healthService()
	if err != nil {
		return nil, err
	}
	snap, err := svc.UpdateSettings(settings)
	if err != nil {
		return nil, err
	}
	return &snap, nil
}

// HealthSaveTask 新增或更新单个健康提醒任务。
func (a *App) HealthSaveTask(task health.TaskConfig) (*health.Snapshot, error) {
	svc, err := a.healthService()
	if err != nil {
		return nil, err
	}
	snap, err := svc.SaveTask(task)
	if err != nil {
		return nil, err
	}
	return &snap, nil
}

// HealthDeleteTask 删除自定义健康提醒任务（内置任务不可删除）。
func (a *App) HealthDeleteTask(taskID string) (*health.Snapshot, error) {
	svc, err := a.healthService()
	if err != nil {
		return nil, err
	}
	snap, err := svc.DeleteTask(taskID)
	if err != nil {
		return nil, err
	}
	return &snap, nil
}

// HealthSetPaused 切换全局暂停/继续。
func (a *App) HealthSetPaused(paused bool) (*health.Snapshot, error) {
	svc, err := a.healthService()
	if err != nil {
		return nil, err
	}
	snap := svc.SetPaused(paused)
	return &snap, nil
}

// HealthPauseTask 暂停单个健康任务。
func (a *App) HealthPauseTask(taskID string) (*health.Snapshot, error) {
	svc, err := a.healthService()
	if err != nil {
		return nil, err
	}
	snap, err := svc.PauseTask(taskID)
	if err != nil {
		return nil, err
	}
	return &snap, nil
}

// HealthResumeTask 恢复单个健康任务。
func (a *App) HealthResumeTask(taskID string) (*health.Snapshot, error) {
	svc, err := a.healthService()
	if err != nil {
		return nil, err
	}
	snap, err := svc.ResumeTask(taskID)
	if err != nil {
		return nil, err
	}
	return &snap, nil
}

// HealthResetTask 重置单个任务倒计时。
func (a *App) HealthResetTask(taskID string) (*health.Snapshot, error) {
	svc, err := a.healthService()
	if err != nil {
		return nil, err
	}
	snap, err := svc.ResetTask(taskID)
	if err != nil {
		return nil, err
	}
	return &snap, nil
}

// HealthResetAll 重置全部任务倒计时。
func (a *App) HealthResetAll() (*health.Snapshot, error) {
	svc, err := a.healthService()
	if err != nil {
		return nil, err
	}
	snap := svc.ResetAll()
	return &snap, nil
}

// HealthRestoreDefaultTasks 将内置 3 项闹钟（久坐/喝水/护眼）恢复为初始推荐排程配置并落盘。
func (a *App) HealthRestoreDefaultTasks() (*health.Snapshot, error) {
	svc, err := a.healthService()
	if err != nil {
		return nil, err
	}
	snap, err := svc.RestoreDefaultTasks()
	if err != nil {
		return nil, err
	}
	return &snap, nil
}

// HealthTriggerNow 立即触发休息锁屏（testMode=true 用于体验/测试锁屏效果，不污染业务计数）。
func (a *App) HealthTriggerNow(taskID string, testMode bool, overrideDurationSec int) (*health.Snapshot, error) {
	svc, err := a.healthService()
	if err != nil {
		return nil, err
	}
	snap, err := svc.TriggerNow(taskID, testMode, overrideDurationSec)
	if err != nil {
		return nil, err
	}
	return &snap, nil
}

// HealthSnoozeActiveLock 推迟当前锁屏会话（后端严格校验最大推迟次数与强制休息规则）。
func (a *App) HealthSnoozeActiveLock() (*health.Snapshot, error) {
	svc, err := a.healthService()
	if err != nil {
		return nil, err
	}
	snap, err := svc.SnoozeActiveLock()
	if err != nil {
		return nil, err
	}
	return &snap, nil
}

// HealthCompleteActiveLock 倒计时结束后确认完成休息并解锁。
func (a *App) HealthCompleteActiveLock() (*health.Snapshot, error) {
	svc, err := a.healthService()
	if err != nil {
		return nil, err
	}
	snap, err := svc.CompleteActiveLock()
	if err != nil {
		return nil, err
	}
	return &snap, nil
}

// HealthEmergencyUnlock 普通锁屏下的 3 秒长按紧急解锁（强制休息模式直接拒绝）。
func (a *App) HealthEmergencyUnlock() (*health.Snapshot, error) {
	svc, err := a.healthService()
	if err != nil {
		return nil, err
	}
	snap, err := svc.EmergencyUnlock()
	if err != nil {
		return nil, err
	}
	return &snap, nil
}

// HealthPreviewSound 试听 3 款默认内置提示音或自定义本地音频。
func (a *App) HealthPreviewSound(preset string, customPath string, volume int) error {
	svc, err := a.healthService()
	if err != nil {
		return err
	}
	return svc.PreviewSound(preset, customPath, volume)
}

// HealthPickSoundFile 打开系统文件选择器挑选本地提示音文件。
func (a *App) HealthPickSoundFile() (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("应用上下文尚未就绪")
	}
	return wailsruntime.OpenFileDialog(a.ctx, wailsruntime.OpenDialogOptions{
		Title: "选择自定义提示音",
		Filters: []wailsruntime.FileFilter{
			{DisplayName: "音频文件 (*.wav;*.mp3;*.m4a;*.ogg)", Pattern: "*.wav;*.mp3;*.m4a;*.ogg"},
		},
	})
}

// HealthPickBgImage 打开系统文件选择器挑选自定义锁屏背景图片。
func (a *App) HealthPickBgImage() (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("应用上下文尚未就绪")
	}
	return wailsruntime.OpenFileDialog(a.ctx, wailsruntime.OpenDialogOptions{
		Title: "选择锁屏背景图片",
		Filters: []wailsruntime.FileFilter{
			{DisplayName: "图片文件 (*.png;*.jpg;*.jpeg;*.webp;*.bmp)", Pattern: "*.png;*.jpg;*.jpeg;*.webp;*.bmp"},
		},
	})
}
