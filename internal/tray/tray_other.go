//go:build !windows

package tray

// Start 非 Windows 平台不启用托盘（关闭窗口仍是直接退出）。
func Start(_ func(), _ func()) {}

// Stop 非 Windows 平台的空操作。
func Stop() {}

// SetTooltip 非 Windows 平台的空操作。
func SetTooltip(_ string) {}
