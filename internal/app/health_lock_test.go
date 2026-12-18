package app

import (
	"testing"

	"github.com/yezihack/baili-work/internal/winui"
)

func TestDecideLockEndWindowAction(t *testing.T) {
	tests := []struct {
		name string
		prev winui.MainWindowSnapshot
		want lockEndWindowAction
	}{
		{
			name: "无有效快照时不操作",
			prev: winui.MainWindowSnapshot{},
			want: lockEndWindowKeep,
		},
		{
			name: "锁屏前隐藏到托盘则结束后仍隐藏",
			prev: winui.MainWindowSnapshot{Valid: true, Visible: false},
			want: lockEndWindowHideToTray,
		},
		{
			name: "最大化后隐藏到托盘仍按托盘处理（先判不可见）",
			prev: winui.MainWindowSnapshot{Valid: true, Visible: false, Zoomed: true},
			want: lockEndWindowHideToTray,
		},
		{
			name: "任务栏可见普通窗口保持不变",
			prev: winui.MainWindowSnapshot{Valid: true, Visible: true},
			want: lockEndWindowKeep,
		},
		{
			name: "任务栏可见最大化窗口保持最大化",
			prev: winui.MainWindowSnapshot{Valid: true, Visible: true, Zoomed: true},
			want: lockEndWindowMaximise,
		},
		{
			name: "任务栏最小化窗口保持最小化",
			prev: winui.MainWindowSnapshot{Valid: true, Visible: true, Iconic: true},
			want: lockEndWindowMinimise,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := decideLockEndWindowAction(tt.prev); got != tt.want {
				t.Fatalf("decideLockEndWindowAction(%+v) = %v, 期望 %v", tt.prev, got, tt.want)
			}
		})
	}
}
