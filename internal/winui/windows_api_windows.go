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
