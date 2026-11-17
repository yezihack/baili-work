//go:build windows

// Package winui 封装工作台需要的 Windows 原生 UI 能力：任务栏按钮进度条
// （ITaskbarList3）。系统托盘复用 internal/tray（getlantern/systray），本包不重复实现。
//
// 只依赖 golang.org/x/sys/windows 与 syscall，不引入 CGO 或第三方 GUI 库，
// 与 internal/ports、internal/gpu 的做法一致。进度条由 Go 侧后台 goroutine 驱动，
// 不依赖 WebView 定时器，因此窗口最小化 / 隐藏到托盘时仍在更新。
package winui

import (
	"errors"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	modUser32 = windows.NewLazySystemDLL("user32.dll")
	modOle32  = windows.NewLazySystemDLL("ole32.dll")

	procEnumWindows              = modUser32.NewProc("EnumWindows")
	procGetWindowThreadProcessId = modUser32.NewProc("GetWindowThreadProcessId")
	procGetClassNameW            = modUser32.NewProc("GetClassNameW")
	procShowWindow               = modUser32.NewProc("ShowWindow")
	procSetForegroundWindow      = modUser32.NewProc("SetForegroundWindow")
	procBringWindowToTop         = modUser32.NewProc("BringWindowToTop")
	procSetWindowLongPtrW        = modUser32.NewProc("SetWindowLongPtrW")
	procCallWindowProcW          = modUser32.NewProc("CallWindowProcW")
	procDefWindowProc            = modUser32.NewProc("DefWindowProcW")

	procCoInitializeEx   = modOle32.NewProc("CoInitializeEx")
	procCoUninitialize   = modOle32.NewProc("CoUninitialize")
	procCoCreateInstance = modOle32.NewProc("CoCreateInstance")
)

const (
	clsctxAll               = 0x17 // CLSCTX_INPROC_SERVER | INPROC_HANDLER | LOCAL_SERVER | REMOTE_SERVER
	coinitApartmentThreaded = 0x2
)

// ErrUnsupported 在能力不可用时返回（非 Windows 平台或系统组件初始化失败）。
var ErrUnsupported = errors.New("当前系统不支持该原生 UI 能力")

// enumResult 是 EnumWindows 回调的跨函数输出（回调必须是普通函数，不能捕获变量）。
var enumResult uintptr

var enumWindowsCallback = syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
	var pid uint32
	procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid != windows.GetCurrentProcessId() {
		return 1
	}
	var cls [128]uint16
	procGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&cls[0])), uintptr(len(cls)))
	if windows.UTF16ToString(cls[:]) == "wailsWindow" {
		enumResult = hwnd
		return 0
	}
	return 1
})

// FindMainWindow 找到 Wails 创建的主窗口句柄。
//
// Wails v2 没有暴露 HWND，但窗口类名固定为 wailsWindow；按「同进程 + 类名」
// 双重匹配比按标题找更可靠（标题可能被改掉，FindWindowW 也可能命中别的实例）。
func FindMainWindow() (uintptr, error) {
	enumResult = 0
	procEnumWindows.Call(enumWindowsCallback, 0)
	if enumResult == 0 {
		return 0, errors.New("未找到 Wails 主窗口（wailsWindow）")
	}
	return enumResult, nil
}

// activateCallback 跨进程匹配的枚举回调：找「非当前进程」的 wailsWindow 窗口。
// 复用 enumResult 作为跨函数输出（与 FindMainWindow 共用，调用串行、不会并发）。
// 必须是包级单例——syscall.NewCallback 生成的 trampoline 无法被 GC 回收，
// 每次调用都新建会造成 trampoline 泄漏。
var activateCallback = syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
	var pid uint32
	procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid == windows.GetCurrentProcessId() {
		return 1
	}
	var cls [128]uint16
	procGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&cls[0])), uintptr(len(cls)))
	if windows.UTF16ToString(cls[:]) != "wailsWindow" {
		return 1
	}
	enumResult = hwnd
	return 0
})

// ActivateExistingWindow 唤醒「另一个实例」的主窗口：恢复显示（点 X 后窗口被
// 隐藏到托盘）+ 置顶。供单实例保护调用——第二次双击时本进程即将退出，需要把
// 已经在后台运行的那一个实例带到前台，否则用户会以为「双击没反应」。
//
// 这里不能复用 FindMainWindow（它只找当前进程）；按「非当前 PID + 类名」
// 跨进程匹配。返回是否找到并尝试激活（前台置顶是否最终生效取决于 Windows
// 前台窗口策略，但恢复显示 SW_RESTORE 通常总能成功）。
func ActivateExistingWindow() bool {
	enumResult = 0
	procEnumWindows.Call(activateCallback, 0)
	if enumResult == 0 {
		return false
	}
	const swRestore = 9
	procShowWindow.Call(enumResult, swRestore)
	procBringWindowToTop.Call(enumResult)
	procSetForegroundWindow.Call(enumResult)
	return true
}

// ---------------------------------------------------------------------------
// 托盘图标左键/双击唤醒主窗口
// ---------------------------------------------------------------------------
//
// 背景：getlantern/systray v1.2.2 把托盘图标的 WM_LBUTTONUP 和 WM_RBUTTONUP
// 都当成「弹出菜单」。于是用户左键或双击托盘图标时只会看到一个菜单（双击甚至
// 会开了又立刻关），非常反直觉——多数 Windows 应用的托盘图标左键/双击应当直接
// 显示主窗口，右键才是菜单。
//
// 该库没有提供点击回调，这里用「子类化」绕过：给它创建的 SystrayClass 隐藏窗口
// 替换窗口过程，拦下左键消息转成「显示主窗口」，其余消息原样交给原过程，
// 右键菜单因此保持不变。

const (
	gwlpWndProc     = ^uintptr(3) // GWLP_WNDPROC = -4（64 位补码）
	wmButtonUpLeft  = 0x0202      // WM_LBUTTONUP
	wmButtonDblLeft = 0x0203      // WM_LBUTTONDBLCLK
	systrayWndClass = "SystrayClass"

	// wmSystrayCallback 是 getlantern/systray 注册的托盘回调消息（WM_USER+1）。
	// 关键：托盘图标的鼠标事件不是直接以 WM_LBUTTONUP 发给窗口，而是统一以
	// 这条回调消息投递，真正的键码放在 lParam 里。因此必须按 msg==该值 &&
	// lParam==左键 来识别，不能直接匹配 msg。
	wmSystrayCallback = 0x0401
)

var (
	trayClickFn    func()
	trayOldProc    uintptr
	traySystrayHwd uintptr // 找到的 SystrayClass 窗口句柄

	// systrayHwndEnum 在「当前进程」内查找 SystrayClass 隐藏窗口。
	// 单独用一个结果变量，避免与 FindMainWindow/ActivateExistingWindow 共用的
	// enumResult 产生并发写。
	systrayHwndEnum = syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		var pid uint32
		procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
		if pid != windows.GetCurrentProcessId() {
			return 1
		}
		var cls [128]uint16
		procGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&cls[0])), uintptr(len(cls)))
		if windows.UTF16ToString(cls[:]) != systrayWndClass {
			return 1
		}
		traySystrayHwd = hwnd
		return 0
	})

	// traySubclassProc 替换后的窗口过程。回调运行在 systray 自己的消息线程上，
	// 这里必须自带 recover：Go 回调里 panic 会直接穿透到外部栈导致进程崩溃。
	traySubclassProc = syscall.NewCallback(func(hwnd, msg, wparam, lparam uintptr) uintptr {
		defer func() { _ = recover() }()
		if msg == wmSystrayCallback && (lparam == wmButtonUpLeft || lparam == wmButtonDblLeft) {
			if fn := trayClickFn; fn != nil {
				fn()
			}
			return 0 // 吞掉左键/双击，阻止 systray 弹菜单
		}
		if trayOldProc != 0 {
			r, _, _ := procCallWindowProcW.Call(trayOldProc, hwnd, msg, wparam, lparam)
			return r
		}
		r, _, _ := procDefWindowProc.Call(hwnd, msg, wparam, lparam)
		return r
	})
)

// InstallTrayClickHandler 安装托盘左键/双击回调（onClick 通常用于显示主窗口）。
//
// systray.Run 在独立 goroutine 里异步创建窗口，因此这里轮询等待窗口出现
// （最多约 10 秒）。返回是否成功子类化；失败时托盘仍可用（只是左键仍弹菜单）。
// 必须在 systray 初始化后调用，可在任意 goroutine 中调用。
func InstallTrayClickHandler(onClick func()) bool {
	trayClickFn = onClick
	for i := 0; i < 50; i++ {
		traySystrayHwd = 0
		procEnumWindows.Call(systrayHwndEnum, 0)
		if traySystrayHwd != 0 {
			old, _, callErr := procSetWindowLongPtrW.Call(
				traySystrayHwd, gwlpWndProc, traySubclassProc)
			if old == 0 {
				// 某些情况下返回 0 是合法旧值，但配合 callErr 判断失败
				if callErr != nil {
					return false
				}
			}
			trayOldProc = old
			return true
		}
		time.Sleep(200 * time.Millisecond)
	}
	return false
}

// coInitialize 在当前 OS 线程初始化 COM，返回是否需要配对 CoUninitialize。
func coInitialize() bool {
	r, _, _ := procCoInitializeEx.Call(0, coinitApartmentThreaded)
	return r == 0 || r == 1 // S_OK / S_FALSE
}

func coUninitialize() {
	procCoUninitialize.Call()
}

// coCreateInstance 是 ole32!CoCreateInstance 的薄封装。
func coCreateInstance(clsid, iid *windows.GUID, out *unsafe.Pointer) uintptr {
	r, _, _ := procCoCreateInstance.Call(
		uintptr(unsafe.Pointer(clsid)), 0, clsctxAll,
		uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(out)),
	)
	return r
}
