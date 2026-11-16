package gpu

import (
	"os"
	"testing"
	"time"
)

// waitPoints 轮询等待监控累积到至少 n 个点。
//
// 采样在独立 goroutine 里跑，启动后立刻采一帧但调度时机不定，因此用轮询
// 而不是固定 sleep，避免偶发失败。硬件不可用（无显卡 / 非 Windows）时
// Service.Snapshot 返回错误，监控仍会记录进程侧读数，这个断言依然成立。
func waitPoints(t *testing.T, s *Service, n int) []MonitorPoint {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if pts := s.GPUMonitorData(0).Points; len(pts) >= n {
			return pts
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("等待 %d 个采样点超时", n)
	return nil
}

// TestGPUMonitor 覆盖启动 / 采样 / 暂停 / 重置 / 换 PID 的完整生命周期，
// 以及配置越界时的夹紧行为。两段共用同一个 Service：gpu.New 会读显卡与
// nvidia-smi，初始化本身有开销，没必要为每个用例各建一次。
func TestGPUMonitor(t *testing.T) {
	s := New()
	defer func() { _ = s.Close() }()

	pid := os.Getpid()
	var calls int
	deps := MonitorDeps{
		TotalMemoryBytes: 16 << 30,
		LogicalCPUs:      8,
		Proc: func(int) MonitorProc {
			calls++
			return MonitorProc{Name: "测试进程", CPUPercent: 12.5, MemoryBytes: 256 << 20, Present: true}
		},
	}

	t.Run("生命周期", func(t *testing.T) {
		state := s.StartGPUMonitor(pid, 1000, 300, deps)
		if !state.Active {
			t.Fatalf("启动后应为 Active，实际 %+v", state)
		}
		if state.PID != pid || state.IntervalMS != 1000 || state.WindowSec != 300 {
			t.Fatalf("状态字段与入参不一致：%+v", state)
		}
		if state.TotalMemoryBytes != 16<<30 || state.LogicalCPUs != 8 {
			t.Fatalf("仪表盘分母未透传：%+v", state)
		}

		pts := waitPoints(t, s, 2)
		last := pts[len(pts)-1]
		if !last.Present {
			t.Fatalf("进程侧读数存在时应标记 Present：%+v", last)
		}
		if last.ProcCPUPercent != 12.5 || last.ProcMemoryBytes != 256<<20 {
			t.Fatalf("进程侧读数未写入采样点：%+v", last)
		}
		if last.Timestamp == 0 {
			t.Fatalf("采样点缺少时间戳：%+v", last)
		}
		if calls == 0 {
			t.Fatal("未调用注入的进程读数回调")
		}

		// 暂停：不再增长，但历史保留
		paused := s.StopGPUMonitor()
		if paused.Active {
			t.Fatalf("暂停后应为非 Active：%+v", paused)
		}
		kept := len(s.GPUMonitorData(0).Points)
		time.Sleep(1200 * time.Millisecond)
		if grew := len(s.GPUMonitorData(0).Points); grew != kept {
			t.Fatalf("暂停后仍在采样：%d → %d", kept, grew)
		}
		if kept == 0 {
			t.Fatal("暂停不应清空历史")
		}

		// 重置：只清点，不重启采样
		if got := s.ResetGPUMonitor(pid).PointCount; got != 0 {
			t.Fatalf("重置后应无点，实际 %d", got)
		}
		if again := s.GPUMonitorState(); again.Active {
			t.Fatalf("重置不应恢复采样：%+v", again)
		}

		// 换 PID：旧会话归档，新会话从自己的历史开始
		other := s.StartGPUMonitor(pid+100000, 2000, 60, deps)
		if other.PID != pid+100000 || other.WindowSec != 60 {
			t.Fatalf("换 PID 后状态不匹配：%+v", other)
		}
		if other.PointCount > 1 {
			t.Fatalf("新 PID 不应继承上一个 PID 的点：%d", other.PointCount)
		}
		_ = s.StopGPUMonitor()

		// 非法 PID：只回说明，不起采样，且后续 Stop/Close 不会卡住
		invalid := s.StartGPUMonitor(0, 1000, 60, deps)
		if invalid.Active || invalid.Message == "" {
			t.Fatalf("非法 PID 应返回未启动状态与说明：%+v", invalid)
		}
		_ = s.StopGPUMonitor()
	})

	t.Run("配置夹紧", func(t *testing.T) {
		st := s.StartGPUMonitor(pid, 1, 1, MonitorDeps{})
		if st.IntervalMS != MonitorMinIntervalMS || st.WindowSec != MonitorMinWindowSec {
			t.Fatalf("下限未夹紧：%+v", st)
		}
		st = s.StartGPUMonitor(pid, 999999, 99999999, MonitorDeps{})
		if st.IntervalMS != MonitorMaxIntervalMS || st.WindowSec != MonitorMaxWindowSec {
			t.Fatalf("上限未夹紧：%+v", st)
		}
		_ = s.StopGPUMonitor()
	})
}
