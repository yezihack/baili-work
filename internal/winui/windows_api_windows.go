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
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	modUser32   = windows.NewLazySystemDLL("user32.dll")
	modOle32    = windows.NewLazySystemDLL("ole32.dll")
	modKernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procEnumWindows              = modUser32.NewProc("EnumWindows")
	procGetWindowThreadProcessId = modUser32.NewProc("GetWindowThreadProcessId")
	procGetClassNameW            = modUser32.NewProc("GetClassNameW")
	procShowWindow               = modUser32.NewProc("ShowWindow")
	procIsIconic                 = modUser32.NewProc("IsIconic")
	procIsZoomed                 = modUser32.NewProc("IsZoomed")
	procIsWindowVisible          = modUser32.NewProc("IsWindowVisible")
	procGetForegroundWindow      = modUser32.NewProc("GetForegroundWindow")
	procAttachThreadInput        = modUser32.NewProc("AttachThreadInput")
	procSetForegroundWindow      = modUser32.NewProc("SetForegroundWindow")
	procBringWindowToTop         = modUser32.NewProc("BringWindowToTop")
	procSetWindowLongPtrW        = modUser32.NewProc("SetWindowLongPtrW")
	procCallWindowProcW          = modUser32.NewProc("CallWindowProcW")
	procDefWindowProc            = modUser32.NewProc("DefWindowProcW")
	procMessageBoxW              = modUser32.NewProc("MessageBoxW")

	procGetCurrentThreadId = modKernel32.NewProc("GetCurrentThreadId")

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
// 跨进程匹配。返回是否找到并尝试激活。
//
// 关键：置顶必须走 bringWindowToFront 的 AttachThreadInput 流程。Windows 前台锁
// 会拒绝「非前台进程」直接 SetForegroundWindow——恰好就是二次双击时本进程的
// 处境，直接调用会被静默忽略，SW_RESTORE 虽然恢复了窗口，但它仍沉在其他窗口
// 后面，用户看到的就是「双击没反应」。实测该场景 foreground 停在其他进程窗口，
// 附加前台线程后才能成功激活。
func ActivateExistingWindow() bool {
	enumResult = 0
	procEnumWindows.Call(activateCallback, 0)
	if enumResult == 0 {
		return false
	}
	const swRestore = 9
	procShowWindow.Call(enumResult, swRestore)
	bringWindowToFront(enumResult)
	return true
}

// BringMainWindowToFront 恢复并置前当前进程的 Wails 主窗口。
// 从系统托盘左键或右键菜单唤醒时，单纯调用 Wails WindowShow 在其它前台窗口存在时
// 可能停在后台；若窗口处于最小化则 SW_RESTORE，否则 SW_SHOW（保留最大化状态），
// 再通过 AttachThreadInput 将窗口真正带到前台。
func BringMainWindowToFront() bool {
	hwnd, err := FindMainWindow()
	if err != nil || hwnd == 0 {
		return false
	}
	const (
		swShow    = 5
		swRestore = 9
	)
	if iconic, _, _ := procIsIconic.Call(hwnd); iconic != 0 {
		procShowWindow.Call(hwnd, swRestore)
	} else {
		procShowWindow.Call(hwnd, swShow)
	}
	bringWindowToFront(hwnd)
	return true
}

// MainWindowSnapshot 记录主窗口在某一时刻的显示状态（可见 / 最小化 / 最大化），
// 供锁屏等临时接管窗口的场景在结束后按原样恢复（例如锁屏前隐藏到托盘则结束后仍隐藏）。
// Valid=false 表示未找到主窗口或平台不支持，调用方应跳过恢复动作。
type MainWindowSnapshot struct {
	Valid   bool
	Visible bool
	Iconic  bool
	Zoomed  bool
}

// CaptureMainWindowState 读取当前进程 Wails 主窗口的显示状态快照。
// 任意 goroutine 均可调用；不修改窗口，只读查询。
func CaptureMainWindowState() MainWindowSnapshot {
	hwnd, err := FindMainWindow()
	if err != nil || hwnd == 0 {
		return MainWindowSnapshot{}
	}
	vis, _, _ := procIsWindowVisible.Call(hwnd)
	ico, _, _ := procIsIconic.Call(hwnd)
	zoom, _, _ := procIsZoomed.Call(hwnd)
	return MainWindowSnapshot{
		Valid:   true,
		Visible: vis != 0,
		Iconic:  ico != 0,
		Zoomed:  zoom != 0,
	}
}

// bringWindowToFront 把 hwnd 真正置前（调用方已先 ShowWindow 恢复显示）。
//
// Windows 的前台锁规则：只有获得用户输入的进程才能调用 SetForegroundWindow
// 把窗口切到前台。二次双击 exe 时，发起唤醒的是刚启动的 second instance，
// 它没有用户输入凭据，直接调用会被系统静默丢弃（返回值也不可靠）。
// 绕过办法：把当前线程 AttachThreadInput 到前台窗口所属线程，共享输入队列后
// 再置前；操作完成必须 Detach，否则两个线程的输入状态会持续耦合。
//
// 必须锁定 OS 线程：AttachThreadInput 授予的前台权限绑定在调用线程上，而 Go
// 协程可被调度到另一线程——那样 GetCurrentThreadId 拿到的线程与真正调用
// SetForegroundWindow 的线程不是同一个，前台锁依旧会拦截。与同包 Taskbar 的
// withTaskbar 一样，用 runtime.LockOSThread 把整段调用钉在同一线程。
// 这些均为 user32/kernel32 的裸调用，无 CGO。
func bringWindowToFront(hwnd uintptr) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	fgHwnd, _, _ := procGetForegroundWindow.Call()
	fgThread, _, _ := procGetWindowThreadProcessId.Call(fgHwnd, 0)
	curThread, _, _ := procGetCurrentThreadId.Call()

	if shouldAttachThreadInput(fgHwnd, fgThread, curThread) {
		// AttachThreadInput(idAttach, idAttachTo, fAttach=TRUE)。
		_, _, _ = procAttachThreadInput.Call(curThread, fgThread, 1)
		// 无论置前是否生效都必须解除附加，避免输入队列长期耦合。
		defer procAttachThreadInput.Call(curThread, fgThread, 0)
	}

	procBringWindowToTop.Call(hwnd)
	procSetForegroundWindow.Call(hwnd)
}

// shouldAttachThreadInput 判断是否需要临时把当前线程附加到前台窗口线程。
// 没有前台窗口、线程 ID 缺失、或本来就是同一线程时都不应附加：附加到自身
// 无意义，而缺失的 ID 会让 AttachThreadInput 失败并留下不一致状态。
func shouldAttachThreadInput(fgHwnd, fgThread, curThread uintptr) bool {
	return fgHwnd != 0 && fgThread != 0 && curThread != 0 && fgThread != curThread
}

// ShowWarningBox 弹出原生 Windows 警告对话框。
// 仅用于启动早期尚未创建 WebView 窗口却无法继续的极端场景，避免 GUI 子系统双击时无声退出。
func ShowWarningBox(title, message string) {
	tPtr, err := windows.UTF16PtrFromString(title)
	if err != nil {
		return
	}
	mPtr, err := windows.UTF16PtrFromString(message)
	if err != nil {
		return
	}
	const (
		mbOK            = 0x00000000
		mbIconWarning   = 0x00000030
		mbSetForeground = 0x00010000
		mbTopmost       = 0x00040000
	)
	_, _, _ = procMessageBoxW.Call(0, uintptr(unsafe.Pointer(mPtr)), uintptr(unsafe.Pointer(tPtr)), mbOK|mbIconWarning|mbSetForeground|mbTopmost)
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
