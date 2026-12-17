//go:build windows

package health

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/yezihack/baili-work/internal/winui"
)

var (
	modUser32   = windows.NewLazySystemDLL("user32.dll")
	modGdi32    = windows.NewLazySystemDLL("gdi32.dll")
	modKernel32 = windows.NewLazySystemDLL("kernel32.dll")
	modWtsapi32 = windows.NewLazySystemDLL("wtsapi32.dll")

	procGetLastInputInfo         = modUser32.NewProc("GetLastInputInfo")
	procEnumWindows              = modUser32.NewProc("EnumWindows")
	procIsWindowVisible          = modUser32.NewProc("IsWindowVisible")
	procIsIconic                 = modUser32.NewProc("IsIconic")
	procGetWindowThreadProcessId = modUser32.NewProc("GetWindowThreadProcessId")
	procGetWindowTextLengthW     = modUser32.NewProc("GetWindowTextLengthW")
	procGetWindowTextW           = modUser32.NewProc("GetWindowTextW")
	procGetClassNameW            = modUser32.NewProc("GetClassNameW")
	procSendMessageTimeoutW      = modUser32.NewProc("SendMessageTimeoutW")
	procSetWindowsHookExW        = modUser32.NewProc("SetWindowsHookExW")
	procUnhookWindowsHookEx      = modUser32.NewProc("UnhookWindowsHookEx")
	procCallNextHookEx           = modUser32.NewProc("CallNextHookEx")
	procGetMessageW              = modUser32.NewProc("GetMessageW")
	procTranslateMessage         = modUser32.NewProc("TranslateMessage")
	procDispatchMessageW         = modUser32.NewProc("DispatchMessageW")
	procPostThreadMessageW       = modUser32.NewProc("PostThreadMessageW")
	procRegisterClassExW         = modUser32.NewProc("RegisterClassExW")
	procCreateWindowExW          = modUser32.NewProc("CreateWindowExW")
	procDestroyWindow            = modUser32.NewProc("DestroyWindow")
	procDefWindowProcW           = modUser32.NewProc("DefWindowProcW")
	procShowWindow               = modUser32.NewProc("ShowWindow")
	procSetWindowPos             = modUser32.NewProc("SetWindowPos")
	procGetWindowLongPtrW        = modUser32.NewProc("GetWindowLongPtrW")
	procSetWindowLongPtrW        = modUser32.NewProc("SetWindowLongPtrW")
	procGetWindowPlacement       = modUser32.NewProc("GetWindowPlacement")
	procSetWindowPlacement       = modUser32.NewProc("SetWindowPlacement")
	procGetForegroundWindow      = modUser32.NewProc("GetForegroundWindow")
	procSetForegroundWindow      = modUser32.NewProc("SetForegroundWindow")
	procBringWindowToTop         = modUser32.NewProc("BringWindowToTop")
	procAttachThreadInput        = modUser32.NewProc("AttachThreadInput")
	procEnumDisplayMonitors      = modUser32.NewProc("EnumDisplayMonitors")
	procMonitorFromWindow        = modUser32.NewProc("MonitorFromWindow")
	procGetMonitorInfoW          = modUser32.NewProc("GetMonitorInfoW")
	procInvalidateRect           = modUser32.NewProc("InvalidateRect")
	procBeginPaint               = modUser32.NewProc("BeginPaint")
	procEndPaint                 = modUser32.NewProc("EndPaint")
	procFillRect                 = modUser32.NewProc("FillRect")
	procDrawTextW                = modUser32.NewProc("DrawTextW")
	procGetClientRect            = modUser32.NewProc("GetClientRect")

	procCreateSolidBrush       = modGdi32.NewProc("CreateSolidBrush")
	procDeleteObject           = modGdi32.NewProc("DeleteObject")
	procCreateFontW            = modGdi32.NewProc("CreateFontW")
	procSelectObject           = modGdi32.NewProc("SelectObject")
	procSetTextColor           = modGdi32.NewProc("SetTextColor")
	procSetBkMode              = modGdi32.NewProc("SetBkMode")
	procCreateCompatibleDC     = modGdi32.NewProc("CreateCompatibleDC")
	procCreateCompatibleBitmap = modGdi32.NewProc("CreateCompatibleBitmap")
	procBitBlt                 = modGdi32.NewProc("BitBlt")
	procDeleteDC               = modGdi32.NewProc("DeleteDC")

	procGetTickCount       = modKernel32.NewProc("GetTickCount")
	procGetCurrentThreadId = modKernel32.NewProc("GetCurrentThreadId")
	procGetModuleHandleW   = modKernel32.NewProc("GetModuleHandleW")

	procWTSRegisterSessionNotification   = modWtsapi32.NewProc("WTSRegisterSessionNotification")
	procWTSUnRegisterSessionNotification = modWtsapi32.NewProc("WTSUnRegisterSessionNotification")
)

const (
	whKeyboardLL = 13
	wmQuit       = 0x0012
	wmClose      = 0x0010
	wmPaint      = 0x000F
	wmEraseBkgnd = 0x0014
	wmMouseAct   = 0x0021
	wmLButtonDn  = 0x0201
	wmRButtonDn  = 0x0204
	wmMouseWheel = 0x020A
	wmKeyDown    = 0x0100
	wmSysKeyDown = 0x0104

	maNoActivateAndEat = 4

	swHide           = 0
	swShowNoActivate = 4
	swShow           = 5
	swRestore        = 9

	hwndTopmost   = ^uintptr(0) // (HWND)-1
	hwndNoTopmost = ^uintptr(1) // (HWND)-2
	hwndMessage   = ^uintptr(2) // (HWND)-3

	swpNoSize       = 0x0001
	swpNoMove       = 0x0002
	swpNoActivate   = 0x0010
	swpFrameChanged = 0x0020
	swpShowWindow   = 0x0040

	gwlStyle   = ^uintptr(15) // -16
	gwlExStyle = ^uintptr(19) // -20

	wsPopup       = 0x80000000
	wsVisible     = 0x10000000
	wsCaption     = 0x00C00000
	wsSysMenu     = 0x00080000
	wsThickFrame  = 0x00040000
	wsMinimizeBox = 0x00020000
	wsMaximizeBox = 0x00010000

	wsExTopmost    = 0x00000008
	wsExToolWindow = 0x00000080
	wsExNoActivate = 0x08000000

	monitorDefaultToNearest = 2
	dtCenter                = 0x00000001
	dtSingleLine            = 0x00000020
	dtNoClip                = 0x00000100
	bkTransparent           = 1
	srcCopy                 = 0x00CC0020
)

type rect struct {
	Left, Top, Right, Bottom int32
}

type point struct {
	X, Y int32
}

type monitorInfo struct {
	CbSize    uint32
	RcMonitor rect
	RcWork    rect
	DwFlags   uint32
}

type windowPlacement struct {
	Length           uint32
	Flags            uint32
	ShowCmd          uint32
	PtMinPosition    point
	PtMaxPosition    point
	RcNormalPosition rect
}

type winMsg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

type wndClassExW struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type paintStruct struct {
	hdc         uintptr
	fErase      int32
	rcPaint     rect
	fRestore    int32
	fIncUpdate  int32
	rgbReserved [32]byte
}

// ---------------------------------------------------------------------------
// 单例底层键盘钩子（WH_KEYBOARD_LL）—— 强制休息期间 100% 吞掉所有键盘输入
// ---------------------------------------------------------------------------
//
// 为什么必须用包级单例 syscall.NewCallback + 原子开关：
// 1. Go 的 syscall.NewCallback trampoline 不可 GC 回收，多次创建会泄漏。
// 2. Windows 要求 LowLevelKeyboardProc 必须在极短时间内返回，否则会静默卸载钩子；
//    这里仅做一次无锁原子读（纳秒级），强制休息激活时直接返回 1 丢弃所有按键事件
//    （涵盖 Win 键、Alt+Tab、Alt+F4、Ctrl+Esc、Ctrl+Shift+Esc、Esc、所有字符与功能键）。
func shouldSwallowKeyEvent(nCode int32, blocking bool) bool {
	return nCode >= 0 && blocking
}

var (
	kbHookBlockAll atomic.Bool
	kbHookProc     = syscall.NewCallback(func(nCode, wParam, lParam uintptr) uintptr {
		defer func() { _ = recover() }()
		if shouldSwallowKeyEvent(int32(nCode), kbHookBlockAll.Load()) {
			return 1 // 返回非零：Windows 立即丢弃本次按键，不再向下派发给任何窗口或 Shell
		}
		r, _, _ := procCallNextHookEx.Call(0, nCode, wParam, lParam)
		return r
	})
)

// 副屏原生遮罩共享绘制数据（热更新倒计时文本，零闪烁双缓冲重绘）。
var (
	shieldStateMu      sync.RWMutex
	shieldTitle        string
	shieldCountdown    string
	shieldSubtitle     string
	shieldClassOnce    sync.Once
	shieldClassNamePtr *uint16

	shieldWndProc = syscall.NewCallback(func(hwnd, msg, wParam, lParam uintptr) uintptr {
		defer func() { _ = recover() }()
		switch msg {
		case wmClose:
			// 锁屏期间禁止通过 Alt+F4 或外部关闭副屏遮罩
			return 0
		case wmMouseAct:
			return maNoActivateAndEat
		case wmLButtonDn, wmRButtonDn, wmMouseWheel, wmKeyDown, wmSysKeyDown:
			return 0
		case wmEraseBkgnd:
			return 1
		case wmPaint:
			paintShieldWindow(hwnd)
			return 0
		}
		r, _, _ := procDefWindowProcW.Call(hwnd, msg, wParam, lParam)
		return r
	})
)

func paintShieldWindow(hwnd uintptr) {
	var ps paintStruct
	hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	if hdc == 0 {
		return
	}
	defer procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))

	var rc rect
	_, _, _ = procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
	w := rc.Right - rc.Left
	h := rc.Bottom - rc.Top
	if w <= 0 || h <= 0 {
		return
	}

	memDC, _, _ := procCreateCompatibleDC.Call(hdc)
	if memDC == 0 {
		return
	}
	defer procDeleteDC.Call(memDC)

	bmp, _, _ := procCreateCompatibleBitmap.Call(hdc, uintptr(w), uintptr(h))
	if bmp == 0 {
		return
	}
	defer procDeleteObject.Call(bmp)

	oldBmp, _, _ := procSelectObject.Call(memDC, bmp)
	defer procSelectObject.Call(memDC, oldBmp)

	// 深炭黑底色 (#0C0D10 -> BGR 0x100D0C)，与工作台精密工坊暗色主题一致
	bgBrush, _, _ := procCreateSolidBrush.Call(0x00100D0C)
	if bgBrush != 0 {
		_, _, _ = procFillRect.Call(memDC, uintptr(unsafe.Pointer(&rc)), bgBrush)
		_, _, _ = procDeleteObject.Call(bgBrush)
	}

	// 顶部与居中微弱琥珀金点缀条 (#F0A32A -> BGR 0x2AA3F0)
	accentBrush, _, _ := procCreateSolidBrush.Call(0x002AA3F0)
	if accentBrush != 0 {
		topBar := rect{Left: 0, Top: 0, Right: w, Bottom: 3}
		_, _, _ = procFillRect.Call(memDC, uintptr(unsafe.Pointer(&topBar)), accentBrush)
		pillW := int32(64)
		pill := rect{Left: (w - pillW) / 2, Top: h/2 - 124, Right: (w + pillW) / 2, Bottom: h/2 - 120}
		_, _, _ = procFillRect.Call(memDC, uintptr(unsafe.Pointer(&pill)), accentBrush)
		_, _, _ = procDeleteObject.Call(accentBrush)
	}

	shieldStateMu.RLock()
	title := shieldTitle
	countdown := shieldCountdown
	subtitle := shieldSubtitle
	shieldStateMu.RUnlock()

	_, _, _ = procSetBkMode.Call(memDC, bkTransparent)

	drawCenteredText(memDC, title, 34, 600, 0x00F5F6F8, rect{Left: 40, Top: h/2 - 100, Right: w - 40, Bottom: h/2 - 42})
	drawCenteredText(memDC, countdown, 86, 700, 0x002AA3F0, rect{Left: 40, Top: h/2 - 36, Right: w - 40, Bottom: h/2 + 64})
	drawCenteredText(memDC, subtitle, 19, 400, 0x00998A82, rect{Left: 40, Top: h/2 + 78, Right: w - 40, Bottom: h/2 + 120})

	_, _, _ = procBitBlt.Call(hdc, 0, 0, uintptr(w), uintptr(h), memDC, 0, 0, srcCopy)
}

func drawCenteredText(hdc uintptr, text string, height int32, weight int32, colorBGR uint32, box rect) {
	if text == "" {
		return
	}
	face, _ := windows.UTF16PtrFromString("Microsoft YaHei UI")
	font, _, _ := procCreateFontW.Call(
		uintptr(uint32(-height)), 0, 0, 0, uintptr(weight),
		0, 0, 0, 1 /* DEFAULT_CHARSET */, 0, 0, 5 /* CLEARTYPE_QUALITY */, 0,
		uintptr(unsafe.Pointer(face)),
	)
	var oldFont uintptr
	if font != 0 {
		oldFont, _, _ = procSelectObject.Call(hdc, font)
		defer func() {
			_, _, _ = procSelectObject.Call(hdc, oldFont)
			_, _, _ = procDeleteObject.Call(font)
		}()
	}
	_, _, _ = procSetTextColor.Call(hdc, uintptr(colorBGR))
	u16, err := windows.UTF16FromString(text)
	if err != nil || len(u16) <= 1 {
		return
	}
	_, _, _ = procDrawTextW.Call(
		hdc,
		uintptr(unsafe.Pointer(&u16[0])),
		uintptr(len(u16)-1),
		uintptr(unsafe.Pointer(&box)),
		dtCenter|dtSingleLine|dtNoClip,
	)
}

// ---------------------------------------------------------------------------
// 显示器枚举与复制屏几何去重（参考 Health-reminder v1.8.5）
// ---------------------------------------------------------------------------

var (
	monEnumMu   sync.Mutex
	monEnumList []rect
	monEnumCb   = syscall.NewCallback(func(hMonitor, _, _, _ uintptr) uintptr {
		defer func() { _ = recover() }()
		var mi monitorInfo
		mi.CbSize = uint32(unsafe.Sizeof(mi))
		if r, _, _ := procGetMonitorInfoW.Call(hMonitor, uintptr(unsafe.Pointer(&mi))); r != 0 {
			monEnumList = append(monEnumList, mi.RcMonitor)
		}
		return 1
	})
)

func enumerateMonitorRects() []rect {
	monEnumMu.Lock()
	defer monEnumMu.Unlock()
	monEnumList = nil
	_, _, _ = procEnumDisplayMonitors.Call(0, 0, monEnumCb, 0)
	return deduplicateMonitorRects(monEnumList)
}

func deduplicateMonitorRects(in []rect) []rect {
	seen := make(map[rect]bool, len(in))
	out := make([]rect, 0, len(in))
	for _, r := range in {
		if r.Right <= r.Left || r.Bottom <= r.Top {
			continue
		}
		if seen[r] {
			continue
		}
		seen[r] = true
		out = append(out, r)
	}
	return out
}

func monitorRectForWindow(hwnd uintptr) (rect, bool) {
	if hwnd == 0 {
		return rect{}, false
	}
	hMon, _, _ := procMonitorFromWindow.Call(hwnd, monitorDefaultToNearest)
	if hMon == 0 {
		return rect{}, false
	}
	var mi monitorInfo
	mi.CbSize = uint32(unsafe.Sizeof(mi))
	if r, _, _ := procGetMonitorInfoW.Call(hMon, uintptr(unsafe.Pointer(&mi))); r == 0 {
		return rect{}, false
	}
	return mi.RcMonitor, true
}

// ---------------------------------------------------------------------------
// Windows 锁屏生命周期控制器（主窗全屏置顶 + 副屏遮罩 + WH_KEYBOARD_LL + 看门狗）
// ---------------------------------------------------------------------------

type savedMainWindow struct {
	hwnd       uintptr
	valid      bool
	wasVisible bool
	wasIconic  bool
	style      uintptr
	exStyle    uintptr
	placement  windowPlacement
	monRect    rect
}

type winLockController struct {
	mu           sync.Mutex
	active       bool
	saved        savedMainWindow
	lockThreadID uint32
	threadDone   chan struct{}
	watchdogStop chan struct{}
	watchdogDone chan struct{}
	shieldHwnds  []uintptr
}

func (c *winLockController) Enter(spec LockOverlaySpec) (bool, error) {
	c.mu.Lock()
	if c.active {
		kb := kbHookBlockAll.Load()
		c.mu.Unlock()
		return kb, nil
	}
	c.active = true
	c.mu.Unlock()

	updateShieldText(spec.Title, spec.RemainingSec, false, spec.StrictMode)

	// 1. 定位并接管 Wails 主窗口：保存原几何/样式 -> 强制全屏置顶
	var primaryRect rect
	hasPrimary := false
	var saved savedMainWindow
	if hwnd, err := winui.FindMainWindow(); err == nil && hwnd != 0 {
		saved = captureMainWindow(hwnd)
		if mr, ok := monitorRectForWindow(hwnd); ok {
			primaryRect = mr
			saved.monRect = mr
			hasPrimary = true
		}
		applyMainWindowFullscreen(hwnd, primaryRect, hasPrimary)
	}

	// 2. 收集除主屏外的全部副屏（复制屏已按几何去重）
	allMons := enumerateMonitorRects()
	var secondaryRects []rect
	for _, mr := range allMons {
		if hasPrimary && mr == primaryRect {
			continue
		}
		if !hasPrimary {
			// 无主窗口（如测试环境）不创建副屏窗口以免遮挡测试桌面
			continue
		}
		secondaryRects = append(secondaryRects, mr)
	}

	// 3. 在专属 OS 锁定线程中安装 WH_KEYBOARD_LL 并创建所有副屏原生遮罩 + 消息泵
	readyCh := make(chan struct {
		tid       uint32
		kbLocked  bool
		shields   []uintptr
		hookErr   error
	}, 1)
	doneCh := make(chan struct{})

	go func() {
		defer close(doneCh)
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		tid32, _, _ := procGetCurrentThreadId.Call()
		tid := uint32(tid32)

		var hHook uintptr
		var hookErr error
		kbLocked := false
		if spec.BlockKeyboard {
			kbHookBlockAll.Store(true)
			hMod, _, _ := procGetModuleHandleW.Call(0)
			hook, _, err := procSetWindowsHookExW.Call(whKeyboardLL, kbHookProc, hMod, 0)
			if hook == 0 {
				// 兜底：部分环境 hMod=0 可成功
				hook, _, err = procSetWindowsHookExW.Call(whKeyboardLL, kbHookProc, 0, 0)
			}
			if hook != 0 {
				hHook = hook
				kbLocked = true
			} else {
				kbHookBlockAll.Store(false)
				hookErr = fmt.Errorf("SetWindowsHookExW(WH_KEYBOARD_LL) 失败: %v", err)
			}
		}

		shields := createSecondaryShields(secondaryRects)

		readyCh <- struct {
			tid      uint32
			kbLocked bool
			shields  []uintptr
			hookErr  error
		}{tid: tid, kbLocked: kbLocked, shields: shields, hookErr: hookErr}

		// 关键消息泵：WH_KEYBOARD_LL 回调与副屏遮罩 WM_PAINT 均依赖本线程的 GetMessageW 循环！
		var m winMsg
		for {
			r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if r == 0 || int32(r) == -1 {
				break
			}
			_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
			_, _, _ = procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
		}

		// 退出消息泵后在同线程安全卸载键盘钩子与销毁全部副屏遮罩
		kbHookBlockAll.Store(false)
		if hHook != 0 {
			_, _, _ = procUnhookWindowsHookEx.Call(hHook)
		}
		for _, sh := range shields {
			if sh != 0 {
				_, _, _ = procDestroyWindow.Call(sh)
			}
		}
	}()

	res := <-readyCh

	// 4. 启动 250ms 置顶保活看门狗（防主窗失焦/被最小化/副屏被盖住）
	wdStop := make(chan struct{})
	wdDone := make(chan struct{})

	c.mu.Lock()
	c.saved = saved
	c.lockThreadID = res.tid
	c.threadDone = doneCh
	c.shieldHwnds = res.shields
	c.watchdogStop = wdStop
	c.watchdogDone = wdDone
	c.mu.Unlock()

	if saved.valid {
		go runLockWatchdog(saved.hwnd, primaryRect, hasPrimary, res.shields, wdStop, wdDone)
	} else {
		close(wdDone)
	}

	return res.kbLocked, res.hookErr
}

func (c *winLockController) UpdateCountdown(title string, remainingSec int, waitingConfirm bool, strictMode bool) {
	updateShieldText(title, remainingSec, waitingConfirm, strictMode)
	c.mu.Lock()
	shields := append([]uintptr(nil), c.shieldHwnds...)
	c.mu.Unlock()
	for _, sh := range shields {
		if sh != 0 {
			_, _, _ = procInvalidateRect.Call(sh, 0, 0)
		}
	}
}

func (c *winLockController) Exit() {
	// 第一时间关闭键盘阻断标志，确保就算退出过程耗时也零延迟恢复键盘！
	kbHookBlockAll.Store(false)

	c.mu.Lock()
	if !c.active {
		c.mu.Unlock()
		return
	}
	c.active = false
	tid := c.lockThreadID
	doneCh := c.threadDone
	wdStop := c.watchdogStop
	wdDone := c.watchdogDone
	saved := c.saved
	c.lockThreadID = 0
	c.threadDone = nil
	c.watchdogStop = nil
	c.watchdogDone = nil
	c.shieldHwnds = nil
	c.saved = savedMainWindow{}
	c.mu.Unlock()

	if wdStop != nil {
		close(wdStop)
		if wdDone != nil {
			select {
			case <-wdDone:
			case <-time.After(1 * time.Second):
			}
		}
	}

	if tid != 0 {
		// 通知锁屏线程退出 GetMessageW 循环并卸载钩子、销毁副屏窗口
		_, _, _ = procPostThreadMessageW.Call(uintptr(tid), wmQuit, 0, 0)
	}
	if doneCh != nil {
		select {
		case <-doneCh:
		case <-time.After(2 * time.Second):
		}
	}

	if saved.valid {
		restoreMainWindow(saved)
	}
}

func updateShieldText(title string, remainingSec int, waitingConfirm bool, strictMode bool) {
	if remainingSec < 0 {
		remainingSec = 0
	}
	cd := fmt.Sprintf("%02d:%02d", remainingSec/60, remainingSec%60)
	sub := "正在休息 · 请离开屏幕放松身心，主屏可查看详情"
	if strictMode {
		sub = "强制休息锁定中 · 键盘输入已全局屏蔽 · 请安心休息"
	}
	if waitingConfirm {
		cd = "00:00"
		sub = "休息时间已到 · 请在主屏点击「已完成休息」"
	}
	shieldStateMu.Lock()
	shieldTitle = title
	shieldCountdown = cd
	shieldSubtitle = sub
	shieldStateMu.Unlock()
}

func ensureShieldWindowClass() *uint16 {
	shieldClassOnce.Do(func() {
		name, _ := windows.UTF16PtrFromString("BailiWorkHealthShieldWindow")
		hInst, _, _ := procGetModuleHandleW.Call(0)
		wc := wndClassExW{
			cbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
			lpfnWndProc:   shieldWndProc,
			hInstance:     hInst,
			lpszClassName: name,
		}
		_, _, _ = procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		shieldClassNamePtr = name
	})
	return shieldClassNamePtr
}

func createSecondaryShields(rects []rect) []uintptr {
	if len(rects) == 0 {
		return nil
	}
	cls := ensureShieldWindowClass()
	hInst, _, _ := procGetModuleHandleW.Call(0)
	out := make([]uintptr, 0, len(rects))
	for _, mr := range rects {
		w := mr.Right - mr.Left
		h := mr.Bottom - mr.Top
		hwnd, _, _ := procCreateWindowExW.Call(
			wsExTopmost|wsExToolWindow|wsExNoActivate,
			uintptr(unsafe.Pointer(cls)),
			0,
			wsPopup|wsVisible,
			uintptr(mr.Left),
			uintptr(mr.Top),
			uintptr(w),
			uintptr(h),
			0, 0, hInst, 0,
		)
		if hwnd != 0 {
			_, _, _ = procShowWindow.Call(hwnd, swShowNoActivate)
			_, _, _ = procSetWindowPos.Call(hwnd, hwndTopmost, uintptr(mr.Left), uintptr(mr.Top), uintptr(w), uintptr(h), swpNoActivate|swpShowWindow)
			out = append(out, hwnd)
		}
	}
	return out
}

func captureMainWindow(hwnd uintptr) savedMainWindow {
	vis, _, _ := procIsWindowVisible.Call(hwnd)
	ico, _, _ := procIsIconic.Call(hwnd)
	style, _, _ := procGetWindowLongPtrW.Call(hwnd, gwlStyle)
	exStyle, _, _ := procGetWindowLongPtrW.Call(hwnd, gwlExStyle)
	var wp windowPlacement
	wp.Length = uint32(unsafe.Sizeof(wp))
	_, _, _ = procGetWindowPlacement.Call(hwnd, uintptr(unsafe.Pointer(&wp)))
	return savedMainWindow{
		hwnd:       hwnd,
		valid:      true,
		wasVisible: vis != 0,
		wasIconic:  ico != 0,
		style:      style,
		exStyle:    exStyle,
		placement:  wp,
	}
}

func applyMainWindowFullscreen(hwnd uintptr, mr rect, hasRect bool) {
	_, _, _ = procShowWindow.Call(hwnd, swRestore)
	style, _, _ := procGetWindowLongPtrW.Call(hwnd, gwlStyle)
	newStyle := (style &^ (wsCaption | wsThickFrame | wsMinimizeBox | wsMaximizeBox | wsSysMenu)) | wsPopup | wsVisible
	_, _, _ = procSetWindowLongPtrW.Call(hwnd, gwlStyle, newStyle)

	exStyle, _, _ := procGetWindowLongPtrW.Call(hwnd, gwlExStyle)
	_, _, _ = procSetWindowLongPtrW.Call(hwnd, gwlExStyle, exStyle|wsExTopmost)

	if hasRect {
		w := mr.Right - mr.Left
		h := mr.Bottom - mr.Top
		_, _, _ = procSetWindowPos.Call(hwnd, hwndTopmost, uintptr(mr.Left), uintptr(mr.Top), uintptr(w), uintptr(h), swpFrameChanged|swpShowWindow)
	} else {
		_, _, _ = procSetWindowPos.Call(hwnd, hwndTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpFrameChanged|swpShowWindow)
	}
	forceWindowForeground(hwnd)
}

func restoreMainWindow(s savedMainWindow) {
	if !s.valid || s.hwnd == 0 {
		return
	}
	_, _, _ = procSetWindowLongPtrW.Call(s.hwnd, gwlStyle, s.style)
	_, _, _ = procSetWindowLongPtrW.Call(s.hwnd, gwlExStyle, s.exStyle)
	_, _, _ = procSetWindowPos.Call(s.hwnd, hwndNoTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpFrameChanged)
	if !s.wasVisible {
		if s.placement.Length > 0 {
			wp := s.placement
			wp.ShowCmd = swHide
			_, _, _ = procSetWindowPlacement.Call(s.hwnd, uintptr(unsafe.Pointer(&wp)))
		}
		_, _, _ = procShowWindow.Call(s.hwnd, swHide)
		return
	}
	if s.placement.Length > 0 {
		_, _, _ = procSetWindowPlacement.Call(s.hwnd, uintptr(unsafe.Pointer(&s.placement)))
	}
	_, _, _ = procShowWindow.Call(s.hwnd, swShow)
	forceWindowForeground(s.hwnd)
}

func forceWindowForeground(hwnd uintptr) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	fg, _, _ := procGetForegroundWindow.Call()
	fgTid, _, _ := procGetWindowThreadProcessId.Call(fg, 0)
	curTid, _, _ := procGetCurrentThreadId.Call()
	attached := false
	if fg != 0 && fgTid != 0 && curTid != 0 && fgTid != curTid {
		if r, _, _ := procAttachThreadInput.Call(curTid, fgTid, 1); r != 0 {
			attached = true
		}
	}
	_, _, _ = procBringWindowToTop.Call(hwnd)
	_, _, _ = procSetForegroundWindow.Call(hwnd)
	if attached {
		_, _, _ = procAttachThreadInput.Call(curTid, fgTid, 0)
	}
}

func runLockWatchdog(mainHwnd uintptr, mr rect, hasRect bool, shields []uintptr, stop <-chan struct{}, done chan<- struct{}) {
	defer close(done)
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			if vis, _, _ := procIsWindowVisible.Call(mainHwnd); vis == 0 {
				_, _, _ = procShowWindow.Call(mainHwnd, swShow)
			}
			if ico, _, _ := procIsIconic.Call(mainHwnd); ico != 0 {
				_, _, _ = procShowWindow.Call(mainHwnd, swRestore)
			}
			if hasRect {
				w := mr.Right - mr.Left
				h := mr.Bottom - mr.Top
				_, _, _ = procSetWindowPos.Call(mainHwnd, hwndTopmost, uintptr(mr.Left), uintptr(mr.Top), uintptr(w), uintptr(h), swpShowWindow)
			} else {
				_, _, _ = procSetWindowPos.Call(mainHwnd, hwndTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpShowWindow)
			}
			if fg, _, _ := procGetForegroundWindow.Call(); fg != mainHwnd {
				forceWindowForeground(mainHwnd)
			}
			for _, sh := range shields {
				if sh != 0 {
					_, _, _ = procSetWindowPos.Call(sh, hwndTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate|swpShowWindow)
				}
			}
		}
	}
}

// testInstallKeyboardHookRoundTrip 仅用于自动化测试验证真实 WH_KEYBOARD_LL 可安装与干净卸载（测试期不拦截按键）。
func testInstallKeyboardHookRoundTrip() error {
	done := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		kbHookBlockAll.Store(false)
		hMod, _, _ := procGetModuleHandleW.Call(0)
		hook, _, err := procSetWindowsHookExW.Call(whKeyboardLL, kbHookProc, hMod, 0)
		if hook == 0 {
			hook, _, err = procSetWindowsHookExW.Call(whKeyboardLL, kbHookProc, 0, 0)
		}
		if hook == 0 {
			done <- fmt.Errorf("SetWindowsHookExW 失败: %v", err)
			return
		}
		ok, _, uErr := procUnhookWindowsHookEx.Call(hook)
		if ok == 0 {
			done <- fmt.Errorf("UnhookWindowsHookEx 失败: %v", uErr)
			return
		}
		done <- nil
	}()
	return <-done
}
