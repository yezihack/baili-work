package processes

import (
	"sync"
	"testing"
	"time"
)

// fakeCollector 让监听单测完全脱离 Windows 进程 API。
// 每次 Samples 把累计 CPU 时间往前推一点，模拟一个持续吃 CPU 的进程。
type fakeCollector struct {
	mu     sync.Mutex
	step   float64
	ticks  int
	closed bool
}

func (f *fakeCollector) Samples() ([]Sample, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ticks++
	t := float64(f.ticks) * f.step
	return []Sample{
		{PID: 100, Name: "demo.exe", CPUTimeMS: t, MemoryBytes: 100 << 20},
		{PID: 101, Name: "demo.exe", CPUTimeMS: t / 2, MemoryBytes: 200 << 20},
		{PID: 200, Name: "other.exe", CPUTimeMS: t, MemoryBytes: 50 << 20},
	}, nil
}

func (f *fakeCollector) Host() (Host, error) {
	return Host{TotalMemoryBytes: 16 << 30, LogicalCPUs: 8}, nil
}

func (f *fakeCollector) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closed = true
	return nil
}

func testService() *Service {
	return &Service{
		c:    &fakeCollector{step: 12},
		host: Host{TotalMemoryBytes: 16 << 30, LogicalCPUs: 8},
	}
}

func testGPU() GPUContext {
	return GPUContext{
		Available:           true,
		DeviceName:          "fake gpu",
		DedicatedTotalBytes: 8 << 30,
		DedicatedUsedBytes:  2 << 30,
		Processes: map[int]GPUUsage{
			100: {DedicatedUsedBytes: 512 << 20, GPUPercent: 12},
		},
	}
}

func TestClampInt(t *testing.T) {
	if got := clampInt(0, 1000, 60000); got != 1000 {
		t.Fatalf("下限应为 1000，实际 %d", got)
	}
	if got := clampInt(999999, 1000, 60000); got != 60000 {
		t.Fatalf("上限应为 60000，实际 %d", got)
	}
	if got := clampInt(3600, 60, 86400); got != 3600 {
		t.Fatalf("区间内应原样返回，实际 %d", got)
	}
}

func TestTrimPointsWindowAndCap(t *testing.T) {
	now := time.UnixMilli(1_700_000_000_000)
	pts := make([]MonitorPoint, 0, 5)
	for i := 0; i < 5; i++ {
		pts = append(pts, MonitorPoint{Timestamp: now.Add(-time.Duration(90-i*10) * time.Second).UnixMilli()})
	}
	// 窗口 60 秒：90s / 80s / 70s 三个点该被丢掉
	trimPoints(&pts, now, 60*time.Second)
	if len(pts) != 2 {
		t.Fatalf("窗口裁剪后应剩 2 个点，实际 %d", len(pts))
	}
	if pts[0].Timestamp != now.Add(-60*time.Second).UnixMilli() {
		t.Fatal("裁剪后第一个点应是 60 秒前的边界点")
	}

	big := make([]MonitorPoint, monitorMaxPoints+10)
	for i := range big {
		big[i] = MonitorPoint{Timestamp: now.Add(-time.Duration(len(big)-i) * time.Second).UnixMilli()}
	}
	trimPoints(&big, now, 24*time.Hour)
	if len(big) != monitorMaxPoints {
		t.Fatalf("超过上限应裁到 %d 个点，实际 %d", monitorMaxPoints, len(big))
	}
}

func TestMonitorLifecycle(t *testing.T) {
	s := testService()
	if got := s.MonitorState(); got.Active || got.Message != "监听未启动" {
		t.Fatalf("未启动时应返回明确提示，实际 %+v", got)
	}
	if data := s.MonitorData(0); len(data.Points) != 0 {
		t.Fatal("未启动时不应有点")
	}

	st := s.StartMonitor("DEMO.EXE", 1000, 3600, testGPU)
	if !st.Active || st.Key != "demo.exe" || st.IntervalMS != 1000 || st.WindowSec != 3600 {
		t.Fatalf("启动状态不正确：%+v", st)
	}
	if st.Name != "demo" {
		t.Fatalf("显示名应为 demo，实际 %q", st.Name)
	}

	// 采样 goroutine 启动后会立刻采一帧，等它写完再断言
	var data MonitorData
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		data = s.MonitorData(0)
		if len(data.Points) > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if len(data.Points) == 0 {
		t.Fatal("启动后应至少采到一个点")
	}
	p := data.Points[0]
	if !p.Present {
		t.Fatal("demo.exe 在快照里，Present 应为 true")
	}
	if p.MemoryBytes != 300<<20 {
		t.Fatalf("软件内存应为两个 PID 之和 300MB，实际 %d", p.MemoryBytes)
	}
	if p.DedicatedUsedBytes != 512<<20 {
		t.Fatalf("软件专用显存应为 512MB，实际 %d", p.DedicatedUsedBytes)
	}
	if p.TotalDedicatedBytes != 2<<30 {
		t.Fatalf("整机显存应取 Adapter Memory 全局读数，实际 %d", p.TotalDedicatedBytes)
	}
	if !data.State.Active || data.State.PointCount != len(data.Points) {
		t.Fatalf("状态里的点数应与返回点一致：%+v", data.State)
	}

	// 增量拉取：since 取最后一个点的时间戳，不该再返回旧点
	last := data.Points[len(data.Points)-1].Timestamp
	s.monMu.Lock()
	m := s.mon
	s.monMu.Unlock()
	time.Sleep(2 * time.Millisecond)
	s.sampleMonitor(m)
	incremental := s.MonitorData(last)
	if len(incremental.Points) != 1 {
		t.Fatalf("增量拉取只应返回新点，实际 %d 个", len(incremental.Points))
	}

	// 同软件重配：保留历史、把间隔改成 2 秒
	re := s.StartMonitor("demo.exe", 2000, 600, testGPU)
	if !re.Active || re.IntervalMS != 2000 || re.WindowSec != 600 {
		t.Fatalf("重配状态不正确：%+v", re)
	}
	if got := len(s.MonitorData(0).Points); got < 2 {
		t.Fatalf("同软件重配应保留历史，实际只剩 %d 个点", got)
	}

	stopped := s.StopMonitor()
	if stopped.Active || stopped.Message != "监听已停止" {
		t.Fatalf("停止状态不正确：%+v", stopped)
	}
	if got := len(s.MonitorData(0).Points); got != 0 {
		t.Fatalf("停止后应清空历史，实际 %d 个点", got)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close 失败: %v", err)
	}
}

func TestMonitorAppExitedMarksGap(t *testing.T) {
	s := testService()
	s.StartMonitor("gone.exe", 1000, 60, testGPU)
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if len(s.MonitorData(0).Points) > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	data := s.MonitorData(0)
	if len(data.Points) == 0 {
		t.Fatal("应采到一个点")
	}
	if data.Points[0].Present {
		t.Fatal("软件不存在时 Present 应为 false，前端据此断开折线")
	}
	if data.Points[0].TotalMemoryBytes == 0 {
		t.Fatal("即使软件退出，整机读数也应照常记录")
	}
	s.StopMonitor()
}
