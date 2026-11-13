package app

import (
	"encoding/json"
	"fmt"
	"runtime"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"workbench/internal/store"
	"workbench/internal/tray"
	"workbench/internal/winui"
)

// 资源显示偏好与实时概览。
//
// 设计取舍：
//   - 采样只发生在 Go 侧一个 2 秒 goroutine 里，结果写进 resourceCache；
//     状态栏前端轮询 GetResourceOverview 只读缓存，不会因为多个页面叠加采集。
//   - 任务栏进度条与托盘提示同样由这个 goroutine 驱动，窗口隐藏到托盘后
//     WebView 定时器会被节流，但数值仍在更新。
//   - 三个值沿用 dashboardResources() 的口径（软件汇总 + GPU 全局显存），
//     与仪表盘新增的三张卡完全一致。

const (
	// MetricNone 表示不在任务栏显示进度条。
	MetricNone = ""
	MetricCPU  = "cpu"
	MetricMem  = "memory"
	MetricVRAM = "vram"

	resourcePollInterval = 2 * time.Second
)

// ResourceBarSettings 状态栏 / 任务栏 / 最小化按钮的显示偏好。
type ResourceBarSettings struct {
	ShowCPU       bool   `json:"showCpu"`
	ShowMemory    bool   `json:"showMemory"`
	ShowVRAM      bool   `json:"showVram"`
	ShowMinimize  bool   `json:"showMinimize"`
	TaskbarMetric string `json:"taskbarMetric"`
}

// ResourceOverview 状态栏一次拉取的全部内容：数据 + 当前设置 + 能力可用性。
// 把设置一起返回，设置页保存后状态栏最多 2 秒自动生效，无需额外广播事件。
type ResourceOverview struct {
	Resources        DashboardResources  `json:"resources"`
	Settings         ResourceBarSettings `json:"settings"`
	TaskbarAvailable bool                `json:"taskbarAvailable"`
	TrayAvailable    bool                `json:"trayAvailable"`
}

func defaultResourceBarSettings() ResourceBarSettings {
	return ResourceBarSettings{
		ShowCPU:      true,
		ShowMemory:   true,
		ShowVRAM:     true,
		ShowMinimize: true,
	}
}

func normalizeResourceBarSettings(s ResourceBarSettings) ResourceBarSettings {
	switch s.TaskbarMetric {
	case MetricCPU, MetricMem, MetricVRAM:
	default:
		s.TaskbarMetric = MetricNone
	}
	return s
}

// ---------------------------------------------------------------------------
// 设置持久化（SQLite settings 表，与 AI 配置同库）
// ---------------------------------------------------------------------------

func (a *App) loadResourceBarSettings() ResourceBarSettings {
	out := defaultResourceBarSettings()
	if a.store == nil {
		return out
	}
	raw, ok, err := a.store.GetSetting(store.SettingResourceBar)
	if err != nil || !ok || raw == "" {
		return out
	}
	var s ResourceBarSettings
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		a.log.Warn().Err(err).Msg("资源显示设置解析失败，已回退默认值")
		return out
	}
	return normalizeResourceBarSettings(s)
}

func (a *App) saveResourceBarSettings(s ResourceBarSettings) error {
	if a.store == nil {
		return fmt.Errorf("SQLite 未就绪")
	}
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return a.store.PutSetting(store.SettingResourceBar, string(b))
}

func (a *App) getResourceBarSettings() ResourceBarSettings {
	a.resourceBarMu.RLock()
	defer a.resourceBarMu.RUnlock()
	return a.resourceBar
}

func (a *App) setResourceBarSettings(s ResourceBarSettings) {
	a.resourceBarMu.Lock()
	a.resourceBar = normalizeResourceBarSettings(s)
	a.resourceBarMu.Unlock()
}

// applyResourceBarSettings 让设置变更立刻体现在任务栏上，不必等下一轮采样。
func (a *App) applyResourceBarSettings(s ResourceBarSettings) {
	a.taskbarMu.Lock()
	tb := a.taskbar
	a.taskbarMu.Unlock()
	if tb == nil {
		return
	}
	if s.TaskbarMetric == MetricNone {
		tb.Clear()
		return
	}
	a.resourceCacheMu.RLock()
	r := a.resourceCache
	a.resourceCacheMu.RUnlock()
	if p, ok := metricPercent(r, s.TaskbarMetric); ok {
		tb.Set(p)
	} else {
		tb.Clear()
	}
}

// ---------------------------------------------------------------------------
// 后台采样
// ---------------------------------------------------------------------------

func (a *App) startResourceBar() {
	a.setResourceBarSettings(a.loadResourceBarSettings())
	stop := make(chan struct{})
	done := make(chan struct{})
	a.resourceStop = stop
	a.resourceDone = done
	go a.resourceBarLoop(stop, done)
}

func (a *App) stopResourceBar() {
	if a.resourceStop != nil {
		close(a.resourceStop)
		<-a.resourceDone
		a.resourceStop = nil
		a.resourceDone = nil
	}
	a.taskbarMu.Lock()
	if a.taskbar != nil {
		a.taskbar.Clear()
		a.taskbar = nil
	}
	a.taskbarMu.Unlock()
}

func (a *App) resourceBarLoop(stop <-chan struct{}, done chan<- struct{}) {
	defer close(done)
	ticker := time.NewTicker(resourcePollInterval)
	defer ticker.Stop()
	a.sampleResources()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			a.sampleResources()
		}
	}
}

func (a *App) sampleResources() {
	r := a.dashboardResources()
	a.resourceCacheMu.Lock()
	a.resourceCache = r
	a.resourceCacheMu.Unlock()

	cfg := a.getResourceBarSettings()
	a.ensureTaskbar()
	a.taskbarMu.Lock()
	tb := a.taskbar
	a.taskbarMu.Unlock()
	if tb != nil {
		if p, ok := metricPercent(r, cfg.TaskbarMetric); ok {
			tb.Set(p)
		} else {
			tb.Clear()
		}
	}
	// 托盘由 cli 层常驻启动；SetTooltip 在托盘未就绪时会暂存，不会丢数值。
	tray.SetTooltip(formatResourceTooltip(r))
}

// ensureTaskbar 延迟初始化：OnStartup 时主窗口可能还没显示，失败就下一轮再试。
func (a *App) ensureTaskbar() {
	a.taskbarMu.Lock()
	defer a.taskbarMu.Unlock()
	if a.taskbar != nil {
		return
	}
	tb, err := winui.NewTaskbar()
	if err != nil {
		return
	}
	a.taskbar = tb
}

func metricPercent(r DashboardResources, metric string) (float64, bool) {
	switch metric {
	case MetricCPU:
		return r.CPUPercent, r.Available && !r.Warming
	case MetricMem:
		return r.MemoryPercent, r.Available && r.TotalMemoryBytes > 0
	case MetricVRAM:
		return r.VramPercent, r.Available && r.GpuAvailable && r.DedicatedTotalBytes > 0
	default:
		return 0, false
	}
}

func formatResourceTooltip(r DashboardResources) string {
	cpu := "—"
	if r.Available && !r.Warming {
		cpu = fmt.Sprintf("%.1f%%", r.CPUPercent)
	}
	mem := "—"
	if r.Available {
		mem = fmt.Sprintf("%s / %s", fmtBytes(r.MemoryBytes), fmtBytes(r.TotalMemoryBytes))
	}
	vram := "不可用"
	if r.GpuAvailable && r.DedicatedTotalBytes > 0 {
		vram = fmt.Sprintf("%s / %s", fmtBytes(r.DedicatedUsedBytes), fmtBytes(r.DedicatedTotalBytes))
	}
	return fmt.Sprintf("百里觅码工作台 · CPU %s · 内存 %s · 显存 %s", cpu, mem, vram)
}

func fmtBytes(b uint64) string {
	const gb = 1024 * 1024 * 1024
	const mb = 1024 * 1024
	if b == 0 {
		return "—"
	}
	if b >= gb {
		return fmt.Sprintf("%.2f GB", float64(b)/gb)
	}
	return fmt.Sprintf("%.0f MB", float64(b)/mb)
}

// ---------------------------------------------------------------------------
// 前端绑定
// ---------------------------------------------------------------------------

// GetResourceOverview 返回状态栏要显示的实时数值与当前显示偏好。
// 只读后台采样缓存，不触发新的进程枚举。
func (a *App) GetResourceOverview() ResourceOverview {
	a.resourceCacheMu.RLock()
	r := a.resourceCache
	a.resourceCacheMu.RUnlock()
	if r.GeneratedAt == "" {
		// 后台循环还没跑完首轮（例如前端在启动瞬间就来拉），现采一次兜底。
		r = a.dashboardResources()
	}
	a.taskbarMu.Lock()
	tbOK := a.taskbar != nil
	a.taskbarMu.Unlock()
	return ResourceOverview{
		Resources:        r,
		Settings:         a.getResourceBarSettings(),
		TaskbarAvailable: tbOK,
		TrayAvailable:    runtime.GOOS == "windows",
	}
}

// MinimizeToTray 隐藏主窗口到系统托盘；托盘菜单「显示主窗口」或左键菜单可恢复。
func (a *App) MinimizeToTray() {
	if a.ctx == nil {
		return
	}
	wailsruntime.WindowHide(a.ctx)
}

// ShowMainWindow 从托盘恢复主窗口。
func (a *App) ShowMainWindow() {
	if a.ctx == nil {
		return
	}
	wailsruntime.WindowShow(a.ctx)
	wailsruntime.WindowUnminimise(a.ctx)
}
