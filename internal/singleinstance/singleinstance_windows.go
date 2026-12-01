//go:build windows

// Package singleinstance 保证桌面应用同一时刻只有一个实例在运行。
//
// 为什么需要（来自实际事故）：点窗口 X 时程序隐藏到托盘而非退出，用户记不清
// 它还在后台，于是反复双击 exe。每个新实例都会去打开同一个 baili-work.db，
// 多个进程争抢 SQLite 写锁，日志出现大量 SQLITE_BUSY，新实例的窗口初始化被
// 拖慢甚至失败——用户看到的正是「双击没反应、没有窗口」。
//
// 实现：命名 Mutex 做跨进程互斥。第一个实例持有 Mutex 并正常启动；后续实例
// 检测到 Mutex 已存在，就把第一个实例的窗口恢复显示并置顶，然后自行退出。
// Mutex 由进程持有，进程退出（含崩溃）时系统自动释放，无需手动清理，也不会
// 像锁文件那样在强杀后留下「幽灵锁」。
package singleinstance

import (
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/yezihack/baili-work/internal/winui"
)

// mutexName 会话级命名 Mutex。用 Local\ 前缀而非 Global\：创建 Global 对象需要
// SeCreateGlobalPrivilege，普通用户/受限令牌下会返回 ACCESS_DENIED，导致保护
// 失效。单实例的目的是防止「同一桌面反复双击」，会话内互斥（Local\）已足够，
// 且对所有权限级别都可靠。后缀固定，避免版本间拼写漂移。
const mutexName = `Local\bailiwork-single-instance`

const mutexAllAccess = uintptr(0x1F0001) // MUTEX_ALL_ACCESS

var (
	modKernel32      = windows.NewLazySystemDLL("kernel32.dll")
	procOpenMutexW   = modKernel32.NewProc("OpenMutexW")
	procCreateMutexW = modKernel32.NewProc("CreateMutexW")
)

// Guard 持有单实例 Mutex 的句柄；只要它不被 Close，本进程就是唯一实例。
// 调用 Release 会在进程退出前主动释放（通常无需调用，进程退出自动释放）。
type Guard struct {
	handle windows.Handle
}

// Acquire 尝试成为唯一实例。
//
// 返回 (guard, isFirst, err)：
//   - isFirst=true：本进程是唯一实例，调用方正常启动，退出前可 guard.Close()；
//   - isFirst=false：已有实例在运行，本函数已尝试唤醒它的窗口，调用方应立即退出；
//   - err：仅系统级失败（如无法创建 Mutex），调用方应降级为「允许多开」而非阻断启动。
func Acquire() (*Guard, bool, error) {
	name, err := windows.UTF16PtrFromString(mutexName)
	if err != nil {
		return nil, false, err
	}

	// CreateMutexW: bInitialOwner=1。若此前不存在则创建并获得所有权；若已存在，
	// 返回已存在对象的句柄，GetLastError 为 ERROR_ALREADY_EXISTS（x/sys 的 Call
	// 把它作为 error 返回，即使 h 非零也需检查）。
	h, _, callErr := procCreateMutexW.Call(0, 1, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		return nil, false, callErr
	}
	if callErr == windows.ERROR_ALREADY_EXISTS {
		// 已有实例：句柄属于已存在对象，关掉自己的引用，转去唤醒对方窗口。
		_ = windows.CloseHandle(windows.Handle(h))
		winui.ActivateExistingWindow()
		return nil, false, nil
	}
	return &Guard{handle: windows.Handle(h)}, true, nil
}

// Close 释放本进程持有的 Mutex。幂等。
func (g *Guard) Close() {
	if g == nil || g.handle == 0 {
		return
	}
	_ = windows.CloseHandle(g.handle)
	g.handle = 0
}

// IsRunning 只查询是否已有实例在运行，不改变任何状态。
// 供诊断/测试使用：能 Open 到具名 Mutex 即说明有实例持有。
func IsRunning() bool {
	name, err := windows.UTF16PtrFromString(mutexName)
	if err != nil {
		return false
	}
	h, _, callErr := procOpenMutexW.Call(mutexAllAccess, 0, uintptr(unsafe.Pointer(name)))
	if callErr != nil || h == 0 {
		return false
	}
	_ = windows.CloseHandle(windows.Handle(h))
	return true
}
