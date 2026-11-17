// Package hardware 采集本机「静态」硬件规格：CPU 型号与核心拓扑、内存条
// 规格（DDR 代数 / 频率 / 容量 / 插槽）、主板与 BIOS 信息。
//
// 设计取舍：
//   - 只做一次采集。硬件清单在进程生命周期内不会变化，因此 Read 带进程级缓存，
//     不进入 GetProcessSnapshot 的 2 秒轮询链路，也不放大实时采样开销。
//   - 不引入 WMI / COM / PowerShell：进程采集模块已经明确弃用 WMI（单次几百毫秒），
//     这里改用注册表 + GetLogicalProcessorInformationEx + SMBIOS 固件表，
//     全部是同步结构化的 Win32 API，通常 1~5 ms 即可完成。
//   - 逐项降级：任一路读不到只让对应字段留空，前端显示「未识别」，
//     不会因为虚拟机或权限问题让整个页面报错。
//
// 平台支持：Windows 为完整实现，其他平台返回明确的「不支持」占位。
package hardware

import (
	"sync"
	"time"
)

// CPU 处理器规格。
type CPU struct {
	// Model 完整型号，例如 "13th Gen Intel(R) Core(TM) i5-13600KF"。
	Model string `json:"model"`
	// Vendor 归一化后的厂商名（Intel / AMD / 其他）。
	Vendor string `json:"vendor"`
	// PhysicalCores 物理核心数；读不到时为 0，前端退化为只显示逻辑线程数。
	PhysicalCores int `json:"physicalCores"`
	// LogicalCores 逻辑处理器数（超线程后的线程数）。
	LogicalCores int `json:"logicalCores"`
	// NominalMHz 注册表 ~MHz 给出的参考主频，仅作参考，不是实时频率。
	NominalMHz int `json:"nominalMHz"`
	// Architecture 运行时架构，例如 amd64。
	Architecture string `json:"architecture"`
}

// MemoryModule 一根已安装的内存条。
type MemoryModule struct {
	Slot          string `json:"slot"`
	Bank          string `json:"bank"`
	Manufacturer  string `json:"manufacturer"`
	PartNumber    string `json:"partNumber"`
	CapacityBytes uint64 `json:"capacityBytes"`
	// Type 归一化后的代数，例如 DDR5；识别不出时为空。
	Type string `json:"type"`
	// TypeInferred 为 true 时表示 Type 是按运行频率推测的，并非 SMBIOS 明写。
	TypeInferred bool `json:"typeInferred"`
	// SpeedMTs SMBIOS 标称速率（MT/s），0 表示未填写。
	SpeedMTs int `json:"speedMTs"`
	// ConfiguredMTs 实际配置速率（MT/s），优先用于展示。
	ConfiguredMTs int `json:"configuredMTs"`
}

// Memory 内存子系统汇总。
type Memory struct {
	// TotalBytes 系统可见物理内存（GlobalMemoryStatusEx，略小于条子容量之和）。
	TotalBytes uint64 `json:"totalBytes"`
	// InstalledBytes 已安装内存条容量之和；SMBIOS 不可用时为 0。
	InstalledBytes uint64         `json:"installedBytes"`
	Type           string         `json:"type"`
	SpeedMTs       int            `json:"speedMTs"`
	SlotsUsed      int            `json:"slotsUsed"`
	SlotsTotal     int            `json:"slotsTotal"`
	Modules        []MemoryModule `json:"modules"`
}

// GPU 显卡静态信息，由 App 层从 gpu.Service 的缓存设备补齐。
type GPU struct {
	Name                string `json:"name"`
	Vendor              string `json:"vendor"`
	DedicatedTotalBytes uint64 `json:"dedicatedTotalBytes"`
	SharedTotalBytes    uint64 `json:"sharedTotalBytes"`
}

// System 主板 / BIOS / 操作系统信息。OS 由 App 层用 winui.OSVersion 补齐。
type System struct {
	OS          string `json:"os"`
	BoardVendor string `json:"boardVendor"`
	BoardModel  string `json:"boardModel"`
	BIOSVendor  string `json:"biosVendor"`
	BIOSVersion string `json:"biosVersion"`
}

// Spec 一次读取的完整静态硬件规格。
type Spec struct {
	// Available 表示至少采到了一项有效静态信息。
	Available bool `json:"available"`
	// Message 非致命提示（例如 SMBIOS 不可读），供界面按需展示。
	Message string `json:"message"`
	CPU     CPU    `json:"cpu"`
	Memory  Memory `json:"memory"`
	GPU     GPU    `json:"gpu"`
	System  System `json:"system"`
}

var (
	cacheMu  sync.Mutex
	cached   Spec
	cachedAt time.Time
)

// Read 返回本机静态硬件规格。
//
// 硬件清单不会随运行变化，成功结果永久缓存；若首次采集失败（例如系统正在初始化
// 固件表），30 秒内不重复采集，之后允许下次调用重试。
func Read() Spec {
	cacheMu.Lock()
	defer cacheMu.Unlock()
	if !cachedAt.IsZero() && (cached.Available || time.Since(cachedAt) < 30*time.Second) {
		return cached
	}
	cached = collect()
	cachedAt = time.Now()
	return cached
}
