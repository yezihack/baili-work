package processes

import "testing"

// 回归：同名进程必须合并成一行「软件」，明细仍保留各 PID。
func TestAggregateMergesSameExecutable(t *testing.T) {
	gb := uint64(1024 * 1024 * 1024)
	samples := []Sample{
		{PID: 101, Name: "chrome.exe", CPUTimeMS: 1000, CPUPercent: 12.5, MemoryBytes: 300 << 20},
		{PID: 102, Name: "chrome.exe", CPUTimeMS: 2000, CPUPercent: 7.5, MemoryBytes: 200 << 20},
		{PID: 200, Name: "Code.exe", CPUTimeMS: 500, CPUPercent: 3.2, MemoryBytes: 100 << 20},
	}
	gpu := GPUContext{
		Available:           true,
		DedicatedTotalBytes: 8 * gb,
		DedicatedUsedBytes:  4 * gb,
		Processes: map[int]GPUUsage{
			101: {GPUPercent: 4.2, DedicatedUsedBytes: 512 << 20},
			200: {GPUPercent: 1.1, DedicatedUsedBytes: 1 * gb},
		},
	}
	host := Host{TotalMemoryBytes: 16 * gb, LogicalCPUs: 8}

	apps, totals := Aggregate(samples, gpu, host)
	if len(apps) != 2 {
		t.Fatalf("应聚合为 2 个软件，实际 %d", len(apps))
	}
	if apps[0].Key != "chrome.exe" || apps[0].Name != "chrome" {
		t.Fatalf("CPU 最高的软件应排首位且显示名去掉后缀，实际 %+v", apps[0])
	}
	chrome := apps[0]
	if chrome.ProcessCount != 2 || len(chrome.Processes) != 2 {
		t.Fatalf("chrome 应含 2 个 PID，实际 %d / %d", chrome.ProcessCount, len(chrome.Processes))
	}
	if chrome.CPUPercent != 20 {
		t.Errorf("CPU 应相加为 20%%，实际 %.1f", chrome.CPUPercent)
	}
	if chrome.MemoryBytes != 500<<20 {
		t.Errorf("内存应相加为 500MB，实际 %d", chrome.MemoryBytes)
	}
	if chrome.DedicatedUsedBytes != 512<<20 {
		t.Errorf("只有 PID 101 占显存，实际 %d", chrome.DedicatedUsedBytes)
	}
	if chrome.VramPercent != 6.3 { // 512MB / 8GB = 6.25% -> 6.3
		t.Errorf("显存占比应为 6.3%%，实际 %.1f", chrome.VramPercent)
	}
	if chrome.GPUPercent != 4.2 {
		t.Errorf("GPU 使用率应为 4.2%%，实际 %.1f", chrome.GPUPercent)
	}
	// 明细按 CPU 降序，PID 101 应在前
	if chrome.Processes[0].PID != 101 {
		t.Errorf("PID 明细应按 CPU 降序，实际首个 PID=%d", chrome.Processes[0].PID)
	}

	if totals.ProcessCount != 3 || totals.AppCount != 2 {
		t.Errorf("汇总进程/软件数错误: %+v", totals)
	}
	if totals.CPUPercent != 23.2 {
		t.Errorf("总 CPU 应为 23.2%%，实际 %.1f", totals.CPUPercent)
	}
	if totals.VramPercent != 50 {
		t.Errorf("显存总占用应取显卡全局已用 4GB/8GB=50%%，实际 %.1f", totals.VramPercent)
	}
}

// 回归：即使逐进程显存相加超过物理容量，软件级占比也必须封顶 100，
// 避免出现「100% + 342 GB」这种自相矛盾的展示。
func TestAggregateClampsVramPercent(t *testing.T) {
	gb := uint64(1024 * 1024 * 1024)
	samples := []Sample{{PID: 9, Name: "oversized.exe", CPUPercent: 1}}
	gpu := GPUContext{
		Available:           true,
		DedicatedTotalBytes: gb,
		Processes:           map[int]GPUUsage{9: {DedicatedUsedBytes: 4 * gb}},
	}

	apps, _ := Aggregate(samples, gpu, Host{TotalMemoryBytes: 16 * gb, LogicalCPUs: 8})
	if len(apps) != 1 {
		t.Fatalf("应有 1 行，实际 %d", len(apps))
	}
	if apps[0].VramPercent != 100 {
		t.Errorf("显存占比应封顶 100%%，实际 %.1f", apps[0].VramPercent)
	}
}

// 回归：GPU 计数器不可用 / 拿不到显存上限时，占比必须是 0 而不是编造的数。
func TestAggregateDegradesWithoutGPU(t *testing.T) {
	samples := []Sample{{PID: 1, Name: "a.exe", CPUPercent: 1, MemoryBytes: 1024}}
	apps, totals := Aggregate(samples, GPUContext{}, Host{TotalMemoryBytes: 4096, LogicalCPUs: 4})
	if len(apps) != 1 {
		t.Fatalf("应有 1 行，实际 %d", len(apps))
	}
	if apps[0].VramPercent != 0 || apps[0].DedicatedUsedBytes != 0 || apps[0].GPUPercent != 0 {
		t.Errorf("GPU 不可用时显存相关列应全为 0，实际 %+v", apps[0])
	}
	if totals.VramPercent != 0 {
		t.Errorf("GPU 不可用时总显存占比应为 0，实际 %.1f", totals.VramPercent)
	}
	if apps[0].MemoryPercent != 25 {
		t.Errorf("内存占比应为 25%%，实际 %.1f", apps[0].MemoryPercent)
	}
}

// 回归：CPU 百分比以全部逻辑核为分母（任务管理器口径）。
func TestApplyCPUUsesAllLogicalCores(t *testing.T) {
	samples := []Sample{
		{PID: 1, CPUTimeMS: 2000},
		{PID: 2, CPUTimeMS: -1},  // 受限进程
		{PID: 3, CPUTimeMS: 900}, // 本轮新进程，没有基线
	}
	prev := map[int]float64{1: 1000, 2: 500}
	applyCPU(samples, prev, 1000, 8) // ΔCPU=1000ms / 墙钟 1000ms / 8 核 = 12.5%
	if samples[0].CPUPercent != 12.5 {
		t.Errorf("8 核上单核跑满应为 12.5%%，实际 %.2f", samples[0].CPUPercent)
	}
	if samples[1].CPUPercent != 0 {
		t.Errorf("受限进程不应算出 CPU，实际 %.2f", samples[1].CPUPercent)
	}
	if samples[2].CPUPercent != 0 {
		t.Errorf("无基线的进程本轮应为 0，实际 %.2f", samples[2].CPUPercent)
	}

	// PID 复用导致 CPU 时间回退时不能出现负数
	applyCPU(samples, map[int]float64{1: 5000}, 1000, 8)
	if samples[0].CPUPercent != 0 {
		t.Errorf("CPU 时间回退应归零，实际 %.2f", samples[0].CPUPercent)
	}
}

func TestDisplayName(t *testing.T) {
	cases := map[string]string{
		"Code.exe": "Code",
		"chrome":   "chrome",
		"a.b.exe":  "a.b",
		"":         "",
	}
	for in, want := range cases {
		if got := displayName(in); got != want {
			t.Errorf("displayName(%q)=%q, want %q", in, got, want)
		}
	}
}
