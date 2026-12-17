// Package tray 提供「关闭窗口隐藏到系统托盘」与托盘右键快捷菜单的跨平台入口。
//
// Wails v2 没有原生托盘，Windows 实现放在 tray_windows.go（用 getlantern/systray），
// 其它平台为空操作。窗口关闭拦截由 cli 层读取 IsForceQuit 决定是否放行。
package tray

import (
	"strings"
	"sync/atomic"
)

// Options 定义系统托盘菜单的初始展示信息与交互回调。
// 所有回调均允许为 nil（未绑定时安全跳过），会在独立 goroutine 中被触发。
type Options struct {
	// AppTitle 应用标题，留空时默认「百里觅码工作台」。
	AppTitle string
	// Version 应用版本号（如 "v1.0.0" 或 "dev"），展示在菜单顶部信息行。
	Version string
	// AutoStartEnabled 初始开机启动勾选状态（后续可通过 SetAutoStartChecked 实时同步）。
	AutoStartEnabled bool
	// AutoStartSupported 当前平台是否支持开机启动；为 false 时菜单项置灰。
	AutoStartSupported bool
	// Theme 初始主题模式："auto" / "light" / "dark"。
	Theme string
	// EnabledModules 初始启用的可插拔模块集合（如 "todo": true）。为 nil 时全部展示。
	EnabledModules map[string]bool

	// OnShow 恢复并置前主窗口（左键/双击托盘图标或点击「显示主窗口」）。
	OnShow func()
	// OnNavigate 唤醒主窗口并跳转到指定 viewKey（如 "settings" / "about" / "todo"）。
	OnNavigate func(viewKey string)
	// OnToggleAutoStart 点击托盘「开机启动」复选框时调用，传入目标态，返回最终生效态。
	OnToggleAutoStart func(target bool) bool
	// OnSetTheme 从托盘子菜单切换主题模式（"auto" / "light" / "dark"）时调用。
	OnSetTheme func(theme string)
	// OnOpenDataDir 打开用户数据目录（~/.bailiwork）。
	OnOpenDataDir func()
	// OnOpenLogFile 在文件管理器中定位运行日志文件。
	OnOpenLogFile func()
	// OnQuit 点击「退出」时调用（调用前已 MarkQuit）。
	OnQuit func()
}

// quickNavSpec 描述托盘「快速前往」子菜单中的固定入口。
type quickNavSpec struct {
	Title   string
	Tooltip string
	ViewKey string
	// Module 对应的可插拔模块键；为空表示核心页面，不受模块开关影响。
	Module string
}

var quickNavSpecs = []quickNavSpec{
	{Title: "仪表盘", Tooltip: "打开系统仪表盘", ViewKey: "home", Module: ""},
	{Title: "待办任务", Tooltip: "打开 TODO 任务管理", ViewKey: "todo", Module: "todo"},
	{Title: "全部笔记", Tooltip: "打开 Markdown 笔记", ViewKey: "notes", Module: "notes"},
	{Title: "AI 新闻", Tooltip: "打开 AI 新闻资讯", ViewKey: "ainews-feed", Module: "ainews"},
	{Title: "GitHub 榜单", Tooltip: "打开 GitHub 今日榜", ViewKey: "trend-daily", Module: "trendshift"},
	{Title: "投资持仓", Tooltip: "打开投资持仓管理", ViewKey: "invest-ledger", Module: "invest"},
	{Title: "发现音乐", Tooltip: "打开音乐模块", ViewKey: "music-discover", Module: "music"},
	{Title: "流量监听", Tooltip: "打开实时流量监听", ViewKey: "system-traffic", Module: "tools"},
	{Title: "进程资源", Tooltip: "打开进程资源监控", ViewKey: "system-processes", Module: "tools"},
}

// forceQuit 表示用户从托盘菜单主动点了「退出」。
// 此时 OnBeforeClose 必须放行，否则窗口永远关不掉、进程无法退出。
var forceQuit atomic.Bool

// MarkQuit 标记一次「托盘主动退出」。
func MarkQuit() {
	forceQuit.Store(true)
}

// IsForceQuit 返回是否应放行本次窗口关闭。
func IsForceQuit() bool {
	return forceQuit.Load()
}

// FormatHeader 生成托盘右键菜单顶部的应用名称与版本信息行。
func FormatHeader(appTitle, version string) string {
	title := strings.TrimSpace(appTitle)
	if title == "" {
		title = "百里觅码工作台"
	}
	ver := strings.TrimSpace(version)
	if ver == "" {
		return title
	}
	if strings.EqualFold(ver, "dev") {
		return title + " · dev"
	}
	if strings.HasPrefix(ver, "v") || strings.HasPrefix(ver, "V") {
		return title + " " + ver
	}
	return title + " v" + ver
}

// NormalizeTheme 把主题模式收敛为 "dark" / "light" / "auto"。
func NormalizeTheme(v string) string {
	switch strings.TrimSpace(strings.ToLower(v)) {
	case "dark":
		return "dark"
	case "light":
		return "light"
	default:
		return "auto"
	}
}

func isModuleVisible(enabled map[string]bool, mod string) bool {
	if mod == "" || enabled == nil {
		return true
	}
	v, ok := enabled[mod]
	if !ok {
		return true
	}
	return v
}

func cloneModules(src map[string]bool) map[string]bool {
	if src == nil {
		return nil
	}
	out := make(map[string]bool, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}
