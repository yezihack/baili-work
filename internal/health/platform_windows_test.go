//go:build windows

package health

import (
	"context"
	"testing"
	"time"

	"github.com/rs/zerolog"
)

func TestWindowsMonitorRectDeduplication(t *testing.T) {
	in := []rect{
		{Left: 0, Top: 0, Right: 1920, Bottom: 1080},
		{Left: 0, Top: 0, Right: 1920, Bottom: 1080}, // 复制屏/镜像屏重复坐标
		{Left: 1920, Top: 0, Right: 3840, Bottom: 1080},
		{Left: 10, Top: 10, Right: 10, Bottom: 10}, // 无效零宽高
	}
	got := deduplicateMonitorRects(in)
	if len(got) != 2 {
		t.Fatalf("期望去重后剩余 2 块独立显示器，实际=%d (%+v)", len(got), got)
	}
}

func TestWindowsLowLevelKeyboardHookInstallAndCleanUnhook(t *testing.T) {
	if !shouldSwallowKeyEvent(0, true) {
		t.Fatal("HC_ACTION(0) 且阻断开启时必须吞掉按键")
	}
	if shouldSwallowKeyEvent(0, false) || shouldSwallowKeyEvent(-1, true) {
		t.Fatal("阻断关闭或 nCode<0 时不得吞掉按键")
	}
	if err := testInstallKeyboardHookRoundTrip(); err != nil {
		t.Fatalf("Windows WH_KEYBOARD_LL 安装与卸载自检失败: %v", err)
	}
	if kbHookBlockAll.Load() {
		t.Fatal("测试完成后键盘拦截标志必须为 false")
	}
}

func TestWindowsPlatformIdleAndMediaNoneAndSessionMonitor(t *testing.T) {
	p := newDefaultPlatform(zerolog.Nop())
	caps := p.Capabilities()
	if !caps.KeyboardHookSupported || !caps.MultiMonitorSupported || !caps.MediaControlSupported {
		t.Fatalf("Windows 平台应报告完整原生能力: %+v", caps)
	}

	if idle := p.IdleSeconds(); idle < 0 {
		t.Fatalf("IdleSeconds 不应为负: %d", idle)
	}

	// none 模式必须零副作用直接返回
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	paused, err := p.PauseMedia(ctx, MediaModeNone)
	if err != nil || paused {
		t.Fatalf("MediaModeNone 应返回 (false, nil)，实际=(%v, %v)", paused, err)
	}

	// 实机调用 WinRT GSMTC (video 模式) 与 WASAPI 枚举不应崩溃或挂起
	ctx2, cancel2 := context.WithTimeout(context.Background(), 800*time.Millisecond)
	defer cancel2()
	_, _ = pauseGSMTCSessions(ctx2, MediaModeVideo)
	_, _ = activeAudioProcessIDs()

	// 会话监控启停干净退出
	stop := p.StartSessionMonitor(func(bool) {})
	stop()
}
