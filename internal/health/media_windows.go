//go:build windows

package health

import (
	"context"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	modCombase = windows.NewLazySystemDLL("combase.dll")
	modOle32   = windows.NewLazySystemDLL("ole32.dll")

	procRoInitialize           = modCombase.NewProc("RoInitialize")
	procRoUninitialize         = modCombase.NewProc("RoUninitialize")
	procRoGetActivationFactory = modCombase.NewProc("RoGetActivationFactory")
	procWindowsCreateString    = modCombase.NewProc("WindowsCreateString")
	procWindowsDeleteString    = modCombase.NewProc("WindowsDeleteString")

	procCoInitializeEx   = modOle32.NewProc("CoInitializeEx")
	procCoUninitialize   = modOle32.NewProc("CoUninitialize")
	procCoCreateInstance = modOle32.NewProc("CoCreateInstance")
)

const (
	roInitMultithreaded    = 1
	coinitMultithreaded    = 0x0
	clsctxAll              = 0x17
	rpcEChangedMode        = uintptr(0x80010106)
	asyncStatusStarted     = 0
	asyncStatusCompleted   = 1
	playbackStatusPlaying  = 4
	mediaPlaybackTypeVideo = 2

	audioSessionStateActive = 1
	activeAudioPeakMin      = float32(0.0001)

	wmAppCommand         = 0x0319
	appCommandMediaPause = 47
	smtoAbortIfHung      = 0x0002
)

// 已通过 Windows.Media.winmd 实机核对的 WinRT GSMTC 与 WASAPI COM 接口 GUID。
var (
	iidIAsyncInfo = windows.GUID{
		Data1: 0x00000036, Data2: 0x0000, Data3: 0x0000,
		Data4: [8]byte{0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46},
	}
	iidGSMTCManagerStatics = windows.GUID{
		Data1: 0x2050C4EE, Data2: 0x11A0, Data3: 0x57DE,
		Data4: [8]byte{0xAE, 0xD7, 0xC9, 0x7C, 0x70, 0x33, 0x82, 0x45},
	}

	// WASAPI COM GUIDs (mmdeviceapi.h / audiopolicy.h / endpointvolume.h)
	clsidMMDeviceEnumerator = windows.GUID{
		Data1: 0xBCDE0395, Data2: 0xE52F, Data3: 0x467C,
		Data4: [8]byte{0x8E, 0x3D, 0xC4, 0x57, 0x92, 0x91, 0x69, 0x2E},
	}
	iidIMMDeviceEnumerator = windows.GUID{
		Data1: 0xA95664D2, Data2: 0x9614, Data3: 0x4F35,
		Data4: [8]byte{0xA7, 0x46, 0xDE, 0x8D, 0xB6, 0x36, 0x17, 0xE6},
	}
	iidIAudioSessionManager2 = windows.GUID{
		Data1: 0x77AA99A0, Data2: 0x1BD6, Data3: 0x484F,
		Data4: [8]byte{0x8B, 0xC7, 0x2C, 0x65, 0x4C, 0x9A, 0x9B, 0x6F},
	}
	iidIAudioSessionControl2 = windows.GUID{
		Data1: 0xBFB7FF88, Data2: 0x7239, Data3: 0x4FC9,
		Data4: [8]byte{0x8F, 0xA2, 0x07, 0xC9, 0x50, 0xBE, 0x9C, 0x6D},
	}
	iidIAudioMeterInformation = windows.GUID{
		Data1: 0xC02216F6, Data2: 0x8C67, Data3: 0x4B5B,
		Data4: [8]byte{0x9D, 0x00, 0xD0, 0x08, 0xE7, 0x3E, 0x00, 0x64},
	}
)

// pauseWindowsMedia 按三档策略处理系统正在播放的媒体：
//   - none  : 不干预
//   - video : 仅暂停 Windows WinRT GSMTC 明确识别为 Video 的会话（保留音乐）
//   - all   : 暂停全部 GSMTC 会话 + 对正在出声的本地播放器窗口发送 APPCOMMAND_MEDIA_PAUSE
func pauseWindowsMedia(ctx context.Context, mode string) (bool, error) {
	mode = NormalizeMediaMode(mode)
	if mode == MediaModeNone {
		return false, nil
	}

	type res struct {
		paused bool
		err    error
	}
	ch := make(chan res, 1)
	go func() {
		gsmtcPaused, gsmtcErr := pauseGSMTCSessions(ctx, mode)
		if mode == MediaModeVideo {
			ch <- res{paused: gsmtcPaused, err: gsmtcErr}
			return
		}
		localPaused, localErr := pauseActiveLocalPlayers()
		pausedAny := gsmtcPaused || localPaused
		var combinedErr error
		if !pausedAny {
			if gsmtcErr != nil && localErr != nil {
				combinedErr = fmt.Errorf("GSMTC: %v; WASAPI: %v", gsmtcErr, localErr)
			} else if gsmtcErr != nil {
				combinedErr = gsmtcErr
			} else {
				combinedErr = localErr
			}
		}
		ch <- res{paused: pausedAny, err: combinedErr}
	}()

	select {
	case r := <-ch:
		return r.paused, r.err
	case <-ctx.Done():
		return false, ctx.Err()
	}
}

// ---------------------------------------------------------------------------
// WinRT GSMTC（纯 Go combase.dll，无 CGO、无 PowerShell 进程开销）
// ---------------------------------------------------------------------------

type comObj struct{ vtbl *[32]uintptr }

func comRelease(p unsafe.Pointer) {
	if p == nil {
		return
	}
	obj := (*comObj)(p)
	_, _, _ = syscall.SyscallN(obj.vtbl[2], uintptr(p))
}

func comQueryInterface(p unsafe.Pointer, iid *windows.GUID) unsafe.Pointer {
	if p == nil {
		return nil
	}
	var out unsafe.Pointer
	obj := (*comObj)(p)
	hr, _, _ := syscall.SyscallN(obj.vtbl[0], uintptr(p), uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&out)))
	if hr != 0 {
		return nil
	}
	return out
}

func createHString(s string) (uintptr, error) {
	u16, err := windows.UTF16FromString(s)
	if err != nil {
		return 0, err
	}
	var hstr uintptr
	hr, _, _ := procWindowsCreateString.Call(
		uintptr(unsafe.Pointer(&u16[0])),
		uintptr(len(u16)-1),
		uintptr(unsafe.Pointer(&hstr)),
	)
	if hr != 0 {
		return 0, fmt.Errorf("WindowsCreateString 失败: 0x%X", hr)
	}
	return hstr, nil
}

func deleteHString(hstr uintptr) {
	if hstr != 0 {
		_, _, _ = procWindowsDeleteString.Call(hstr)
	}
}

func waitWinRTAsync(ctx context.Context, asyncOp unsafe.Pointer) error {
	info := comQueryInterface(asyncOp, &iidIAsyncInfo)
	if info == nil {
		return fmt.Errorf("无法获取 IAsyncInfo 接口")
	}
	defer comRelease(info)
	infoObj := (*comObj)(info)

	for {
		var status uint32
		hr, _, _ := syscall.SyscallN(infoObj.vtbl[7], uintptr(info), uintptr(unsafe.Pointer(&status)))
		if hr != 0 {
			return fmt.Errorf("IAsyncInfo.get_Status 失败: 0x%X", hr)
		}
		if status == asyncStatusCompleted {
			return nil
		}
		if status != asyncStatusStarted {
			return fmt.Errorf("WinRT 异步调用未完成(status=%d)", status)
		}
		select {
		case <-ctx.Done():
			_, _, _ = syscall.SyscallN(infoObj.vtbl[9], uintptr(info)) // Cancel
			return ctx.Err()
		case <-time.After(5 * time.Millisecond):
		}
	}
}

func pauseGSMTCSessions(ctx context.Context, mode string) (bool, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hrInit, _, _ := procRoInitialize.Call(roInitMultithreaded)
	shouldUninit := hrInit == 0 || hrInit == 1
	if !shouldUninit && hrInit != rpcEChangedMode {
		return false, fmt.Errorf("RoInitialize 失败: 0x%X", hrInit)
	}
	if shouldUninit {
		defer procRoUninitialize.Call()
	}

	className, err := createHString("Windows.Media.Control.GlobalSystemMediaTransportControlsSessionManager")
	if err != nil {
		return false, err
	}
	defer deleteHString(className)

	var factory unsafe.Pointer
	hr, _, _ := procRoGetActivationFactory.Call(
		className,
		uintptr(unsafe.Pointer(&iidGSMTCManagerStatics)),
		uintptr(unsafe.Pointer(&factory)),
	)
	if hr != 0 || factory == nil {
		return false, fmt.Errorf("RoGetActivationFactory(GSMTC) 失败: 0x%X", hr)
	}
	defer comRelease(factory)

	// RequestAsync() -> slot 6
	var reqOp unsafe.Pointer
	hr, _, _ = syscall.SyscallN((*comObj)(factory).vtbl[6], uintptr(factory), uintptr(unsafe.Pointer(&reqOp)))
	if hr != 0 || reqOp == nil {
		return false, fmt.Errorf("GSMTC.RequestAsync 失败: 0x%X", hr)
	}
	defer comRelease(reqOp)

	if err := waitWinRTAsync(ctx, reqOp); err != nil {
		return false, err
	}

	// IAsyncOperation.GetResults -> slot 8
	var manager unsafe.Pointer
	hr, _, _ = syscall.SyscallN((*comObj)(reqOp).vtbl[8], uintptr(reqOp), uintptr(unsafe.Pointer(&manager)))
	if hr != 0 || manager == nil {
		return false, fmt.Errorf("GSMTC.RequestAsync.GetResults 失败: 0x%X", hr)
	}
	defer comRelease(manager)

	// IGlobalSystemMediaTransportControlsSessionManager.GetSessions -> slot 7
	var sessions unsafe.Pointer
	hr, _, _ = syscall.SyscallN((*comObj)(manager).vtbl[7], uintptr(manager), uintptr(unsafe.Pointer(&sessions)))
	if hr != 0 || sessions == nil {
		return false, fmt.Errorf("GSMTC.GetSessions 失败: 0x%X", hr)
	}
	defer comRelease(sessions)

	// IVectorView.get_Size -> slot 7
	var count uint32
	hr, _, _ = syscall.SyscallN((*comObj)(sessions).vtbl[7], uintptr(sessions), uintptr(unsafe.Pointer(&count)))
	if hr != 0 {
		return false, fmt.Errorf("IVectorView.get_Size 失败: 0x%X", hr)
	}

	pausedAny := false
	for i := uint32(0); i < count; i++ {
		if ctx.Err() != nil {
			break
		}
		var session unsafe.Pointer
		// IVectorView.GetAt -> slot 6
		hr, _, _ = syscall.SyscallN((*comObj)(sessions).vtbl[6], uintptr(sessions), uintptr(i), uintptr(unsafe.Pointer(&session)))
		if hr != 0 || session == nil {
			continue
		}
		if pauseOneGSMTCSession(ctx, session, mode) {
			pausedAny = true
		}
		comRelease(session)
	}
	return pausedAny, nil
}

func pauseOneGSMTCSession(ctx context.Context, session unsafe.Pointer, mode string) bool {
	// GetPlaybackInfo -> slot 9
	var pbInfo unsafe.Pointer
	hr, _, _ := syscall.SyscallN((*comObj)(session).vtbl[9], uintptr(session), uintptr(unsafe.Pointer(&pbInfo)))
	if hr != 0 || pbInfo == nil {
		return false
	}
	defer comRelease(pbInfo)

	// get_PlaybackStatus -> slot 7
	var status int32
	hr, _, _ = syscall.SyscallN((*comObj)(pbInfo).vtbl[7], uintptr(pbInfo), uintptr(unsafe.Pointer(&status)))
	if hr != 0 || status != playbackStatusPlaying {
		return false
	}

	if mode == MediaModeVideo {
		if !isGSMTCVideoSession(ctx, session, pbInfo) {
			return false
		}
	}

	// get_Controls -> slot 6
	var controls unsafe.Pointer
	pauseEnabled := true
	hr, _, _ = syscall.SyscallN((*comObj)(pbInfo).vtbl[6], uintptr(pbInfo), uintptr(unsafe.Pointer(&controls)))
	if hr == 0 && controls != nil {
		var canPause uint8
		// get_IsPauseEnabled -> slot 7
		if hr2, _, _ := syscall.SyscallN((*comObj)(controls).vtbl[7], uintptr(controls), uintptr(unsafe.Pointer(&canPause))); hr2 == 0 {
			pauseEnabled = canPause != 0
		}
		comRelease(controls)
	}
	if !pauseEnabled {
		return false
	}

	// TryPauseAsync -> slot 11
	var pauseOp unsafe.Pointer
	hr, _, _ = syscall.SyscallN((*comObj)(session).vtbl[11], uintptr(session), uintptr(unsafe.Pointer(&pauseOp)))
	if hr != 0 || pauseOp == nil {
		return false
	}
	defer comRelease(pauseOp)

	if err := waitWinRTAsync(ctx, pauseOp); err != nil {
		return false
	}
	var ok uint8
	hr, _, _ = syscall.SyscallN((*comObj)(pauseOp).vtbl[8], uintptr(pauseOp), uintptr(unsafe.Pointer(&ok)))
	return hr == 0 && ok != 0
}

func isGSMTCVideoSession(ctx context.Context, session, pbInfo unsafe.Pointer) bool {
	// 优先读取 PlaybackInfo.get_PlaybackType (slot 8)，再兜底 TryGetMediaPropertiesAsync (slot 7)
	var refType unsafe.Pointer
	hr, _, _ := syscall.SyscallN((*comObj)(pbInfo).vtbl[8], uintptr(pbInfo), uintptr(unsafe.Pointer(&refType)))
	if hr == 0 && refType != nil {
		var val int32
		hr2, _, _ := syscall.SyscallN((*comObj)(refType).vtbl[6], uintptr(refType), uintptr(unsafe.Pointer(&val)))
		comRelease(refType)
		if hr2 == 0 {
			return val == mediaPlaybackTypeVideo
		}
	}

	var propOp unsafe.Pointer
	hr, _, _ = syscall.SyscallN((*comObj)(session).vtbl[7], uintptr(session), uintptr(unsafe.Pointer(&propOp)))
	if hr != 0 || propOp == nil {
		return false
	}
	defer comRelease(propOp)
	if err := waitWinRTAsync(ctx, propOp); err != nil {
		return false
	}
	var props unsafe.Pointer
	hr, _, _ = syscall.SyscallN((*comObj)(propOp).vtbl[8], uintptr(propOp), uintptr(unsafe.Pointer(&props)))
	if hr != 0 || props == nil {
		return false
	}
	defer comRelease(props)

	// MediaProperties.get_PlaybackType -> slot 14
	var refType2 unsafe.Pointer
	hr, _, _ = syscall.SyscallN((*comObj)(props).vtbl[14], uintptr(props), uintptr(unsafe.Pointer(&refType2)))
	if hr != 0 || refType2 == nil {
		return false
	}
	defer comRelease(refType2)
	var val int32
	hr, _, _ = syscall.SyscallN((*comObj)(refType2).vtbl[6], uintptr(refType2), uintptr(unsafe.Pointer(&val)))
	return hr == 0 && val == mediaPlaybackTypeVideo
}

// ---------------------------------------------------------------------------
// WASAPI 活跃出声进程识别 + 本地播放器 WM_APPCOMMAND 兜底暂停（仅 all 模式）
// ---------------------------------------------------------------------------

func pauseActiveLocalPlayers() (bool, error) {
	pids, err := activeAudioProcessIDs()
	if err != nil || len(pids) == 0 {
		return false, err
	}
	hwnds := findActiveLocalPlayerWindows(pids)
	pausedAny := false
	for _, hwnd := range hwnds {
		if sendMediaPauseAppCommand(hwnd) {
			pausedAny = true
		}
	}
	return pausedAny, nil
}

func activeAudioProcessIDs() (map[uint32]bool, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hrInit, _, _ := procCoInitializeEx.Call(0, coinitMultithreaded)
	shouldUninit := hrInit == 0 || hrInit == 1
	if !shouldUninit && hrInit != rpcEChangedMode {
		return nil, fmt.Errorf("CoInitializeEx(WASAPI) 失败: 0x%X", hrInit)
	}
	if shouldUninit {
		defer procCoUninitialize.Call()
	}

	var enumPtr unsafe.Pointer
	hr, _, _ := procCoCreateInstance.Call(
		uintptr(unsafe.Pointer(&clsidMMDeviceEnumerator)),
		0,
		clsctxAll,
		uintptr(unsafe.Pointer(&iidIMMDeviceEnumerator)),
		uintptr(unsafe.Pointer(&enumPtr)),
	)
	if hr != 0 || enumPtr == nil {
		return nil, fmt.Errorf("创建 IMMDeviceEnumerator 失败: 0x%X", hr)
	}
	defer comRelease(enumPtr)

	// IMMDeviceEnumerator::GetDefaultAudioEndpoint(eRender=0, eConsole=0) -> slot 4
	var devPtr unsafe.Pointer
	hr, _, _ = syscall.SyscallN((*comObj)(enumPtr).vtbl[4], uintptr(enumPtr), 0, 0, uintptr(unsafe.Pointer(&devPtr)))
	if hr != 0 || devPtr == nil {
		return nil, fmt.Errorf("GetDefaultAudioEndpoint 失败: 0x%X", hr)
	}
	defer comRelease(devPtr)

	// IMMDevice::Activate(iid, clsctx, nil, &mgr) -> slot 3
	var mgrPtr unsafe.Pointer
	hr, _, _ = syscall.SyscallN(
		(*comObj)(devPtr).vtbl[3],
		uintptr(devPtr),
		uintptr(unsafe.Pointer(&iidIAudioSessionManager2)),
		clsctxAll,
		0,
		uintptr(unsafe.Pointer(&mgrPtr)),
	)
	if hr != 0 || mgrPtr == nil {
		return nil, fmt.Errorf("Activate(IAudioSessionManager2) 失败: 0x%X", hr)
	}
	defer comRelease(mgrPtr)

	// IAudioSessionManager2::GetSessionEnumerator -> slot 5
	var sessEnumPtr unsafe.Pointer
	hr, _, _ = syscall.SyscallN((*comObj)(mgrPtr).vtbl[5], uintptr(mgrPtr), uintptr(unsafe.Pointer(&sessEnumPtr)))
	if hr != 0 || sessEnumPtr == nil {
		return nil, fmt.Errorf("GetSessionEnumerator 失败: 0x%X", hr)
	}
	defer comRelease(sessEnumPtr)

	// IAudioSessionEnumerator::GetCount -> slot 3, GetSession -> slot 4
	var count int32
	hr, _, _ = syscall.SyscallN((*comObj)(sessEnumPtr).vtbl[3], uintptr(sessEnumPtr), uintptr(unsafe.Pointer(&count)))
	if hr != 0 {
		return nil, fmt.Errorf("IAudioSessionEnumerator.GetCount 失败: 0x%X", hr)
	}

	pids := make(map[uint32]bool)
	for i := int32(0); i < count; i++ {
		var ctrlPtr unsafe.Pointer
		hr, _, _ = syscall.SyscallN((*comObj)(sessEnumPtr).vtbl[4], uintptr(sessEnumPtr), uintptr(i), uintptr(unsafe.Pointer(&ctrlPtr)))
		if hr != 0 || ctrlPtr == nil {
			continue
		}
		// IAudioSessionControl::GetState -> slot 3
		var state uint32
		hrState, _, _ := syscall.SyscallN((*comObj)(ctrlPtr).vtbl[3], uintptr(ctrlPtr), uintptr(unsafe.Pointer(&state)))
		if hrState != 0 || state != audioSessionStateActive {
			comRelease(ctrlPtr)
			continue
		}

		// 检查峰值电平 > 0.0001，确认真的在出声，避免把已暂停的播放器误触发播放！
		meterPtr := comQueryInterface(ctrlPtr, &iidIAudioMeterInformation)
		if meterPtr != nil {
			var peak float32
			// IAudioMeterInformation::GetPeakValue -> slot 3
			hrPeak, _, _ := syscall.SyscallN((*comObj)(meterPtr).vtbl[3], uintptr(meterPtr), uintptr(unsafe.Pointer(&peak)))
			comRelease(meterPtr)
			if hrPeak != 0 || peak <= activeAudioPeakMin {
				comRelease(ctrlPtr)
				continue
			}
		}

		ctrl2Ptr := comQueryInterface(ctrlPtr, &iidIAudioSessionControl2)
		comRelease(ctrlPtr)
		if ctrl2Ptr == nil {
			continue
		}
		// IAudioSessionControl2::GetProcessId -> slot 14
		var pid uint32
		hrPid, _, _ := syscall.SyscallN((*comObj)(ctrl2Ptr).vtbl[14], uintptr(ctrl2Ptr), uintptr(unsafe.Pointer(&pid)))
		comRelease(ctrl2Ptr)
		if hrPid == 0 && pid != 0 && pid != windows.GetCurrentProcessId() {
			pids[pid] = true
		}
	}
	return pids, nil
}

type localPlayerSearch struct {
	pids    map[uint32]bool
	windows []uintptr
}

var (
	playerEnumMu     sync.Mutex
	playerEnumTarget *localPlayerSearch
	playerEnumCb     = syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		defer func() { _ = recover() }()
		if r, _, _ := procIsWindowVisible.Call(hwnd); r == 0 {
			return 1
		}
		var pid uint32
		_, _, _ = procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
		if playerEnumTarget == nil || !playerEnumTarget.pids[pid] {
			return 1
		}
		procName := lowerProcessName(pid)
		title := lowerWindowText(hwnd)
		cls := lowerWindowClass(hwnd)
		if looksLikeLocalPlayer(procName, title, cls) {
			playerEnumTarget.windows = append(playerEnumTarget.windows, hwnd)
		}
		return 1
	})
)

func findActiveLocalPlayerWindows(pids map[uint32]bool) []uintptr {
	if len(pids) == 0 {
		return nil
	}
	playerEnumMu.Lock()
	defer playerEnumMu.Unlock()
	search := &localPlayerSearch{pids: pids}
	playerEnumTarget = search
	_, _, _ = procEnumWindows.Call(playerEnumCb, 0)
	playerEnumTarget = nil
	return search.windows
}

func sendMediaPauseAppCommand(hwnd uintptr) bool {
	var res uintptr
	r, _, _ := procSendMessageTimeoutW.Call(
		hwnd,
		wmAppCommand,
		0,
		uintptr(appCommandMediaPause<<16),
		smtoAbortIfHung,
		200,
		uintptr(unsafe.Pointer(&res)),
	)
	return r != 0
}

func lowerProcessName(pid uint32) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, 1024)
	size := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &size); err != nil || size == 0 {
		return ""
	}
	return strings.ToLower(filepath.Base(windows.UTF16ToString(buf[:size])))
}

func lowerWindowText(hwnd uintptr) string {
	n, _, _ := procGetWindowTextLengthW.Call(hwnd)
	if n == 0 || n > 1024 {
		return ""
	}
	buf := make([]uint16, n+1)
	got, _, _ := procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if got == 0 {
		return ""
	}
	return strings.ToLower(windows.UTF16ToString(buf[:got]))
}

func lowerWindowClass(hwnd uintptr) string {
	var buf [256]uint16
	got, _, _ := procGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if got == 0 {
		return ""
	}
	return strings.ToLower(windows.UTF16ToString(buf[:got]))
}

func looksLikeLocalPlayer(procName, title, className string) bool {
	procMarkers := []string{
		"vlc", "potplayer", "mpv", "mpc-hc", "mpc-be",
		"wmplayer", "foobar2000", "musicbee", "aimp",
		"cloudmusic", "qqmusic", "yesplaymusic",
		"video.ui", "microsoft.media.player",
	}
	for _, m := range procMarkers {
		if strings.Contains(procName, m) {
			return true
		}
	}
	winMarkers := []string{
		"vlc", "potplayer", "mpv", "media player",
		"windows media player", "foobar2000", "musicbee",
		"aimp", "网易云音乐", "qqmusic",
	}
	for _, m := range winMarkers {
		if strings.Contains(title, m) || strings.Contains(className, m) {
			return true
		}
	}
	return false
}
