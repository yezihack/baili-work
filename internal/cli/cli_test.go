package cli

import (
	"testing"

	"github.com/spf13/cobra"
)

// TestMousetrapDisabledForDesktopApp 回归测试（2026-12-16 事故）：
// cobra 在 Windows 下默认开启 MousetrapHelpText，父进程为 explorer.exe 时会
// 静默等待 5 秒后直接 os.Exit(1)，导致桌面应用「命令行可运行、资源管理器双击无反应」。
// 本测试锁死桌面入口必须始终禁用 mousetrap。
func TestMousetrapDisabledForDesktopApp(t *testing.T) {
	if cobra.MousetrapHelpText != "" {
		t.Fatalf("桌面 GUI 应用必须清空 cobra.MousetrapHelpText，实际=%q", cobra.MousetrapHelpText)
	}
}

// TestShouldPreventClose 回归测试：
// macOS / Linux 无系统托盘，点击窗口关闭必须返回 false 正常退出，
// 防止窗口被 WindowHide 隐藏后没有托盘入口可以恢复或退出。
func TestShouldPreventClose(t *testing.T) {
	cases := []struct {
		name          string
		traySupported bool
		forceQuit     bool
		wantPrevent   bool
	}{
		{"Windows 点 X 隐藏到托盘", true, false, true},
		{"Windows 托盘或状态栏主动退出", true, true, false},
		{"macOS/Linux 点 X 直接退出", false, false, false},
		{"macOS/Linux 主动退出", false, true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := shouldPreventClose(tc.traySupported, tc.forceQuit); got != tc.wantPrevent {
				t.Fatalf("shouldPreventClose(%v, %v) = %v, want %v", tc.traySupported, tc.forceQuit, got, tc.wantPrevent)
			}
		})
	}
}
