//go:build windows

package winui

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	procGetUserPreferredUILanguages = modKernel32.NewProc("GetUserPreferredUILanguages")
	procGetUserDefaultLocaleName    = modKernel32.NewProc("GetUserDefaultLocaleName")
)

const (
	muiLanguageName    = 0x00000008 // MUI_LANGUAGE_NAME
	localeNameMaxLen   = 85         // LOCALE_NAME_MAX_LENGTH
)

// SystemLocaleTags 返回当前 Windows 用户的系统显示语言标签列表（按优先级排序，如 ["zh-CN", "en-US"]）。
//
// 优先读取 Windows「系统显示语言」列表（GetUserPreferredUILanguages），
// 读取失败时回退到用户默认区域设置（GetUserDefaultLocaleName）。
func SystemLocaleTags() []string {
	if tags := userPreferredUILanguages(); len(tags) > 0 {
		return tags
	}
	if tag := userDefaultLocaleName(); tag != "" {
		return []string{tag}
	}
	return nil
}

func userPreferredUILanguages() []string {
	var numLangs uint32
	var bufLen uint32
	r, _, _ := procGetUserPreferredUILanguages.Call(
		muiLanguageName,
		uintptr(unsafe.Pointer(&numLangs)),
		0,
		uintptr(unsafe.Pointer(&bufLen)),
	)
	if r == 0 || bufLen == 0 {
		return nil
	}
	buf := make([]uint16, bufLen)
	r, _, _ = procGetUserPreferredUILanguages.Call(
		muiLanguageName,
		uintptr(unsafe.Pointer(&numLangs)),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&bufLen)),
	)
	if r == 0 {
		return nil
	}
	return parseUTF16MultiString(buf)
}

func userDefaultLocaleName() string {
	var buf [localeNameMaxLen]uint16
	r, _, _ := procGetUserDefaultLocaleName.Call(
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
	)
	if r == 0 {
		return ""
	}
	return windows.UTF16ToString(buf[:])
}

// parseUTF16MultiString 解析 Windows 双空终止（REG_MULTI_SZ / MUI）UTF-16 列表。
func parseUTF16MultiString(buf []uint16) []string {
	var out []string
	start := 0
	for i, c := range buf {
		if c != 0 {
			continue
		}
		if i == start {
			break
		}
		out = append(out, windows.UTF16ToString(buf[start:i]))
		start = i + 1
	}
	return out
}
