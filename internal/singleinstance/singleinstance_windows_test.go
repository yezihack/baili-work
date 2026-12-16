//go:build windows

package singleinstance

import (
	"fmt"
	"sync/atomic"
	"testing"
	"time"
)

func uniqueTestMutex(t *testing.T) string {
	t.Helper()
	return fmt.Sprintf(`Local\bailiwork-test-si-%d-%d`, time.Now().UnixNano(), len(t.Name()))
}

func TestAcquireFirstSucceedsImmediately(t *testing.T) {
	name := uniqueTestMutex(t)
	g, res, err := acquireWith(name, func() bool { return false }, time.Second, 20*time.Millisecond)
	if err != nil {
		t.Fatalf("acquireWith failed: %v", err)
	}
	defer g.Close()
	if !res.IsFirst || res.Waited != 0 || res.Activated || res.StuckWithoutWindow {
		t.Fatalf("unexpected result: %+v", res)
	}
}

func TestAcquireActivatesLiveWindowImmediately(t *testing.T) {
	name := uniqueTestMutex(t)
	g1, _, err := acquireWith(name, nil, time.Second, 20*time.Millisecond)
	if err != nil {
		t.Fatalf("first acquire failed: %v", err)
	}
	defer g1.Close()

	var activateCalls atomic.Int32
	g2, res, err := acquireWith(name, func() bool {
		activateCalls.Add(1)
		return true
	}, time.Second, 20*time.Millisecond)
	if err != nil {
		t.Fatalf("second acquire failed: %v", err)
	}
	if g2 != nil {
		g2.Close()
		t.Fatal("expected nil guard when live window activated")
	}
	if res.IsFirst || !res.Activated || res.StuckWithoutWindow || activateCalls.Load() != 1 {
		t.Fatalf("unexpected result=%+v activateCalls=%d", res, activateCalls.Load())
	}
}

// 回归测试：前序实例正在退出（窗口已毁，activate=false），但几百毫秒后释放互斥锁；
// 新双击启动的实例应等待接管，而非立即静默退出。
func TestAcquireWaitsForExitingInstanceWithoutWindow(t *testing.T) {
	name := uniqueTestMutex(t)
	g1, _, err := acquireWith(name, nil, time.Second, 20*time.Millisecond)
	if err != nil {
		t.Fatalf("first acquire failed: %v", err)
	}

	go func() {
		time.Sleep(150 * time.Millisecond)
		g1.Close()
	}()

	g2, res, err := acquireWith(name, func() bool { return false }, 2*time.Second, 30*time.Millisecond)
	if err != nil {
		t.Fatalf("second acquire failed: %v", err)
	}
	if g2 == nil {
		t.Fatalf("expected second acquire to take over after release, got res=%+v", res)
	}
	defer g2.Close()
	if !res.IsFirst || res.Waited <= 0 || res.StuckWithoutWindow {
		t.Fatalf("unexpected takeover result: %+v", res)
	}
}

// 回归测试：互斥锁长时间被无窗口残留进程占住时，应明确返回 StuckWithoutWindow，
// 供上层落盘日志并弹窗提示用户，绝不能静默失败。
func TestAcquireReportsStuckWithoutWindowOnTimeout(t *testing.T) {
	name := uniqueTestMutex(t)
	g1, _, err := acquireWith(name, nil, time.Second, 20*time.Millisecond)
	if err != nil {
		t.Fatalf("first acquire failed: %v", err)
	}
	defer g1.Close()

	g2, res, err := acquireWith(name, func() bool { return false }, 120*time.Millisecond, 30*time.Millisecond)
	if err != nil {
		t.Fatalf("second acquire failed: %v", err)
	}
	if g2 != nil {
		g2.Close()
		t.Fatal("expected nil guard on stuck timeout")
	}
	if res.IsFirst || res.Activated || !res.StuckWithoutWindow {
		t.Fatalf("expected StuckWithoutWindow=true, got %+v", res)
	}
}
