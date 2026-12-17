package app

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yezihack/baili-work/internal/ai"
)

func TestNormalizeAIAutoCheckInterval(t *testing.T) {
	cases := map[int]int{
		-10:  0,
		0:    0,
		1:    15,
		14:   15,
		15:   15,
		30:   30,
		60:   60,
		1440: 1440,
		9999: 1440,
	}
	for in, want := range cases {
		if got := normalizeAIAutoCheckInterval(in); got != want {
			t.Fatalf("normalizeAIAutoCheckInterval(%d) = %d, want %d", in, got, want)
		}
	}
}

func TestAIHealthCheckProbesAndUpdatesStatus(t *testing.T) {
	a, _ := newAITestApp(t)
	if err := a.saveAIToStore(AISettings{
		Enabled:              true,
		TimeoutSec:           30,
		AutoCheckEnabled:     true,
		AutoCheckIntervalMin: 0,
		Candidates: []AICandidate{
			{Name: "主模型", Protocol: "openai", BaseURL: "https://a/v1", APIKey: "k1", Model: "m1"},
			{Name: "备模型", Protocol: "openai", BaseURL: "https://b/v1", APIKey: "k2", Model: "m2"},
		},
	}); err != nil {
		t.Fatalf("保存 AI 配置失败: %v", err)
	}

	// 探测前：Checked 必须为 false，避免界面误判为「已验证可用」
	before := a.GetAIModelStatus()
	if len(before) != 2 || before[0].Checked || before[1].Checked {
		t.Fatalf("探测前 Checked 应为 false，实际: %+v", before)
	}

	origProbe := probeAIEndpoint
	origEmit := emitAIHealthEvent
	t.Cleanup(func() {
		probeAIEndpoint = origProbe
		emitAIHealthEvent = origEmit
	})

	probeAIEndpoint = func(_ *App, _ context.Context, ep ai.Endpoint, _ int) AITestResult {
		if ep.Index == 0 {
			return AITestResult{Index: 0, Name: ep.Name, Model: ep.Config.Model, OK: true, Message: "连接正常", LatencyMs: 128}
		}
		return AITestResult{Index: 1, Name: ep.Name, Model: ep.Config.Model, OK: false, Message: "429 rate limited", LatencyMs: 85}
	}

	var mu sync.Mutex
	var events []AIHealthEvent
	emitAIHealthEvent = func(_ context.Context, ev AIHealthEvent) {
		mu.Lock()
		events = append(events, ev)
		mu.Unlock()
	}

	a.runAIHealthCheckOnce(context.Background(), false)

	after := a.GetAIModelStatus()
	if !after[0].Checked || !after[0].Available || after[0].LastLatencyMs != 128 || after[0].LastCheckedAt == "" {
		t.Fatalf("候选 0 应标记为已验证可用且含耗时，实际: %+v", after[0])
	}
	if !after[1].Checked || after[1].Available || after[1].LastLatencyMs != 85 {
		t.Fatalf("候选 1 失败后应冻结且标记已探测，实际: %+v", after[1])
	}

	mu.Lock()
	evCount := len(events)
	mu.Unlock()
	if evCount < 2 || !events[0].Checking || events[evCount-1].Checking {
		t.Fatalf("应先推送 Checking=true 再推送 Checking=false，实际: %+v", events)
	}

	// 定时复检（skipCooling=true）必须跳过仍在冷却期的候选 1，只测候选 0
	var probed []int
	probeAIEndpoint = func(_ *App, _ context.Context, ep ai.Endpoint, _ int) AITestResult {
		mu.Lock()
		probed = append(probed, ep.Index)
		mu.Unlock()
		return AITestResult{Index: ep.Index, OK: true, Message: "连接正常", LatencyMs: 90}
	}
	a.runAIHealthCheckOnce(context.Background(), true)
	if len(probed) != 1 || probed[0] != 0 {
		t.Fatalf("skipCooling 应跳过冷却中的候选 1，实际探测下标: %+v", probed)
	}

	// 手动清除冷却：失败的候选 1 回到「待检测」（Checked=false），成功的候选 0 保持已验证
	a.ClearAICooldowns()
	cleared := a.GetAIModelStatus()
	if !cleared[0].Checked || cleared[1].Checked || !cleared[1].Available {
		t.Fatalf("清除冷却后候选 0 应保留已验证、候选 1 应回到待检测，实际: %+v", cleared)
	}
}

func TestAIHealthCheckStartAndStopLifecycle(t *testing.T) {
	a, _ := newAITestApp(t)
	if err := a.saveAIToStore(AISettings{
		Enabled:              true,
		TimeoutSec:           30,
		AutoCheckEnabled:     true,
		AutoCheckIntervalMin: 0,
		Candidates: []AICandidate{
			{Name: "主模型", Protocol: "openai", BaseURL: "https://a/v1", APIKey: "k1", Model: "m1"},
		},
	}); err != nil {
		t.Fatalf("保存 AI 配置失败: %v", err)
	}

	origProbe := probeAIEndpoint
	origEmit := emitAIHealthEvent
	t.Cleanup(func() {
		a.stopAIHealthCheck()
		probeAIEndpoint = origProbe
		emitAIHealthEvent = origEmit
	})

	var calls atomic.Int32
	doneCh := make(chan struct{}, 1)
	probeAIEndpoint = func(_ *App, _ context.Context, ep ai.Endpoint, _ int) AITestResult {
		calls.Add(1)
		select {
		case doneCh <- struct{}{}:
		default:
		}
		return AITestResult{Index: ep.Index, OK: true, Message: "ok", LatencyMs: 42}
	}
	emitAIHealthEvent = func(_ context.Context, _ AIHealthEvent) {}

	a.startAIHealthCheck(10 * time.Millisecond)
	select {
	case <-doneCh:
	case <-time.After(2 * time.Second):
		t.Fatal("启动后自动检查未按预期触发")
	}
	a.stopAIHealthCheck()
	if calls.Load() != 1 {
		t.Fatalf("仅启动检查模式下应执行 1 次探测，实际 %d", calls.Load())
	}
}
