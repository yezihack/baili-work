//go:build !windows

package hardware

import "runtime"

// collect 非 Windows 平台没有对应的 SMBIOS / 注册表实现。
// 保留逻辑核数与架构这类 Go 运行时就能给出的信息，其余字段留空，
// 前端按 Available=false 显示「当前平台不支持读取硬件规格」。
func collect() Spec {
	return Spec{
		Message: "当前平台不支持读取硬件规格",
		CPU: CPU{
			LogicalCores: runtime.NumCPU(),
			Architecture: runtime.GOARCH,
		},
	}
}
