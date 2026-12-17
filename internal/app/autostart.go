package app

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/yezihack/baili-work/internal/autostart"
	"github.com/yezihack/baili-work/internal/modules"
	"github.com/yezihack/baili-work/internal/store"
	"github.com/yezihack/baili-work/internal/tray"
)

// defaultAutoStartEnabled 默认开启开机启动，让后台提醒、资源监控与每日榜单随时待命。
const defaultAutoStartEnabled = true

// WithAutoStart 注入自定义开机启动管理器（主要用于单测隔离，避免触碰宿主系统启动项）。
func WithAutoStart(mgr autostart.Manager) Option {
	return func(a *App) {
		a.autoStartMgr = mgr
	}
}

// ModuleEnabledMap 把模块配置展开为 map，供系统托盘「快速前往」子菜单按模块动态显隐。
// 定义为包级函数而非 *App 方法，避免被 Wails 绑定生成器导出到前端。
func ModuleEnabledMap(c modules.Config) map[string]bool {
	ids := modules.AllIDs()
	out := make(map[string]bool, len(ids))
	for _, id := range ids {
		out[id] = c.Enabled(id)
	}
	return out
}

// loadAutoStartEnabled 从工作台库读取「开机启动」偏好；库未就绪或未写入过时默认返回 true。
func (a *App) loadAutoStartEnabled() (enabled bool, stored bool) {
	if a.store == nil {
		return defaultAutoStartEnabled, false
	}
	raw, ok, err := a.store.GetSetting(store.SettingAutoStart)
	if err != nil || !ok || strings.TrimSpace(raw) == "" {
		return defaultAutoStartEnabled, false
	}
	parsed, parseErr := strconv.ParseBool(strings.TrimSpace(raw))
	if parseErr != nil {
		return defaultAutoStartEnabled, false
	}
	return parsed, true
}

func (a *App) initAutoStartState() {
	enabled, _ := a.loadAutoStartEnabled()
	a.autoStartMu.Lock()
	a.autoStartEnabled = enabled
	a.autoStartLoaded = true
	a.autoStartMu.Unlock()
}

func (a *App) autoStartSupported() bool {
	if a.autoStartMgr != nil {
		return a.autoStartMgr.Supported()
	}
	return autostart.Supported()
}

// GetAutoStart 返回当前「开机启动」设置（默认开启）。
func (a *App) GetAutoStart() bool {
	a.autoStartMu.RLock()
	loaded := a.autoStartLoaded
	enabled := a.autoStartEnabled
	a.autoStartMu.RUnlock()
	if loaded {
		return enabled
	}
	v, _ := a.loadAutoStartEnabled()
	a.autoStartMu.Lock()
	if !a.autoStartLoaded {
		a.autoStartEnabled = v
		a.autoStartLoaded = true
	}
	enabled = a.autoStartEnabled
	a.autoStartMu.Unlock()
	return enabled
}

// syncAutoStartOnStartup 在应用启动时把开机启动偏好同步到系统启动项与系统托盘菜单。
// 开发/临时构建（wails dev / go run / go test）会安全跳过系统写入，不覆盖正式版启动项。
func (a *App) syncAutoStartOnStartup() {
	a.initAutoStartState()
	enabled := a.GetAutoStart()
	tray.SetAutoStartChecked(enabled)

	if a.autoStartMgr == nil || !enabled {
		return
	}
	if err := a.autoStartMgr.SyncOnStartup(true); err != nil {
		if errors.Is(err, autostart.ErrEphemeralBinary) {
			a.log.Info().Msg("开发或临时构建程序已跳过开机启动自动注册")
			return
		}
		a.log.Warn().Err(err).Msg("启动期同步开机启动项失败")
		return
	}
	a.log.Info().Msg("已同步系统开机启动项")
}

// SetAutoStart 显式切换「开机启动」状态：同步系统启动项、落库并通知托盘与前端设置页。
func (a *App) SetAutoStart(enabled bool) error {
	if a.autoStartMgr != nil {
		if err := a.autoStartMgr.Set(enabled); err != nil {
			if errors.Is(err, autostart.ErrEphemeralBinary) {
				a.log.Info().Bool("enabled", enabled).Msg("开发或临时构建程序已保存开机启动偏好，正式版启动时将自动同步系统启动项")
			} else {
				a.log.Warn().Err(err).Bool("enabled", enabled).Msg("更新系统开机启动项失败")
				return err
			}
		}
	}

	if a.store != nil {
		if err := a.store.PutSetting(store.SettingAutoStart, strconv.FormatBool(enabled)); err != nil {
			a.log.Warn().Err(err).Bool("enabled", enabled).Msg("持久化开机启动设置失败")
			return fmt.Errorf("保存开机启动设置失败: %w", err)
		}
	}

	a.autoStartMu.Lock()
	a.autoStartEnabled = enabled
	a.autoStartLoaded = true
	a.autoStartMu.Unlock()

	tray.SetAutoStartChecked(enabled)
	if a.ctx != nil {
		wailsruntime.EventsEmit(a.ctx, "settings:autostart:changed", enabled)
	}
	a.log.Info().Bool("enabled", enabled).Msg("开机启动设置已更新")
	return nil
}

// saveAutoStartFromSettings 在 SaveSettings 流程中处理开机启动开关：
//   - 仅当开关发生显式变化时调用 SetAutoStart（会覆盖任务管理器禁用状态）；
//   - 首次保存且保持默认开启时仅做幂等同步与落库，不惊扰未改动的系统启动项。
func (a *App) saveAutoStartFromSettings(next bool) error {
	prev, stored := a.loadAutoStartEnabled()
	if stored && prev == next {
		a.autoStartMu.Lock()
		a.autoStartEnabled = next
		a.autoStartLoaded = true
		a.autoStartMu.Unlock()
		tray.SetAutoStartChecked(next)
		return nil
	}
	if !stored && next {
		if a.store != nil {
			if err := a.store.PutSetting(store.SettingAutoStart, strconv.FormatBool(true)); err != nil {
				a.log.Warn().Err(err).Msg("持久化默认开机启动设置失败")
			}
		}
		a.syncAutoStartOnStartup()
		return nil
	}
	return a.SetAutoStart(next)
}
