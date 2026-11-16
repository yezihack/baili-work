package processes

import "testing"

// 回归：工作台的显存与 CPU 大头在 msedgewebview2 子进程里，
// 必须按 ParentPID 把整棵树加起来，而不是只读主进程那一行。
func TestTreeUsageOfSumsChildren(t *testing.T) {
	mb := uint64(1024 * 1024)
	snap := Snapshot{Apps: []AppRow{
		{
			Key: "baili-work.exe",
			Processes: []ProcessDetail{
				{PID: 100, ParentPID: 4, ThreadCount: 30, CPUPercent: 2.5, MemoryBytes: 120 * mb, PrivateBytes: 90 * mb},
			},
		},
		{
			Key: "msedgewebview2.exe",
			Processes: []ProcessDetail{
				{PID: 200, ParentPID: 100, ThreadCount: 40, CPUPercent: 1.5, MemoryBytes: 200 * mb,
					GPUPercent: 2, DedicatedUsedBytes: 128 * mb},
				{PID: 300, ParentPID: 200, ThreadCount: 12, CPUPercent: 0.5, MemoryBytes: 60 * mb},
				// 无关进程：父 PID 不是这棵树，不能被算进来
				{PID: 900, ParentPID: 4, ThreadCount: 8, CPUPercent: 9, MemoryBytes: 900 * mb},
			},
		},
	}}

	got := TreeUsageOf(snap, 100)
	if !got.Found {
		t.Fatal("自身 PID 在快照里，Found 应为 true")
	}
	if got.ProcessCount != 3 || got.ThreadCount != 82 {
		t.Errorf("应含 3 个进程 / 82 线程，实际 %d / %d", got.ProcessCount, got.ThreadCount)
	}
	if got.CPUPercent != 4.5 {
		t.Errorf("CPU 应为 4.5%%，实际 %.1f", got.CPUPercent)
	}
	if got.MemoryBytes != 380*mb || got.PrivateBytes != 90*mb {
		t.Errorf("内存应为 380MB / 私有 90MB，实际 %d / %d", got.MemoryBytes, got.PrivateBytes)
	}
	if got.DedicatedUsedBytes != 128*mb || got.GPUPercent != 2 {
		t.Errorf("显存应为 128MB / GPU 2%%，实际 %d / %.1f", got.DedicatedUsedBytes, got.GPUPercent)
	}
}

// 自身 PID 不在快照里（权限不足 / 采集失败）时必须明确「没找到」，
// 让上层显示「—」而不是拿 0 冒充读数。
func TestTreeUsageOfMissingRoot(t *testing.T) {
	snap := Snapshot{Apps: []AppRow{{
		Key:       "chrome.exe",
		Processes: []ProcessDetail{{PID: 200, ParentPID: 4, MemoryBytes: 100}},
	}}}
	got := TreeUsageOf(snap, 100)
	if got.Found || got.ProcessCount != 0 || got.MemoryBytes != 0 {
		t.Fatalf("找不到根进程时应返回空结果，实际 %+v", got)
	}
}

// 异常父子关系（互为父子的环）不能让遍历卡死。
func TestTreeUsageOfCycleTerminates(t *testing.T) {
	snap := Snapshot{Apps: []AppRow{{
		Key: "weird.exe",
		Processes: []ProcessDetail{
			{PID: 100, ParentPID: 200},
			{PID: 200, ParentPID: 100},
			{PID: 300, ParentPID: 300}, // 自指
		},
	}}}
	got := TreeUsageOf(snap, 100)
	if got.ProcessCount != 2 {
		t.Fatalf("环上的 2 个进程应各计一次，实际 %d", got.ProcessCount)
	}
}

// 多个进程的 CPU 之和超过 100 时封顶，避免出现「工作台占用 137%」。
func TestTreeUsageOfClampsCPU(t *testing.T) {
	snap := Snapshot{Apps: []AppRow{{
		Key: "baili-work.exe",
		Processes: []ProcessDetail{
			{PID: 100, CPUPercent: 80},
			{PID: 200, ParentPID: 100, CPUPercent: 57},
		},
	}}}
	if got := TreeUsageOf(snap, 100); got.CPUPercent != 100 {
		t.Fatalf("CPU 应封顶 100，实际 %.1f", got.CPUPercent)
	}
}
