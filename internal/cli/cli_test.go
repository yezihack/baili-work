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
