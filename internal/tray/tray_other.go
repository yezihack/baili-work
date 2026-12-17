//go:build !windows

package tray

// Supported 返回当前平台是否启用系统托盘；非 Windows 平台暂未启用，关闭窗口时直接退出。
func Supported() bool { return false }

// Start 非 Windows 平台不启用托盘（关闭窗口仍是直接退出）。
func Start(_ func(), _ func()) {}

// Stop 非 Windows 平台的空操作。
func Stop() {}

// SetTooltip 非 Windows 平台的空操作。
func SetTooltip(_ string) {}

// SetLocale 非 Windows 平台的空操作。
func SetLocale(_ string) {}
