//go:build windows

// Package singleinstance 保证桌面应用同一时刻只有一个实例在运行。
//
// 为什么需要（来自实际事故）：点窗口 X 时程序隐藏到托盘而非退出，用户记不清
// 它还在后台，于是反复双击 exe。每个新实例都会去打开同一个 baili-work.db，
// 多个进程争抢 SQLite 写锁，日志出现大量 SQLITE_BUSY，新实例的窗口初始化被
// 拖慢甚至失败——用户看到的正是「双击没反应、没有窗口」。
//
// 同样来自实际事故（2026-12-11 / 2026-12-16）：前一个实例刚刚点「退出」、主窗口
// 已销毁但尾部资源清理尚未完全结束时，用户紧接着双击新版 exe。此时互斥锁仍在，
// 若不判断「是否真有存活窗口」就直接静默退出，用户看到的同样是「双击无法运行」。
// 因此本包在发现互斥锁存在但未找到任何存活窗口时，会短时轮询等待旧实例释放锁；
// 一旦释放即接管启动，若超时仍无窗口则明确返回 StuckWithoutWindow 由上层提示用户。
package singleinstance

import (
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/yezihack/baili-work/internal/winui"
)

// mutexName 会话级命名 Mutex。用 Local\ 前缀而非 Global\：创建 Global 对象需要
// SeCreateGlobalPrivilege，普通用户/受限令牌下会返回 ACCESS_DENIED，导致保护
// 失效。单实例的目的是防止「同一桌面反复双击」，会话内互斥（Local\）已足够，
// 且对所有权限级别都可靠。后缀固定，避免版本间拼写漂移。
const mutexName = `Local\bailiwork-single-instance`

const (
	mutexAllAccess      = uintptr(0x1F0001) // MUTEX_ALL_ACCESS
	defaultWaitLimit    = 6 * time.Second
	defaultPollInterval = 200 * time.Millisecond
)

var (
	modKernel32      = windows.NewLazySystemDLL("kernel32.dll")
	procOpenMutexW   = modKernel32.NewProc("OpenMutexW")
	procCreateMutexW = modKernel32.NewProc("CreateMutexW")
	procReleaseMutex = modKernel32.NewProc("ReleaseMutex")
)

// Guard 持有单实例 Mutex 的句柄；只要它不被 Close，本进程就是唯一实例。
// Close 幂等且并发安全，可在 OnShutdown 关闭数据库后提前释放，避免退出尾部清理阻塞下次启动。
type Guard struct {
	mu     sync.Mutex
	handle windows.Handle
}

// Acquire 尝试成为唯一实例。
//
// 行为约定：
//   - Mutex 不存在：立即获取并返回 Result{IsFirst: true}；
//   - Mutex 已存在且找到存活的 wailsWindow：唤醒该窗口并返回 Result{IsFirst: false, Activated: true}；
//   - Mutex 已存在但未找到窗口（常见于前序实例正在退出或尚未建窗）：最多轮询等待 6 秒，
//     若前序实例释放锁则接管启动；若期间窗口出现则唤醒退出；超时仍无窗口则返回 StuckWithoutWindow=true；
//   - err 非空仅代表系统级调用失败，调用方应降级放行而非阻断启动。
func Acquire() (*Guard, Result, error) {
	return acquireWith(mutexName, winui.ActivateExistingWindow, defaultWaitLimit, defaultPollInterval)
}

func acquireWith(name string, activate func() bool, waitLimit, interval time.Duration) (*Guard, Result, error) {
	namePtr, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return nil, Result{}, err
	}

	tryCreate := func() (windows.Handle, bool, error) {
		h, _, callErr := procCreateMutexW.Call(0, 1, uintptr(unsafe.Pointer(namePtr)))
		if h == 0 {
			return 0, false, callErr
		}
		if callErr == windows.ERROR_ALREADY_EXISTS {
			_ = windows.CloseHandle(windows.Handle(h))
			return 0, false, nil
		}
		return windows.Handle(h), true, nil
	}

	h, acquired, err := tryCreate()
	if err != nil {
		return nil, Result{}, err
	}
	if acquired {
		return &Guard{handle: h}, Result{IsFirst: true}, nil
	}

	// 已有实例持有互斥锁：先尝试唤醒对方窗口；若对方是正常在托盘/后台运行的实例，直接置前并退出。
	if activate != nil && activate() {
		return nil, Result{IsFirst: false, Activated: true}, nil
	}

	// 互斥锁存在但未找到任何工作台窗口：大概率是前序实例刚点退出（窗口已毁、清理收尾中）或刚启动尚未建窗。
	// 短时轮询等待对方释放锁或完成建窗，避免用户退出后立刻双击却遇到「无声退出」。
	if waitLimit <= 0 {
		return nil, Result{IsFirst: false, StuckWithoutWindow: true}, nil
	}
	if interval <= 0 {
		interval = 50 * time.Millisecond
	}

	start := time.Now()
	deadline := start.Add(waitLimit)
	for time.Now().Before(deadline) {
		time.Sleep(interval)
		h, acquired, err = tryCreate()
		if err != nil {
			return nil, Result{}, err
		}
		if acquired {
			return &Guard{handle: h}, Result{IsFirst: true, Waited: time.Since(start)}, nil
		}
		if activate != nil && activate() {
			return nil, Result{IsFirst: false, Activated: true, Waited: time.Since(start)}, nil
		}
	}

	return nil, Result{
		IsFirst:            false,
		Activated:          false,
		Waited:             time.Since(start),
		StuckWithoutWindow: true,
	}, nil
}

// Close 释放本进程持有的 Mutex。幂等且并发安全。
func (g *Guard) Close() {
	if g == nil {
		return
	}
	g.mu.Lock()
	h := g.handle
	g.handle = 0
	g.mu.Unlock()
	if h == 0 {
		return
	}
	_, _, _ = procReleaseMutex.Call(uintptr(h))
	_ = windows.CloseHandle(h)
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
