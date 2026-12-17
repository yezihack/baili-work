//go:build windows

package health

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	modWinmm           = windows.NewLazySystemDLL("winmm.dll")
	procPlaySoundW     = modWinmm.NewProc("PlaySoundW")
	procMciSendStringW = modWinmm.NewProc("mciSendStringW")
)

const (
	sndSync      = 0x0000
	sndAsync     = 0x0001
	sndNoDefault = 0x0002
	sndMemory    = 0x0004
	sndFilename  = 0x00020000
)

// audioMu 串行化异步 WAV 缓冲引用，确保 PlaySoundW(SND_MEMORY|SND_ASYNC) 播放期间
// 底层字节数组不会被 Go GC 回收或移动。
var (
	audioMu      sync.Mutex
	activeWavBuf []byte
)

// playWindowsSound 优先播放自定义本地音频，失败时自动回退到内置 3 款预设 WAV。
func playWindowsSound(preset string, customPath string, volume int) error {
	if volume < 0 {
		volume = 0
	}
	if volume > 100 {
		volume = 100
	}
	if volume == 0 {
		return nil
	}

	trimmed := strings.TrimSpace(customPath)
	if trimmed != "" {
		if _, err := os.Stat(trimmed); err == nil {
			if err := playCustomFileWindows(trimmed, volume); err == nil {
				return nil
			}
		}
	}
	return playPresetWAVWindows(preset, volume)
}

func playPresetWAVWindows(preset string, volume int) error {
	wav := SynthesizePresetWAV(preset, volume)
	if len(wav) < 44 {
		return fmt.Errorf("无效的合成音频缓冲")
	}

	audioMu.Lock()
	defer audioMu.Unlock()

	// 先停止上一段内存播放，再替换全局缓冲，防止旧播放指针悬空。
	_, _, _ = procPlaySoundW.Call(0, 0, 0)
	activeWavBuf = wav

	r, _, err := procPlaySoundW.Call(
		uintptr(unsafe.Pointer(&activeWavBuf[0])),
		0,
		sndMemory|sndAsync|sndNoDefault,
	)
	if r == 0 {
		return fmt.Errorf("PlaySoundW 播放失败: %v", err)
	}
	return nil
}

func playCustomFileWindows(filePath string, volume int) error {
	ext := strings.ToLower(filepath.Ext(filePath))
	if ext != ".wav" && ext != ".mp3" && ext != ".m4a" && ext != ".ogg" {
		return ErrInvalidAssetType
	}

	// MCI 支持 mp3 / wav / m4a 及音量调节（0–1000），无需外部进程。
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		absPath = filePath
	}
	// 防止引号破坏 MCI 命令语法。
	if strings.ContainsRune(absPath, '"') {
		return fmt.Errorf("音频路径包含不支持的引号字符")
	}

	audioMu.Lock()
	defer audioMu.Unlock()

	const alias = "baili_health_chime"
	_ = mciSend("close " + alias)

	openCmd := fmt.Sprintf(`open "%s" alias %s`, absPath, alias)
	if err := mciSend(openCmd); err != nil {
		// 若为 WAV 且 MCI 打开失败，回退 PlaySoundW(SND_FILENAME)
		if ext == ".wav" {
			ptr, uErr := windows.UTF16PtrFromString(absPath)
			if uErr == nil {
				r, _, pErr := procPlaySoundW.Call(uintptr(unsafe.Pointer(ptr)), 0, sndFilename|sndAsync|sndNoDefault)
				if r != 0 {
					return nil
				}
				return fmt.Errorf("PlaySoundW 文件播放失败: %v", pErr)
			}
		}
		return err
	}

	vol1000 := volume * 10
	_ = mciSend(fmt.Sprintf("setaudio %s volume to %d", alias, vol1000))
	if err := mciSend("play " + alias); err != nil {
		_ = mciSend("close " + alias)
		return err
	}
	return nil
}

func mciSend(cmd string) error {
	ptr, err := windows.UTF16PtrFromString(cmd)
	if err != nil {
		return err
	}
	r, _, _ := procMciSendStringW.Call(uintptr(unsafe.Pointer(ptr)), 0, 0, 0)
	if r != 0 {
		return fmt.Errorf("mciSendStringW(%q) 返回错误码 %d", cmd, r)
	}
	return nil
}
