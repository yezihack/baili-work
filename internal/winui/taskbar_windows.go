//go:build windows

package winui

import (
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// CLSID_TaskbarList / IID_ITaskbarList3，来自 Windows SDK shobjidl_core.h。
var (
	clsidTaskbarList = windows.GUID{
		Data1: 0x56FDF344, Data2: 0xFD6D, Data3: 0x11D0,
		Data4: [8]byte{0x95, 0x8A, 0x00, 0x60, 0x97, 0xC9, 0xA0, 0x90},
	}
	iidTaskbarList3 = windows.GUID{
		Data1: 0xEA1AFB91, Data2: 0x9E28, Data3: 0x4B86,
		Data4: [8]byte{0x90, 0xE9, 0x9E, 0x9F, 0x8A, 0x5E, 0xEF, 0xAF},
	}
)

// TBPFLAG：任务栏进度条状态。
const (
	tbpfNoProgress = 0x0
	tbpfNormal     = 0x2 // 绿
	tbpfError      = 0x4 // 红
	tbpfPaused     = 0x8 // 黄
)

// taskbarVtbl 是 ITaskbarList3 的方法表（IUnknown 3 + ITaskbarList 5 +
// ITaskbarList2 1 + ITaskbarList3 12）。只声明到 SetOverlayIcon 为止，
// 后续方法（缩略图工具栏等）用不到。
type taskbarVtbl struct {
	QueryInterface, AddRef, Release                       uintptr
	HrInit, AddTab, DeleteTab, ActivateTab, SetActiveAlt  uintptr
	MarkFullscreenWindow                                  uintptr
	SetProgressValue, SetProgressState                    uintptr
	RegisterTab, UnregisterTab, SetTabOrder, SetTabActive uintptr
	ThumbBarAddButtons, ThumbBarUpdateButtons             uintptr
	ThumbBarSetImageList                                  uintptr
	SetOverlayIcon                                        uintptr
}

type taskbarList3 struct{ vtbl *taskbarVtbl }

// Taskbar 在应用主窗口的任务栏按钮上绘制占比进度条与叠加角标。
//
// 每次 Set 都在当前 OS 线程重新 CoCreateInstance：ITaskbarList3 由 explorer
// 实现为 apartment-threaded，缓存接口指针跨 Go goroutine（线程会迁移）调用不稳妥。
// 2 秒一次创建 COM 对象的开销可以忽略，换来的是线程模型上的绝对安全。
type Taskbar struct {
	hwnd uintptr

	// badge* 缓存上一次的角标：文字没变就不重建 HICON（重建会让任务栏重绘闪一下），
	// 旧的 HICON 保留到新的设置成功之后再销毁，避免系统短暂持有已释放的句柄。
	badgeMu   sync.Mutex
	badgeText string
	badgeIcon uintptr
}

func NewTaskbar() (*Taskbar, error) {
	hwnd, err := FindMainWindow()
	if err != nil {
		return nil, err
	}
	return &Taskbar{hwnd: hwnd}, nil
}

// Set 用 0–100 的占用率更新进度条；>=85% 红色、>=70% 黄色，其余绿色。
func (t *Taskbar) Set(percent float64) {
	if t == nil {
		return
	}
	p := percent
	if p < 0 {
		p = 0
	}
	if p > 100 {
		p = 100
	}
	state := uintptr(tbpfNormal)
	switch {
	case p >= 85:
		state = tbpfError
	case p >= 70:
		state = tbpfPaused
	}
	t.withTaskbar(func(obj *taskbarList3) {
		// total 固定 1000，让一位小数百分比也能体现在条宽上。
		completed := uintptr(uint64(p * 10))
		syscall.SyscallN(obj.vtbl.SetProgressValue,
			uintptr(unsafe.Pointer(obj)), t.hwnd, completed, 1000)
		syscall.SyscallN(obj.vtbl.SetProgressState,
			uintptr(unsafe.Pointer(obj)), t.hwnd, state)
	})
}

// Clear 去掉进度条（用户关闭该设置或应用退出时调用）。
func (t *Taskbar) Clear() {
	if t == nil {
		return
	}
	t.withTaskbar(func(obj *taskbarList3) {
		syscall.SyscallN(obj.vtbl.SetProgressState,
			uintptr(unsafe.Pointer(obj)), t.hwnd, uintptr(tbpfNoProgress))
	})
}

// SetBadge 在任务栏图标右下角叠加一枚半透明胶囊角标（如 "51%"）。
//
// 任务栏按钮的文字与进度条都由 explorer 绘制，系统只开放了这一个可自绘的
// 图层；角标实际尺寸约为主图标的一半，因此只能承载百分比这类极短文本。
// 文字为空等价于 ClearBadge。
func (t *Taskbar) SetBadge(text string) {
	if t == nil {
		return
	}
	if text == "" {
		t.ClearBadge()
		return
	}
	t.badgeMu.Lock()
	defer t.badgeMu.Unlock()
	if t.badgeText == text && t.badgeIcon != 0 {
		return
	}
	icon, err := drawBadgeIcon(text)
	if err != nil || icon == 0 {
		return
	}
	desc, _ := windows.UTF16PtrFromString("资源占用")
	ok := t.withTaskbar(func(obj *taskbarList3) {
		syscall.SyscallN(obj.vtbl.SetOverlayIcon,
			uintptr(unsafe.Pointer(obj)), t.hwnd, icon, uintptr(unsafe.Pointer(desc)))
	})
	if !ok {
		destroyIcon(icon)
		return
	}
	old := t.badgeIcon
	t.badgeIcon = icon
	t.badgeText = text
	if old != 0 {
		destroyIcon(old)
	}
}

// ClearBadge 移除叠加角标。
func (t *Taskbar) ClearBadge() {
	if t == nil {
		return
	}
	t.badgeMu.Lock()
	defer t.badgeMu.Unlock()
	if t.badgeIcon == 0 && t.badgeText == "" {
		return
	}
	t.withTaskbar(func(obj *taskbarList3) {
		syscall.SyscallN(obj.vtbl.SetOverlayIcon,
			uintptr(unsafe.Pointer(obj)), t.hwnd, 0, 0)
	})
	if t.badgeIcon != 0 {
		destroyIcon(t.badgeIcon)
	}
	t.badgeIcon = 0
	t.badgeText = ""
}

// withTaskbar 返回是否成功拿到 ITaskbarList3 并执行了 fn。
func (t *Taskbar) withTaskbar(fn func(*taskbarList3)) bool {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if coInitialize() {
		defer coUninitialize()
	}
	var raw unsafe.Pointer
	if hr := coCreateInstance(&clsidTaskbarList, &iidTaskbarList3, &raw); hr != 0 || raw == nil {
		return false
	}
	obj := (*taskbarList3)(raw)
	defer syscall.SyscallN(obj.vtbl.Release, uintptr(unsafe.Pointer(obj)))
	syscall.SyscallN(obj.vtbl.HrInit, uintptr(unsafe.Pointer(obj)))
	fn(obj)
	return true
}
