package cli

import (
	"testing"

	"github.com/spf13/cobra"

	"github.com/yezihack/baili-work/internal/ainews"
	"github.com/yezihack/baili-work/internal/gpu"
	"github.com/yezihack/baili-work/internal/health"
	"github.com/yezihack/baili-work/internal/navigation"
	"github.com/yezihack/baili-work/internal/ports"
	"github.com/yezihack/baili-work/internal/processes"
	"github.com/yezihack/baili-work/internal/traffic"
	"github.com/yezihack/baili-work/internal/trendshift"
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

// TestFullNavigationTreeRespectsMaxLabelWidth 锁死全量已挂载导航树的标题宽度上限，
// 确保所有内置与外挂模块的左侧导航名均不超过 4 个汉字（等效宽度 <= navigation.MaxLabelWidth）。
func TestFullNavigationTreeRespectsMaxLabelWidth(t *testing.T) {
	navSvc, err := navigation.New(navigation.DefaultTree())
	if err != nil {
		t.Fatalf("初始化默认导航树失败: %v", err)
	}
	mounts := []struct {
		parent string
		nodes  []*navigation.Node
	}{
		{"", trendshift.Nodes()},
		{"", ainews.Nodes()},
		{"", health.Nodes()},
		{"", ports.Nodes()},
		{gpu.GroupID, gpu.Nodes()},
		{processes.GroupID, processes.Nodes()},
		{traffic.GroupID, traffic.Nodes()},
	}
	for _, m := range mounts {
		if err := navSvc.Mount(m.parent, m.nodes...); err != nil {
			t.Fatalf("挂载导航节点(parent=%q)失败: %v", m.parent, err)
		}
	}
	navSvc.MoveToEnd("group.system")

	var check func(nodes []*navigation.Node)
	check = func(nodes []*navigation.Node) {
		for _, n := range nodes {
			if w := navigation.LabelWidth(n.Label); w > navigation.MaxLabelWidth {
				t.Errorf("节点 %s 标题 %q 超出 4 汉字上限（等效宽度 %d/%d）", n.ID, n.Label, w, navigation.MaxLabelWidth)
			}
			check(n.Children)
		}
	}
	check(navSvc.Tree())
}
