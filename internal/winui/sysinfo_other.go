//go:build !windows

package winui

import "runtime"

// OSVersion 非 Windows 平台直接返回 GOOS，仅供交叉编译与开发期占位。
func OSVersion() string { return runtime.GOOS }
