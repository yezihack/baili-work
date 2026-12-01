package app

import (
	"github.com/yezihack/baili-work/internal/hardware"
	"github.com/yezihack/baili-work/internal/winui"
)

// GetHardwareSpec 返回本机静态硬件规格，供「进程资源」页顶部概览与规格详情抽屉使用。
//
// 数据来源分三块：
//   - CPU / 内存条 / 主板 / BIOS：internal/hardware 一次性读取注册表、处理器拓扑
//     与 SMBIOS 固件表，进程生命周期内缓存，不进入实时采样链路；
//   - 显卡：复用 gpu.Service 初始化时识别到的设备信息，不额外触发 PDH 采样；
//   - 操作系统：复用关于页同一套 Windows 版本识别（Build ≥ 22000 改判 Windows 11）。
//
// 返回结构体而非 error：任一路采集失败只让对应字段留空，前端显示「未识别」，
// 不会因为虚拟机或权限问题让整个页面打不开。
func (a *App) GetHardwareSpec() hardware.Spec {
	spec := hardware.Read()
	spec.System.OS = winui.OSVersion()

	if a.gpu != nil {
		d := a.gpu.DeviceInfo()
		spec.GPU = hardware.GPU{
			Name:                d.Name,
			Vendor:              d.Vendor,
			DedicatedTotalBytes: d.DedicatedTotalBytes,
			SharedTotalBytes:    d.SharedTotalBytes,
		}
	}
	return spec
}
