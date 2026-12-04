//go:build windows

package winui

import "testing"

// TestShouldAttachThreadInput 覆盖「绕过 Windows 前台锁」的判定边界。
// 双击 exe 唤醒托盘实例时，发起进程不是前台进程，必须先 AttachThreadInput
// 到前台线程才能合法调用 SetForegroundWindow。以下场景不应附加：
// 没有前台窗口、线程 ID 缺失、或本来就是同一线程（附加到自身无意义且可能失败）。
func TestShouldAttachThreadInput(t *testing.T) {
	tests := []struct {
		name      string
		fgHwnd    uintptr
		fgThread  uintptr
		curThread uintptr
		want      bool
	}{
		{name: "不同线程需要附加", fgHwnd: 1, fgThread: 10, curThread: 20, want: true},
		{name: "无前台窗口不附加", fgHwnd: 0, fgThread: 10, curThread: 20, want: false},
		{name: "前台线程为零不附加", fgHwnd: 1, fgThread: 0, curThread: 20, want: false},
		{name: "当前线程为零不附加", fgHwnd: 1, fgThread: 10, curThread: 0, want: false},
		{name: "同一线程不附加", fgHwnd: 1, fgThread: 10, curThread: 10, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := shouldAttachThreadInput(tt.fgHwnd, tt.fgThread, tt.curThread); got != tt.want {
				t.Fatalf("shouldAttachThreadInput(%d, %d, %d) = %v, 期望 %v",
					tt.fgHwnd, tt.fgThread, tt.curThread, got, tt.want)
			}
		})
	}
}
