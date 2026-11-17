//go:build windows

package hardware

import "testing"

// TestCollectSmoke 在真实 Windows 上跑一次采集：只验证不 panic、不返回空壳，
// 不对具体硬件型号做断言（CI / 虚拟机 / 不同机器的值都不同）。
func TestCollectSmoke(t *testing.T) {
	spec := collect()
	if spec.CPU.LogicalCores <= 0 {
		t.Fatal("逻辑处理器数应大于 0")
	}
	if spec.CPU.Architecture == "" {
		t.Fatal("架构字段不应为空")
	}
	if spec.Message != "" {
		t.Logf("采集降级提示：%s", spec.Message)
	}
	t.Logf("CPU=%q 物理核=%d 线程=%d 内存条=%d 代数=%s 频率=%d MT/s 系统可见内存=%d",
		spec.CPU.Model, spec.CPU.PhysicalCores, spec.CPU.LogicalCores,
		len(spec.Memory.Modules), spec.Memory.Type, spec.Memory.SpeedMTs, spec.Memory.TotalBytes)
	t.Logf("主板=%s %s / BIOS=%s %s",
		spec.System.BoardVendor, spec.System.BoardModel, spec.System.BIOSVendor, spec.System.BIOSVersion)
}
