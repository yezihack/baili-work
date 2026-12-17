package app

import (
	"context"
	"sync"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/yezihack/baili-work/internal/ai"
)

const (
	defaultAIAutoCheckIntervalMin = 60
	minAIAutoCheckIntervalMin     = 15
	maxAIAutoCheckIntervalMin     = 1440
	aiHealthStartupDelay          = 10 * time.Second
	aiHealthSaveDelay             = 1500 * time.Millisecond
)

// AIHealthEvent 推送给前端的 AI 模型可用性状态事件（ai:status:updated）。
type AIHealthEvent struct {
	Checking  bool            `json:"checking"`
	CheckedAt string          `json:"checkedAt"`
	Statuses  []AIModelStatus `json:"statuses"`
}

// emitAIHealthEvent 抽成包级变量，便于单元测试断言推送载荷而不依赖 Wails 运行时。
var emitAIHealthEvent = func(ctx context.Context, ev AIHealthEvent) {
	if ctx == nil {
		return
	}
	wailsruntime.EventsEmit(ctx, "ai:status:updated", ev)
}

// probeAIEndpoint 抽成包级变量，便于单元测试替换真实网络探测。
var probeAIEndpoint = func(a *App, ctx context.Context, ep ai.Endpoint, timeoutSec int) AITestResult {
	return a.testSingleEndpointCtx(ctx, ep, timeoutSec)
}

// normalizeAIAutoCheckInterval 规范化自动检查间隔：
// 0 表示「仅启动时检查一次」，正值限制在 15–1440 分钟之间，避免高频探针打满免费额度。
func normalizeAIAutoCheckInterval(min int) int {
	if min <= 0 {
		return 0
	}
	if min < minAIAutoCheckIntervalMin {
		return minAIAutoCheckIntervalMin
	}
	if min > maxAIAutoCheckIntervalMin {
		return maxAIAutoCheckIntervalMin
	}
	return min
}

// startAIHealthCheck 按当前 AI 设置启动后台可用性检查调度。
// initialDelay 控制首次启动探测的等待时长；若配置未开启 AI 或未开启自动检查，则不启动 goroutine。
func (a *App) startAIHealthCheck(initialDelay time.Duration) {
	s := a.getAISettings()
	if !s.Enabled || !s.AutoCheckEnabled || len(a.aiEndpoints(s)) == 0 {
		return
	}

	a.aiHealthMu.Lock()
	if a.aiHealthStop != nil {
		a.aiHealthMu.Unlock()
		return
	}
	stop := make(chan struct{})
	done := make(chan struct{})
	a.aiHealthStop = stop
	a.aiHealthDone = done
	a.aiHealthMu.Unlock()

	intervalMin := normalizeAIAutoCheckInterval(s.AutoCheckIntervalMin)
	if initialDelay < 0 {
		initialDelay = 0
	}

	go func() {
		defer close(done)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		go func() {
			<-stop
			cancel()
		}()

		if initialDelay > 0 {
			timer := time.NewTimer(initialDelay)
			select {
			case <-stop:
				timer.Stop()
				return
			case <-timer.C:
			}
		}

		// 首次（启动 / 刚开启自动检查）执行一次全量可用性探测。
		a.runAIHealthCheckOnce(ctx, false)

		if intervalMin <= 0 {
			return
		}

		ticker := time.NewTicker(time.Duration(intervalMin) * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				// 定时复检跳过当前仍处于冷却/退避期的模型，避免在限速期反复撞墙浪费额度。
				a.runAIHealthCheckOnce(ctx, true)
			}
		}
	}()
}

// stopAIHealthCheck 停止后台可用性检查并等待 goroutine 退出（同时取消在途 HTTP 探测）。
func (a *App) stopAIHealthCheck() {
	a.aiHealthMu.Lock()
	stop := a.aiHealthStop
	done := a.aiHealthDone
	a.aiHealthStop = nil
	a.aiHealthDone = nil
	a.aiHealthMu.Unlock()

	if stop != nil {
		close(stop)
	}
	if done != nil {
		<-done
	}
}

// restartAIHealthCheck 保存设置后按新开关与间隔重建后台调度。
// runSoon 为 true 时（刚开启自动检查或候选变更），短延迟后立即探测一次；否则仅在间隔到期后复检。
func (a *App) restartAIHealthCheck(runSoon bool) {
	a.stopAIHealthCheck()
	s := a.getAISettings()
	if !s.Enabled || !s.AutoCheckEnabled || len(a.aiEndpoints(s)) == 0 {
		return
	}
	if runSoon || !a.hasAnyAIProbeMeta() {
		a.startAIHealthCheck(aiHealthSaveDelay)
		return
	}
	intervalMin := normalizeAIAutoCheckInterval(s.AutoCheckIntervalMin)
	if intervalMin <= 0 {
		return // 仅启动时检查且已有探测记录，不重复消耗额度
	}
	a.startAIHealthCheck(time.Duration(intervalMin) * time.Minute)
}

func (a *App) hasAnyAIProbeMeta() bool {
	a.aiTestBackoffMu.Lock()
	defer a.aiTestBackoffMu.Unlock()
	return len(a.aiProbeMeta) > 0
}

// runAIHealthCheckOnce 执行一轮后台并发可用性探测。
// skipCooling 为 true 时跳过当前仍在冷却期的候选；正在执行探测时自动去重跳过。
func (a *App) runAIHealthCheckOnce(ctx context.Context, skipCooling bool) {
	if !a.aiHealthRunning.CompareAndSwap(false, true) {
		return
	}
	defer a.aiHealthRunning.Store(false)

	s := a.getAISettings()
	if !s.Enabled || !s.AutoCheckEnabled {
		return
	}
	eps := a.aiEndpoints(s)
	if len(eps) == 0 {
		return
	}

	targets := eps
	if skipCooling {
		statuses := a.GetAIModelStatus()
		availByIdx := make(map[int]bool, len(statuses))
		for _, st := range statuses {
			availByIdx[st.Index] = st.Available
		}
		filtered := make([]ai.Endpoint, 0, len(eps))
		for _, ep := range eps {
			if avail, ok := availByIdx[ep.Index]; !ok || avail {
				filtered = append(filtered, ep)
			}
		}
		targets = filtered
	}
	if len(targets) == 0 {
		return
	}

	a.broadcastAIHealth(true)

	var wg sync.WaitGroup
	okCount := 0
	var countMu sync.Mutex
	for _, ep := range targets {
		wg.Add(1)
		go func(ep ai.Endpoint) {
			defer wg.Done()
			res := probeAIEndpoint(a, ctx, ep, s.TimeoutSec)
			if ctx.Err() != nil {
				return
			}
			a.noteAITestResultWithLatency(ep.Index, res.OK, res.Message, res.LatencyMs)
			if res.OK {
				countMu.Lock()
				okCount++
				countMu.Unlock()
			}
		}(ep)
	}
	wg.Wait()
	if ctx.Err() != nil {
		return
	}

	a.log.Info().
		Int("checked", len(targets)).
		Int("ok", okCount).
		Int("failed", len(targets)-okCount).
		Msg("AI 模型可用性自动检查完成")
	a.broadcastAIHealth(false)
}

func (a *App) broadcastAIHealth(checking bool) {
	emitAIHealthEvent(a.ctx, AIHealthEvent{
		Checking:  checking,
		CheckedAt: time.Now().Format(time.RFC3339),
		Statuses:  a.GetAIModelStatus(),
	})
}
