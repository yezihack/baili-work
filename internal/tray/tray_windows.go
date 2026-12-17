//go:build windows

package tray

import (
	_ "embed"
	"sync"
	"sync/atomic"

	"github.com/getlantern/systray"

	"github.com/yezihack/baili-work/internal/winui"
)

//go:embed assets/icon.ico
var iconICO []byte

var (
	trayMu     sync.Mutex
	trayActive bool
	onShowFn   func()
	onQuitFn   func()

	// trayReady 只有 systray.Run 的 onReady 跑完才为 true；后台采样可能更早启动，
	// 提前到达的提示先存进 pendingTip，等托盘就绪后再补写，避免操作未初始化的图标。
	trayReady  atomic.Bool
	tipMu      sync.Mutex
	pendingTip string
	trayLocale = "zh-CN"
	showItem   *systray.MenuItem
	quitItem   *systray.MenuItem
)

type trayTexts struct {
	title    string
	tooltip  string
	showText string
	showTip  string
	quitText string
	quitTip  string
}

func textsForLocale(locale string) trayTexts {
	switch locale {
	case "en":
		return trayTexts{
			title:    "Workbench",
			tooltip:  "Baili Workbench · Reminders",
			showText: "Show Window",
			showTip:  "Restore the workbench window",
			quitText: "Quit",
			quitTip:  "Quit Baili Workbench",
		}
	case "ja":
		return trayTexts{
			title:    "ワークベンチ",
			tooltip:  "百里ワークベンチ · リマインダー",
			showText: "ウィンドウを表示",
			showTip:  "ワークベンチウィンドウを表示",
			quitText: "終了",
			quitTip:  "百里ワークベンチを終了",
		}
	default:
		return trayTexts{
			title:    "工作台",
			tooltip:  "百里觅码工作台 · 待办到点提醒",
			showText: "显示主窗口",
			showTip:  "把工作台窗口重新显示出来",
			quitText: "退出",
			quitTip:  "完全退出工作台",
		}
	}
}

// Supported 返回当前平台是否启用系统托盘。
func Supported() bool { return true }

// Start 启动系统托盘。必须在 wails.Run 之前调用。
//
// systray 与 Wails 各自需要一个消息循环并会 LockOSThread；把 systray.Run 放进
// 独立 goroutine，让两者占用不同的 OS 线程，否则主线程会被抢走导致界面卡死。
func Start(onShow, onQuit func()) {
	trayMu.Lock()
	if trayActive {
		trayMu.Unlock()
		return
	}
	trayActive = true
	onShowFn = onShow
	onQuitFn = onQuit
	trayMu.Unlock()

	go systray.Run(onReady, func() {})

	// 让托盘图标左键/双击直接显示主窗口。getlantern/systray 默认把左键也当成
	// 「弹菜单」，双击只会开了又关，用户会以为点击没反应；右键菜单保持原样。
	go winui.InstallTrayClickHandler(func() {
		trayMu.Lock()
		fn := onShowFn
		trayMu.Unlock()
		if fn != nil {
			fn()
		}
	})
}

func onReady() {
	tipMu.Lock()
	locale := trayLocale
	tipMu.Unlock()
	txt := textsForLocale(locale)

	systray.SetIcon(iconICO)
	systray.SetTitle(txt.title)
	systray.SetTooltip(txt.tooltip)

	show := systray.AddMenuItem(txt.showText, txt.showTip)
	systray.AddSeparator()
	quit := systray.AddMenuItem(txt.quitText, txt.quitTip)

	// 托盘就绪，补上采样循环可能已经写好的实时数值提示。
	tipMu.Lock()
	showItem = show
	quitItem = quit
	tip := pendingTip
	trayReady.Store(true)
	tipMu.Unlock()
	if tip != "" {
		systray.SetTooltip(tip)
	}

	go func() {
		for {
			select {
			case <-show.ClickedCh:
				if onShowFn != nil {
					onShowFn()
				}
			case <-quit.ClickedCh:
				MarkQuit()
				if onQuitFn != nil {
					onQuitFn()
				}
				return
			}
		}
	}()
}

// SetLocale 更新系统托盘标题与右键菜单语言（zh-CN / en / ja）。
// 托盘尚未就绪时先缓存语言，onReady 时生效；就绪后立即更新菜单项文案。
func SetLocale(locale string) {
	tipMu.Lock()
	trayLocale = locale
	ready := trayReady.Load()
	show := showItem
	quit := quitItem
	hasCustomTip := pendingTip != ""
	tipMu.Unlock()
	if !ready {
		return
	}
	txt := textsForLocale(locale)
	systray.SetTitle(txt.title)
	if !hasCustomTip {
		systray.SetTooltip(txt.tooltip)
	}
	if show != nil {
		show.SetTitle(txt.showText)
		show.SetTooltip(txt.showTip)
	}
	if quit != nil {
		quit.SetTitle(txt.quitText)
		quit.SetTooltip(txt.quitTip)
	}
}

// SetTooltip 更新托盘悬浮提示，供 Go 侧资源采样循环每 2 秒写入实时数值。
// 可在任意 goroutine 调用；托盘尚未就绪时先暂存，onReady 里补写。
func SetTooltip(s string) {
	tipMu.Lock()
	pendingTip = s
	ready := trayReady.Load()
	tipMu.Unlock()
	if ready {
		systray.SetTooltip(s)
	}
}

// Stop 移除托盘图标。应用退出时调用，避免残留托盘图标。
func Stop() {
	trayMu.Lock()
	defer trayMu.Unlock()
	if !trayActive {
		return
	}
	trayActive = false
	systray.Quit()
}
