package app

import (
	"fmt"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/yezihack/baili-work/internal/health"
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
				wailsruntime.EventsEmit(a.ctx, "health:lock-end", true)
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
				wailsruntime.WindowUnminimise(a.ctx)
				wailsruntime.WindowShow(a.ctx)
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
