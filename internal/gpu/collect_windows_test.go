//go:build windows

package gpu

import "testing"

// 回归：逐进程专用显存必须取 Local Usage（物理驻留），
// 不能回到 Dedicated Usage（提交/预留）——后者会出现数百 GB 的读数。
func TestAggregateProcessesUsesLocalUsage(t *testing.T) {
	const pid = 4242
	inst := "pid_4242_luid_0x00000000_0x00013485_phys_0"
	local := map[string]float64{inst: 128 * 1024 * 1024}

	procs := aggregateProcesses(map[string]float64{}, local, map[string]float64{})
	if len(procs) != 1 {
		t.Fatalf("应聚合出 1 个进程，实际 %d", len(procs))
	}
	if procs[0].PID != pid {
		t.Errorf("PID 应为 %d，实际 %d", pid, procs[0].PID)
	}
	if got, want := procs[0].DedicatedUsedBytes, uint64(128<<20); got != want {
		t.Errorf("专用显存应取 Local Usage %d，实际 %d", want, got)
	}
}

// 跨适配器实例的 Local Usage 仍按原有口径相加，避免多显卡进程被漏算。
func TestAggregateProcessesSumsLocalAcrossAdapters(t *testing.T) {
	local := map[string]float64{
		"pid_4243_luid_0x00000000_0x00013485_phys_0": 64 * 1024 * 1024,
		"pid_4243_luid_0x00000000_0x00013486_phys_1": 32 * 1024 * 1024,
	}

	procs := aggregateProcesses(map[string]float64{}, local, map[string]float64{})
	if len(procs) != 1 {
		t.Fatalf("同名 PID 的多实例应合并为 1 行，实际 %d", len(procs))
	}
	if got, want := procs[0].DedicatedUsedBytes, uint64(96<<20); got != want {
		t.Errorf("多适配器显存应相加为 %d，实际 %d", want, got)
	}
}
