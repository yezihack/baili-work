package app

import "testing"

// GetHardwareSpec 是纯读取：不依赖 Wails 上下文，也不启动任何采样。
// 这里验证 App 层补齐的 OS 字段与 hardware 包的降级语义，避免前端拿到空对象。
func TestGetHardwareSpec(t *testing.T) {
	spec := (&App{}).GetHardwareSpec()
	if spec.System.OS == "" {
		t.Fatal("操作系统字段不应为空")
	}
	if spec.CPU.Architecture == "" {
		t.Fatal("CPU 架构字段不应为空")
	}
	if spec.CPU.LogicalCores <= 0 {
		t.Fatal("逻辑处理器数应大于 0")
	}
	if !spec.Available && spec.Message == "" {
		t.Fatal("采集不可用时必须给出提示文案")
	}
}
