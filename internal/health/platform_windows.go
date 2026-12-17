//go:build windows

package health

import (
	"context"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/rs/zerolog"
	"golang.org/x/sys/windows"
)

const (
	wmWtsSessionChange   = 0x02B1
	wtsSessionLock       = 0x7
	wtsSessionUnlock     = 0x8
	notifyForThisSession = 0
)

type lastInputInfo struct {
	cbSize uint32
	dwTime uint32
}

var (
	sessionClassOnce sync.Once
	sessionClassName *uint16
	sessionCbMu      sync.RWMutex
	sessionCb        func(bool)
	sessionWndProc   = syscall.NewCallback(func(hwnd, msg, wParam, lParam uintptr) uintptr {
		defer func() { _ = recover() }()
		if msg == wmWtsSessionChange {
			sessionCbMu.RLock()
			cb := sessionCb
			sessionCbMu.RUnlock()
			if cb != nil {
				switch uint32(wParam) {
				case wtsSessionLock:
					go cb(true)
				case wtsSessionUnlock:
					go cb(false)
				}
			}
		}
		r, _, _ := procDefWindowProcW.Call(hwnd, msg, wParam, lParam)
		return r
	})
)

type windowsPlatform struct {
	log  zerolog.Logger
	lock winLockController
}

func newDefaultPlatform(log zerolog.Logger) Platform {
	return &windowsPlatform{log: log}
}

func (p *windowsPlatform) Capabilities() Capabilities {
	return Capabilities{
		Platform:               "windows",
		KeyboardHookSupported:  true,
		MultiMonitorSupported:  true,
		MediaControlSupported:  true,
		IdleDetectionSupported: true,
		SessionLockSupported:   true,
		NativeAudioSupported:   true,
	}
}

func (p *windowsPlatform) IdleSeconds() int {
	var lii lastInputInfo
	lii.cbSize = uint32(unsafe.Sizeof(lii))
	r, _, _ := procGetLastInputInfo.Call(uintptr(unsafe.Pointer(&lii)))
	if r == 0 {
		return 0
	}
	tick, _, _ := procGetTickCount.Call()
	idleMs := uint32(tick) - lii.dwTime
	return int(idleMs / 1000)
}

func (p *windowsPlatform) StartSessionMonitor(onLockChange func(locked bool)) func() {
	sessionCbMu.Lock()
	sessionCb = onLockChange
	sessionCbMu.Unlock()

	tidCh := make(chan uint32, 1)
	doneCh := make(chan struct{})

	go func() {
		defer close(doneCh)
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		tid32, _, _ := procGetCurrentThreadId.Call()
		tid := uint32(tid32)

		sessionClassOnce.Do(func() {
			name, _ := windows.UTF16PtrFromString("BailiHealthSessionMonitor")
			hInst, _, _ := procGetModuleHandleW.Call(0)
			wc := wndClassExW{
				cbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
				lpfnWndProc:   sessionWndProc,
				hInstance:     hInst,
				lpszClassName: name,
			}
			_, _, _ = procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
			sessionClassName = name
		})

		hInst, _, _ := procGetModuleHandleW.Call(0)
		hwnd, _, _ := procCreateWindowExW.Call(
			0,
			uintptr(unsafe.Pointer(sessionClassName)),
			0,
			0, 0, 0, 0, 0,
			hwndMessage,
			0, hInst, 0,
		)
		tidCh <- tid
		if hwnd == 0 {
			return
		}
		_, _, _ = procWTSRegisterSessionNotification.Call(hwnd, notifyForThisSession)

		var m winMsg
		for {
			r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if r == 0 || int32(r) == -1 {
				break
			}
			_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
			_, _, _ = procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
		}

		_, _, _ = procWTSUnRegisterSessionNotification.Call(hwnd)
		_, _, _ = procDestroyWindow.Call(hwnd)
	}()

	tid := <-tidCh
	var once sync.Once
	return func() {
		once.Do(func() {
			sessionCbMu.Lock()
			sessionCb = nil
			sessionCbMu.Unlock()
			if tid != 0 {
				_, _, _ = procPostThreadMessageW.Call(uintptr(tid), wmQuit, 0, 0)
			}
			select {
			case <-doneCh:
			case <-time.After(1 * time.Second):
			}
		})
	}
}

func (p *windowsPlatform) EnterLock(spec LockOverlaySpec) (bool, error) {
	return p.lock.Enter(spec)
}

func (p *windowsPlatform) UpdateLockCountdown(title string, remainingSec int, waitingConfirm bool, strictMode bool) {
	p.lock.UpdateCountdown(title, remainingSec, waitingConfirm, strictMode)
}

func (p *windowsPlatform) ExitLock() {
	p.lock.Exit()
}

func (p *windowsPlatform) PauseMedia(ctx context.Context, mode string) (bool, error) {
	return pauseWindowsMedia(ctx, mode)
}

func (p *windowsPlatform) PlaySound(preset string, customPath string, volume int) error {
	return playWindowsSound(preset, customPath, volume)
}
