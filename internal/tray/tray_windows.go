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

type quickNavMenuItem struct {
	spec quickNavSpec
	item *systray.MenuItem
}

var (
	trayMu     sync.Mutex
	trayActive bool
	trayOpts   Options
	trayStopCh chan struct{}

	// trayReady 只有 systray.Run 的 onReady 跑完才为 true；后台采样或启动同步可能更早到达，
	// 提前写入的状态先暂存在 stateMu 保护的字段中，onReady 创建完菜单后统一补写。
	trayReady atomic.Bool
	stateMu   sync.Mutex
	menuMu    sync.Mutex

	pendingTip       string
	pendingStatus    string
	lastStatus       string
	pendingAutoStart bool
	pendingTheme     string
	pendingModules   map[string]bool
	trayLocale       = "zh-CN"

	statusItem     *systray.MenuItem
	showMenuItem   *systray.MenuItem
	quitMenuItem   *systray.MenuItem
	autoStartItem  *systray.MenuItem
	themeAutoItem  *systray.MenuItem
	themeLightItem *systray.MenuItem
	themeDarkItem  *systray.MenuItem
	quickItems     []quickNavMenuItem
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
func Start(opts Options) {
	trayMu.Lock()
	if trayActive {
		trayMu.Unlock()
		return
	}
	trayActive = true
	trayOpts = opts
	stopCh := make(chan struct{})
	trayStopCh = stopCh
	trayMu.Unlock()

	stateMu.Lock()
	pendingAutoStart = opts.AutoStartEnabled
	pendingTheme = NormalizeTheme(opts.Theme)
	pendingModules = cloneModules(opts.EnabledModules)
	stateMu.Unlock()

	go systray.Run(func() { onReady(stopCh) }, func() {
		closeStopCh(stopCh)
	})

	// 让托盘图标左键/双击直接显示主窗口。getlantern/systray 默认把左键也当成
	// 「弹菜单」，双击只会开了又关，用户会以为点击没反应；右键菜单保持原样。
	go winui.InstallTrayClickHandler(func() {
		trayMu.Lock()
		fn := trayOpts.OnShow
		trayMu.Unlock()
		if fn != nil {
			fn()
		}
	})
}

func closeStopCh(ch chan struct{}) {
	if ch == nil {
		return
	}
	trayMu.Lock()
	if trayStopCh == ch {
		close(ch)
		trayStopCh = nil
	}
	trayMu.Unlock()
}

func onReady(stopCh <-chan struct{}) {
	trayMu.Lock()
	opts := trayOpts
	trayMu.Unlock()

	stateMu.Lock()
	locale := trayLocale
	stateMu.Unlock()
	txt := textsForLocale(locale)

	systray.SetIcon(iconICO)
	systray.SetTitle(txt.title)
	systray.SetTooltip(txt.tooltip)

	// 1. 顶部信息区（只读展示：应用版本 + 实时资源概览）
	headerItem := systray.AddMenuItem(FormatHeader(opts.AppTitle, opts.Version), "当前运行的百里觅码工作台版本")
	headerItem.Disable()

	stItem := systray.AddMenuItem("资源监控：采样中…", "后台实时采样的本机资源概览")
	stItem.Disable()

	systray.AddSeparator()

	// 2. 窗口与快速前往
	showItem := systray.AddMenuItem(txt.showText, txt.showTip)
	quickMenu := systray.AddMenuItem("快速前往", "直接打开工作台常用页面")
	qItems := make([]quickNavMenuItem, 0, len(quickNavSpecs))
	for _, spec := range quickNavSpecs {
		sub := quickMenu.AddSubMenuItem(spec.Title, spec.Tooltip)
		qItems = append(qItems, quickNavMenuItem{spec: spec, item: sub})
	}

	systray.AddSeparator()

	// 3. 设置与偏好（基础设置 / 开机启动 / 外观主题）
	settingsItem := systray.AddMenuItem("基础设置", "打开基础设置页")
	autoItem := systray.AddMenuItemCheckbox("开机启动", "系统登录时自动启动百里觅码工作台", opts.AutoStartEnabled)
	if !opts.AutoStartSupported {
		autoItem.Disable()
	}

	themeMenu := systray.AddMenuItem("外观主题", "切换工作台明暗主题")
	tAuto := themeMenu.AddSubMenuItemCheckbox("跟随日出日落（自动）", "按当地日出日落自动切换明暗", false)
	tLight := themeMenu.AddSubMenuItemCheckbox("浅色模式", "固定使用浅色主题", false)
	tDark := themeMenu.AddSubMenuItemCheckbox("深色模式", "固定使用深色主题", false)

	systray.AddSeparator()

	// 4. 诊断与关于
	dataDirItem := systray.AddMenuItem("打开数据目录", "在资源管理器中打开 ~/.bailiwork")
	logFileItem := systray.AddMenuItem("查看运行日志", "在资源管理器中定位运行日志文件")
	aboutItem := systray.AddMenuItem("关于工作台", "查看版本、构建信息与路径")

	systray.AddSeparator()

	// 5. 彻底退出
	quitItem := systray.AddMenuItem(txt.quitText, txt.quitTip)

	// 绑定菜单引用并一次性补写就绪前暂存的动态状态。
	stateMu.Lock()
	statusItem = stItem
	showMenuItem = showItem
	quitMenuItem = quitItem
	autoStartItem = autoItem
	themeAutoItem = tAuto
	themeLightItem = tLight
	themeDarkItem = tDark
	quickItems = qItems
	tip := pendingTip
	stText := pendingStatus
	if stText != "" {
		lastStatus = stText
	}
	autoChecked := pendingAutoStart
	theme := pendingTheme
	mods := cloneModules(pendingModules)
	trayReady.Store(true)
	stateMu.Unlock()

	if tip != "" {
		systray.SetTooltip(tip)
	}
	menuMu.Lock()
	if stText != "" {
		stItem.SetTitle(stText)
	}
	applyAutoStartCheck(autoItem, autoChecked)
	applyThemeChecks(tAuto, tLight, tDark, theme)
	applyQuickNavVisibility(qItems, mods)
	menuMu.Unlock()

	// 汇总「快速前往」子菜单点击到单一 channel，避免每项重复写 select 分支。
	quickNavCh := make(chan string, 4)
	for _, qi := range qItems {
		item := qi.item
		viewKey := qi.spec.ViewKey
		go func() {
			for {
				select {
				case <-stopCh:
					return
				case <-item.ClickedCh:
					select {
					case quickNavCh <- viewKey:
					case <-stopCh:
						return
					}
				}
			}
		}()
	}

	go func() {
		for {
			select {
			case <-stopCh:
				return
			case <-showItem.ClickedCh:
				if opts.OnShow != nil {
					opts.OnShow()
				}
			case viewKey := <-quickNavCh:
				if opts.OnNavigate != nil {
					opts.OnNavigate(viewKey)
				}
			case <-settingsItem.ClickedCh:
				if opts.OnNavigate != nil {
					opts.OnNavigate("settings")
				}
			case <-autoItem.ClickedCh:
				stateMu.Lock()
				target := !pendingAutoStart
				stateMu.Unlock()
				next := target
				if opts.OnToggleAutoStart != nil {
					next = opts.OnToggleAutoStart(target)
				}
				SetAutoStartChecked(next)
			case <-tAuto.ClickedCh:
				SetTheme("auto")
				if opts.OnSetTheme != nil {
					opts.OnSetTheme("auto")
				}
			case <-tLight.ClickedCh:
				SetTheme("light")
				if opts.OnSetTheme != nil {
					opts.OnSetTheme("light")
				}
			case <-tDark.ClickedCh:
				SetTheme("dark")
				if opts.OnSetTheme != nil {
					opts.OnSetTheme("dark")
				}
			case <-dataDirItem.ClickedCh:
				if opts.OnOpenDataDir != nil {
					opts.OnOpenDataDir()
				}
			case <-logFileItem.ClickedCh:
				if opts.OnOpenLogFile != nil {
					opts.OnOpenLogFile()
				}
			case <-aboutItem.ClickedCh:
				if opts.OnNavigate != nil {
					opts.OnNavigate("about")
				}
			case <-quitItem.ClickedCh:
				MarkQuit()
				if opts.OnQuit != nil {
					opts.OnQuit()
				}
				return
			}
		}
	}()
}

// SetLocale 更新系统托盘标题与核心菜单语言（zh-CN / en / ja）。
// 托盘尚未就绪时先缓存语言，onReady 时生效；就绪后立即更新菜单项文案。
func SetLocale(locale string) {
	stateMu.Lock()
	trayLocale = locale
	ready := trayReady.Load()
	show := showMenuItem
	quit := quitMenuItem
	hasCustomTip := pendingTip != ""
	stateMu.Unlock()
	if !ready {
		return
	}
	txt := textsForLocale(locale)
	systray.SetTitle(txt.title)
	if !hasCustomTip {
		systray.SetTooltip(txt.tooltip)
	}
	menuMu.Lock()
	if show != nil {
		show.SetTitle(txt.showText)
		show.SetTooltip(txt.showTip)
	}
	if quit != nil {
		quit.SetTitle(txt.quitText)
		quit.SetTooltip(txt.quitTip)
	}
	menuMu.Unlock()
}

func applyAutoStartCheck(item *systray.MenuItem, checked bool) {
	if item == nil {
		return
	}
	if checked {
		item.Check()
	} else {
		item.Uncheck()
	}
}

func applyThemeChecks(autoItem, lightItem, darkItem *systray.MenuItem, theme string) {
	if autoItem == nil || lightItem == nil || darkItem == nil {
		return
	}
	switch NormalizeTheme(theme) {
	case "light":
		autoItem.Uncheck()
		lightItem.Check()
		darkItem.Uncheck()
	case "dark":
		autoItem.Uncheck()
		lightItem.Uncheck()
		darkItem.Check()
	default:
		autoItem.Check()
		lightItem.Uncheck()
		darkItem.Uncheck()
	}
}

func applyQuickNavVisibility(items []quickNavMenuItem, enabled map[string]bool) {
	for _, qi := range items {
		if qi.item == nil || qi.spec.Module == "" {
			continue
		}
		if isModuleVisible(enabled, qi.spec.Module) {
			qi.item.Show()
		} else {
			qi.item.Hide()
		}
	}
}

// SetTooltip 更新托盘悬浮提示，供 Go 侧资源采样循环每 2 秒写入实时数值。
// 可在任意 goroutine 调用；托盘尚未就绪时先暂存，onReady 里补写。
func SetTooltip(s string) {
	stateMu.Lock()
	pendingTip = s
	ready := trayReady.Load()
	stateMu.Unlock()
	if ready {
		systray.SetTooltip(s)
	}
}

// SetStatusSummary 更新托盘右键菜单顶部的实时资源概览行。
// 内容未变化时不触发底层 Win32 SetMenuItemInfo，减少菜单更新开销。
func SetStatusSummary(s string) {
	if s == "" {
		return
	}
	stateMu.Lock()
	pendingStatus = s
	if !trayReady.Load() || statusItem == nil {
		stateMu.Unlock()
		return
	}
	if s == lastStatus {
		stateMu.Unlock()
		return
	}
	lastStatus = s
	item := statusItem
	stateMu.Unlock()
	menuMu.Lock()
	item.SetTitle(s)
	menuMu.Unlock()
}

// SetAutoStartChecked 同步托盘菜单中「开机启动」复选框的勾选状态。
func SetAutoStartChecked(checked bool) {
	stateMu.Lock()
	pendingAutoStart = checked
	ready := trayReady.Load()
	item := autoStartItem
	stateMu.Unlock()
	if ready {
		menuMu.Lock()
		applyAutoStartCheck(item, checked)
		menuMu.Unlock()
	}
}

// SetTheme 同步托盘菜单中「外观主题」子菜单的勾选状态。
func SetTheme(theme string) {
	norm := NormalizeTheme(theme)
	stateMu.Lock()
	pendingTheme = norm
	ready := trayReady.Load()
	tAuto, tLight, tDark := themeAutoItem, themeLightItem, themeDarkItem
	stateMu.Unlock()
	if ready {
		menuMu.Lock()
		applyThemeChecks(tAuto, tLight, tDark, norm)
		menuMu.Unlock()
	}
}

// SetEnabledModules 按模块开关动态显示或隐藏托盘「快速前往」子菜单项。
func SetEnabledModules(enabled map[string]bool) {
	cloned := cloneModules(enabled)
	stateMu.Lock()
	pendingModules = cloned
	ready := trayReady.Load()
	items := quickItems
	stateMu.Unlock()
	if ready {
		menuMu.Lock()
		applyQuickNavVisibility(items, cloned)
		menuMu.Unlock()
	}
}

// Stop 移除托盘图标。应用退出时调用，避免残留托盘图标。
func Stop() {
	trayMu.Lock()
	if !trayActive {
		trayMu.Unlock()
		return
	}
	trayActive = false
	ch := trayStopCh
	trayStopCh = nil
	trayMu.Unlock()

	if ch != nil {
		close(ch)
	}
	trayReady.Store(false)
	systray.Quit()
}
