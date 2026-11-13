//go:build windows

package winui

import (
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var (
	modDwmapi                 = windows.NewLazySystemDLL("dwmapi.dll")
	procDwmSetWindowAttribute = modDwmapi.NewProc("DwmSetWindowAttribute")
)

// dwmwaUseImmersiveDarkMode 是 DwmSetWindowAttribute 的属性枚举值，
// Win10 20H1（build 19041）起可用，用于切换标题栏/边框的沉浸式暗色。
const dwmwaUseImmersiveDarkMode = 20

// SetWindowThemeMode 根据 dark 切换原生窗口标题栏与边框的明暗。
//
// 复用 FindMainWindow（按「同进程 + 类名 wailsWindow」定位）拿到 HWND，
// 调用 DwmSetWindowAttribute 注入沉浸式暗色。找不到窗口或系统不支持时静默返回，
// 不影响 Web UI 主题（那一侧由前端主题 store 负责）。
func SetWindowThemeMode(dark bool) error {
	hwnd, err := FindMainWindow()
	if err != nil {
		return err
	}
	val := int32(0)
	if dark {
		val = 1
	}
	r, _, _ := procDwmSetWindowAttribute.Call(
		hwnd,
		uintptr(dwmwaUseImmersiveDarkMode),
		uintptr(unsafe.Pointer(&val)),
		uintptr(unsafe.Sizeof(val)),
	)
	// S_OK=0 / S_FALSE=1 视为成功；旧系统不支持该属性（返回错误码）时忽略。
	if r != 0 && r != 1 {
		return nil
	}
	return nil
}

// SystemPrefersDark 读取系统「应用使用浅色/深色模式」偏好。
//
// 注册表 AppsUseLightTheme：0 = 深色，1 = 浅色。键缺失或读取失败时按浅色处理
// （安全默认，避免误判为深色）。Go 侧用它解析 theme="system" 的实际明暗，
// 与前端 matchMedia('(prefers-color-scheme: dark)') 保持同向。
func SystemPrefersDark() bool {
	key, err := registry.OpenKey(
		registry.CURRENT_USER,
		`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`,
		registry.QUERY_VALUE,
	)
	if err != nil {
		return false
	}
	defer key.Close()
	val, _, err := key.GetIntegerValue("AppsUseLightTheme")
	if err != nil {
		return false
	}
	return val == 0
}
