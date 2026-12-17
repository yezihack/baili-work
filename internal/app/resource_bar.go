package app

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/yezihack/baili-work/internal/store"
	"github.com/yezihack/baili-work/internal/traffic"
	"github.com/yezihack/baili-work/internal/tray"
	"github.com/yezihack/baili-work/internal/winui"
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
	MetricNone    = ""
	MetricCPU     = "cpu"
	MetricMem     = "memory"
	MetricVRAM    = "vram"
	MetricTraffic = "traffic"

	resourcePollInterval = 2 * time.Second
)

// ResourceBarSettings 状态栏 / 任务栏 / 最小化与退出按钮的显示及交互偏好。
type ResourceBarSettings struct {
	ShowCPU              bool   `json:"showCpu"`
	ShowMemory           bool   `json:"showMemory"`
	ShowVRAM             bool   `json:"showVram"`
	ShowTraffic          bool   `json:"showTraffic"`
	ShowMinimize         bool   `json:"showMinimize"`
	ConfirmOnQuit        bool   `json:"confirmOnQuit"`
	TaskbarMetric        string `json:"taskbarMetric"`
	TrafficBandwidthMbps int    `json:"trafficBandwidthMbps,omitempty"`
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
		ShowCPU:       true,
		ShowMemory:    true,
		ShowVRAM:      true,
		ShowTraffic:   true,
		ShowMinimize:  true,
		ConfirmOnQuit: true,
	}
}

func normalizeResourceBarSettings(s ResourceBarSettings) ResourceBarSettings {
	switch s.TaskbarMetric {
	case MetricCPU, MetricMem, MetricVRAM, MetricTraffic:
	default:
		s.TaskbarMetric = MetricNone
	}
	if s.TrafficBandwidthMbps < 0 {
		s.TrafficBandwidthMbps = 0
	} else if s.TrafficBandwidthMbps > 100000 {
		s.TrafficBandwidthMbps = 100000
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
	// 从默认值出发反序列化：旧版已持久化的 JSON 缺少新增开关（如 showTraffic）时，
	// 升级后默认保持开启而非被零值误关；用户显式关闭后会落盘 false 并原样读回。
	s := out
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
	s = normalizeResourceBarSettings(s)
	a.resourceCacheMu.Lock()
	if a.resourceCache.TrafficAvailable {
		a.resourceCache.TrafficPercent = traffic.UtilizationPercent(
			a.resourceCache.RxBytesPerSec,
			a.resourceCache.TxBytesPerSec,
			a.resourceCache.LinkSpeedBps,
			s.TrafficBandwidthMbps,
		)
	}
	r := a.resourceCache
	a.resourceCacheMu.Unlock()
	a.taskbarMu.Lock()
	tb := a.taskbar
	a.taskbarMu.Unlock()

	if s.TaskbarMetric == MetricNone {
		if tb != nil {
			tb.Clear()
			tb.ClearBadge()
		}
		a.syncWindowTitle("")
		return
	}
	if tb != nil {
		if p, ok := metricPercent(r, s.TaskbarMetric); ok {
			tb.Set(p)
		} else {
			tb.Clear()
		}
	}
	a.applyTaskbarLabel(r, s.TaskbarMetric)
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
		a.taskbar.ClearBadge()
		a.taskbar = nil
	}
	a.taskbarMu.Unlock()
	// 退出/停止采样后把任务栏按钮文字还原成应用名，不留「M 8.0G 22%」这类残影。
	a.syncWindowTitle("")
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
	r := a.dashboardResources(a.processSnapshot())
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
	a.applyTaskbarLabel(r, cfg.TaskbarMetric)
	// 托盘由 cli 层常驻启动；SetTooltip 与 SetStatusSummary 在托盘未就绪时会暂存，不会丢数值。
	loc := a.currentLocale()
	tray.SetTooltip(formatResourceTooltip(r, loc))
	tray.SetStatusSummary(formatTrayStatus(r, loc))
}

// taskbarLabel 生成任务栏按钮上的文字：
//   - title 片段 = 单字母缩写 + 已用数值 + 百分比（CPU 无用量，只有缩写与百分比）；
//   - badge = 图标右下角叠加角标的内容，只放百分比（角标实际只有约半个图标大）。
//
// 用户在设置里选了「不显示」或该指标当前不可用时返回空串。
func taskbarLabel(r DashboardResources, metric string) (title, badge string) {
	switch metric {
	case MetricCPU:
		if !r.Available || r.Warming {
			return "", ""
		}
		p := clampPercent(r.CPUPercent)
		return fmt.Sprintf("C %.0f%%", p), fmt.Sprintf("%.0f%%", p)
	case MetricMem:
		if !r.Available || r.TotalMemoryBytes == 0 {
			return "", ""
		}
		p := clampPercent(r.MemoryPercent)
		return fmt.Sprintf("M %s %.0f%%", fmtUsedGB(r.MemoryBytes), p), fmt.Sprintf("%.0f%%", p)
	case MetricVRAM:
		if !r.GpuAvailable || r.DedicatedTotalBytes == 0 {
			return "", ""
		}
		p := clampPercent(r.VramPercent)
		return fmt.Sprintf("G %s %.0f%%", fmtUsedGB(r.DedicatedUsedBytes), p), fmt.Sprintf("%.0f%%", p)
	case MetricTraffic:
		if !r.TrafficAvailable || r.TrafficWarming {
			return "", ""
		}
		return fmt.Sprintf("↓%s ↑%s", fmtCompactRate(r.RxBytesPerSec), fmtCompactRate(r.TxBytesPerSec)),
			fmtBadgeRate(r.RxBytesPerSec + r.TxBytesPerSec)
	default:
		return "", ""
	}
}

// applyTaskbarLabel 把标题片段与角标同步到任务栏按钮上。
func (a *App) applyTaskbarLabel(r DashboardResources, metric string) {
	label, badge := taskbarLabel(r, metric)
	a.syncWindowTitle(label)
	a.taskbarMu.Lock()
	tb := a.taskbar
	a.taskbarMu.Unlock()
	if tb == nil {
		return
	}
	if badge == "" {
		tb.ClearBadge()
		return
	}
	tb.SetBadge(badge)
}

// syncWindowTitle 把「数值 · 应用名」写进窗口标题。
//
// Windows 10「任务栏按钮不合并」时，按钮上的文字就是窗口标题，因此这是把数值
// 放到任务栏进度条旁的唯一官方途径（任务栏图标的文字层由 explorer 绘制，无法自绘）。
// suffix 为空时恢复成应用名本身。内容没变不重复调用，避免任务栏无谓重绘。
func (a *App) syncWindowTitle(suffix string) {
	if a.ctx == nil {
		return
	}
	base := a.currentAppTitle()
	title := base
	if suffix != "" {
		title = suffix + " · " + base
	}
	a.titleMu.Lock()
	a.windowTitleSuffix = suffix
	same := a.windowTitle == title
	a.windowTitle = title
	a.titleMu.Unlock()
	if same {
		return
	}
	wailsruntime.WindowSetTitle(a.ctx, title)
}

// clampPercent 把百分比夹到 0–100，避免浮点抖动出现负数或 101%。
func clampPercent(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

// fmtUsedGB 统一保留一位小数：任务栏标题宽度变化越小，按钮抖动越不明显。
func fmtUsedGB(b uint64) string {
	if b == 0 {
		return "0G"
	}
	return fmt.Sprintf("%.1fG", float64(b)/(1024*1024*1024))
}

// fmtCompactRate 生成任务栏标题里的紧凑网速（如 "0K" / "512K" / "12.5M" / "1.2G"）。
func fmtCompactRate(bps float64) string {
	if bps <= 0 || math.IsNaN(bps) || math.IsInf(bps, 0) {
		return "0K"
	}
	const (
		kb = 1024.0
		mb = 1024.0 * 1024.0
		gb = 1024.0 * 1024.0 * 1024.0
	)
	switch {
	case bps < kb:
		return fmt.Sprintf("%.0fB", bps)
	case bps < mb:
		v := bps / kb
		if v < 10 {
			return fmt.Sprintf("%.1fK", v)
		}
		return fmt.Sprintf("%.0fK", v)
	case bps < gb:
		v := bps / mb
		if v < 100 {
			return fmt.Sprintf("%.1fM", v)
		}
		return fmt.Sprintf("%.0fM", v)
	default:
		return fmt.Sprintf("%.1fG", bps/gb)
	}
}

// fmtBadgeRate 生成任务栏右下角 32×32 胶囊角标的超短网速（始终控制在 2–4 个字符内）。
func fmtBadgeRate(bps float64) string {
	if bps < 512 || math.IsNaN(bps) || math.IsInf(bps, 0) {
		return "0K"
	}
	const (
		kb = 1024.0
		mb = 1024.0 * 1024.0
		gb = 1024.0 * 1024.0 * 1024.0
	)
	switch {
	case bps < 999.5*kb:
		v := math.Round(bps / kb)
		if v < 1 {
			v = 1
		}
		return fmt.Sprintf("%.0fK", v)
	case bps < 9.95*mb:
		return fmt.Sprintf("%.1fM", bps/mb)
	case bps < 999.5*mb:
		return fmt.Sprintf("%.0fM", bps/mb)
	case bps < 9.95*gb:
		return fmt.Sprintf("%.1fG", bps/gb)
	default:
		return fmt.Sprintf("%.0fG", bps/gb)
	}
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
	case MetricTraffic:
		return r.TrafficPercent, r.TrafficAvailable && !r.TrafficWarming
	default:
		return 0, false
	}
}

func formatResourceTooltip(r DashboardResources, locale string) string {
	cpu := "—"
	if r.Available && !r.Warming {
		cpu = fmt.Sprintf("%.1f%%", r.CPUPercent)
	}
	mem := "—"
	if r.Available {
		mem = fmt.Sprintf("%s / %s", fmtBytes(r.MemoryBytes), fmtBytes(r.TotalMemoryBytes))
	}
	na := "不可用"
	memLabel := "内存"
	vramLabel := "显存"
	appName := defaultAppTitleZh
	switch locale {
	case LocaleEn:
		na = "N/A"
		memLabel = "Memory"
		vramLabel = "VRAM"
		appName = defaultAppTitleEn
	case LocaleJa:
		na = "利用不可"
		memLabel = "メモリ"
		vramLabel = "VRAM"
		appName = defaultAppTitleJa
	}
	vram := na
	if r.GpuAvailable && r.DedicatedTotalBytes > 0 {
		vram = fmt.Sprintf("%s / %s", fmtBytes(r.DedicatedUsedBytes), fmtBytes(r.DedicatedTotalBytes))
	}
	netLabel := "流量"
	switch locale {
	case LocaleEn:
		netLabel = "Net"
	case LocaleJa:
		netLabel = "通信"
	}
	net := "—"
	if r.TrafficAvailable && !r.TrafficWarming {
		net = fmt.Sprintf("↓%s/s ↑%s/s", fmtCompactRate(r.RxBytesPerSec), fmtCompactRate(r.TxBytesPerSec))
	}
	return fmt.Sprintf("%s · CPU %s · %s %s · %s %s · %s %s", appName, cpu, memLabel, mem, vramLabel, vram, netLabel, net)
}

// formatTrayStatus 生成系统托盘右键菜单顶部的紧凑实时资源概览行。
// 与悬浮提示区分：菜单项宽度受限，只展示百分比与紧凑网速，避免菜单被拉得过宽。
func formatTrayStatus(r DashboardResources, locale string) string {
	if !r.Available {
		switch locale {
		case LocaleEn:
			return "Monitor: Sampling…"
		case LocaleJa:
			return "リソース監視：取得中…"
		default:
			return "资源监控：采样中…"
		}
	}
	memLabel := "内存"
	vramLabel := "显存"
	switch locale {
	case LocaleEn:
		memLabel = "MEM"
		vramLabel = "VRAM"
	case LocaleJa:
		memLabel = "メモリ"
		vramLabel = "VRAM"
	}
	parts := make([]string, 0, 4)
	if !r.Warming {
		parts = append(parts, fmt.Sprintf("CPU %.0f%%", clampPercent(r.CPUPercent)))
	} else {
		parts = append(parts, "CPU —")
	}
	if r.TotalMemoryBytes > 0 {
		parts = append(parts, fmt.Sprintf("%s %.0f%%", memLabel, clampPercent(r.MemoryPercent)))
	}
	if r.GpuAvailable && r.DedicatedTotalBytes > 0 {
		parts = append(parts, fmt.Sprintf("%s %.0f%%", vramLabel, clampPercent(r.VramPercent)))
	}
	if r.TrafficAvailable && !r.TrafficWarming {
		parts = append(parts, fmt.Sprintf("↓%s ↑%s", fmtCompactRate(r.RxBytesPerSec), fmtCompactRate(r.TxBytesPerSec)))
	}
	return strings.Join(parts, " · ")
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
		r = a.dashboardResources(a.processSnapshot())
	}
	a.taskbarMu.Lock()
	tbOK := a.taskbar != nil
	a.taskbarMu.Unlock()
	return ResourceOverview{
		Resources:        r,
		Settings:         a.getResourceBarSettings(),
		TaskbarAvailable: tbOK,
		TrayAvailable:    tray.Supported(),
	}
}

// MinimizeToTray 隐藏主窗口到系统托盘；在未启用系统托盘的平台（macOS / Linux）回退为
// 常规窗口最小化，避免窗口隐藏后无托盘入口可唤回。
func (a *App) MinimizeToTray() {
	if a.ctx == nil {
		return
	}
	if tray.Supported() {
		wailsruntime.WindowHide(a.ctx)
		return
	}
	wailsruntime.WindowMinimise(a.ctx)
}

// SetConfirmOnQuit 更新并持久化「状态栏退出按钮是否二次确认」偏好。
// 供状态栏退出确认框勾选「记住选择，下次直接退出」时直接落库，不覆盖设置页其他未保存项。
func (a *App) SetConfirmOnQuit(confirm bool) error {
	a.resourceBarMu.Lock()
	defer a.resourceBarMu.Unlock()
	s := a.loadResourceBarSettings()
	s.ConfirmOnQuit = confirm
	s = normalizeResourceBarSettings(s)
	a.resourceBar = s
	return a.saveResourceBarSettings(s)
}

// Quit 完全退出应用（状态栏「退出」按钮入口）。
// 先标记强制退出，让 cli 层的 OnBeforeClose 放行窗口关闭（否则会被拦截为隐藏到托盘），
// 再请求 Wails 走正常关闭流程，触发 OnShutdown 释放数据库、监控与托盘资源。
func (a *App) Quit() {
	if a.ctx == nil {
		return
	}
	tray.MarkQuit()
	wailsruntime.Quit(a.ctx)
}
