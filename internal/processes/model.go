// Package processes 采集本机运行中进程的 CPU / 内存占用，并按映像名聚合成
// 「软件」视图，供前端展示资源占用分布与单软件详情。
//
// 设计取舍：
//   - CPU 使用率是两个时刻 GetProcessTimes 的差值除以墙钟时间，再除以逻辑核数
//     —— 与 Windows 任务管理器口径一致（8 核机器单线程跑满显示 12.5%）。
//   - 内存取工作集（Working Set），私有字节（PagefileUsage）作为补充明细。
//   - 显存 / GPU 使用率不在本包采集：它们来自 internal/gpu 的 WDDM 计数器，
//     由 app 层以 GPUContext 注入。这样本包只依赖 Windows 进程 API，
//     GPU 不可用时 CPU / 内存视图依然完整可用。
//   - 同名进程（chrome.exe 的多个 PID）按映像名合并成一行，明细保留在
//     Processes 里，前端点击软件即可展开各 PID。
//   - 采集本身全程只读；唯一的写操作是 Service.TerminateApp（结束软件及其
//     子进程树），带系统关键进程保护与 PID 复用校验，见 terminate.go。
//
// 平台支持：Windows 为完整实现，其他平台返回明确的不支持提示。
package processes

import (
	"sort"
	"strings"
)

// 导航相关常量。
const (
	// GroupID 本模块挂载的分组 ID（「系统工具」由 internal/ports 定义）。
	GroupID = "group.tools"
	// ViewProcesses 进程资源页面的视图键。
	ViewProcesses = "system-processes"
)

// Host 本机资源总量，作为各占比计算的分母。
type Host struct {
	// TotalMemoryBytes 物理内存总量。
	TotalMemoryBytes uint64 `json:"totalMemoryBytes"`
	// LogicalCPUs 逻辑处理器数量，CPU 百分比的分母。
	LogicalCPUs int `json:"logicalCpus"`
	// GpuName 显卡名称。
	GpuName string `json:"gpuName"`
	// GpuAvailable GPU 计数器是否可用；false 时显存相关列应显示「—」。
	GpuAvailable bool `json:"gpuAvailable"`
	// DedicatedTotalBytes 专用显存总量，为 0 表示拿不到上限。
	DedicatedTotalBytes uint64 `json:"dedicatedTotalBytes"`
	// SharedTotalBytes 共享显存上限（物理内存的一半）。
	SharedTotalBytes uint64 `json:"sharedTotalBytes"`
}

// GPUUsage 单个 PID 的 GPU 占用，由 gpu.Snapshot().Processes 转换而来。
// DedicatedUsedBytes 取 GPU Process Memory\Local Usage（物理驻留），
// 不是 Dedicated Usage 的提交/预留量。
type GPUUsage struct {
	GPUPercent         float64
	DedicatedUsedBytes uint64
	SharedUsedBytes    uint64
}

// GPUContext 一次 GPU 快照中与进程视图相关的部分。
//
// 由 app 层注入，本包不直接依赖 internal/gpu：GPU 采集失败时把 Available 置为
// false，聚合逻辑仍可输出 CPU / 内存数据，显存项退化为 0。
type GPUContext struct {
	Available           bool
	Message             string
	DeviceName          string
	DedicatedTotalBytes uint64
	SharedTotalBytes    uint64
	// DedicatedUsedBytes / SharedUsedBytes 是显卡全局已用显存（来自 Adapter
	// Memory 计数器），比把各进程相加更准，用于概览卡与「空闲」扇区。
	DedicatedUsedBytes uint64
	SharedUsedBytes    uint64
	// Processes 按 PID 索引的进程级占用（显存为 Local Usage 物理驻留口径）。
	Processes map[int]GPUUsage
}

// Sample 一次进程采集的原始结果（内部类型，不直接暴露给前端）。
//
// CPUTimeMS 是该进程累计消耗的 CPU 时间（内核态 + 用户态），用于两轮之间取差；
// CPUPercent 由 Service 计算后填回。<0 表示权限不足读不到 CPU 时间。
type Sample struct {
	PID            int
	Name           string
	ExecutablePath string
	ParentPID      int
	ThreadCount    int
	StartedAt      string
	CPUTimeMS      float64
	CPUPercent     float64
	MemoryBytes    uint64
	PrivateBytes   uint64
	Restricted     bool
}

// ProcessDetail 一个软件下单个 PID 的占用明细。
type ProcessDetail struct {
	PID                int     `json:"pid"`
	Name               string  `json:"name"`
	ExecutablePath     string  `json:"executablePath"`
	ParentPID          int     `json:"parentPid"`
	ThreadCount        int     `json:"threadCount"`
	StartedAt          string  `json:"startedAt"`
	CPUPercent         float64 `json:"cpuPercent"`
	MemoryBytes        uint64  `json:"memoryBytes"`
	PrivateBytes       uint64  `json:"privateBytes"`
	GPUPercent         float64 `json:"gpuPercent"`
	DedicatedUsedBytes uint64  `json:"dedicatedUsedBytes"`
	SharedUsedBytes    uint64  `json:"sharedUsedBytes"`
	// Restricted 权限不足，部分字段（路径 / CPU / 内存）读不到，前端应显示「受限」。
	Restricted bool `json:"restricted"`
}

// AppRow 聚合后的一行「软件」。
//
// 各项占用是该软件下所有 PID 之和；GPUPercent 相加后封顶 100（与 GPU 监控页
// 的口径一致，避免多个引擎实例叠加出现 >100%）。
type AppRow struct {
	Key        string `json:"key"`
	Name       string `json:"name"`
	Executable string `json:"executable"`
	// NameZh 中文标注（如 dwm.exe → 桌面窗口管理器），由 app 层按三层解析补齐：
	// 内置字典 → 本地缓存 → AI 批量补全；三者都查不到时为空字符串，前端留白。
	// NameEn 是英文全称，仅内置字典提供，用作 tooltip 补充。
	NameZh             string          `json:"nameZh"`
	NameEn             string          `json:"nameEn"`
	ProcessCount       int             `json:"processCount"`
	CPUPercent         float64         `json:"cpuPercent"`
	MemoryBytes        uint64          `json:"memoryBytes"`
	PrivateBytes       uint64          `json:"privateBytes"`
	MemoryPercent      float64         `json:"memoryPercent"`
	DedicatedUsedBytes uint64          `json:"dedicatedUsedBytes"`
	SharedUsedBytes    uint64          `json:"sharedUsedBytes"`
	VramPercent        float64         `json:"vramPercent"`
	GPUPercent         float64         `json:"gpuPercent"`
	ThreadCount        int             `json:"threadCount"`
	Processes          []ProcessDetail `json:"processes"`
	// ProtectedReason 非空表示该软件是系统关键进程或工作台自身，禁止结束。
	// 由 Service.Snapshot 填充，前端据此禁用「结束」按钮；后端 TerminateApp
	// 仍会逐个复核，不把前端的禁用当作安全边界。
	ProtectedReason string `json:"protectedReason"`
}

// Totals 全局汇总，用于顶部概览卡。
type Totals struct {
	ProcessCount       int     `json:"processCount"`
	AppCount           int     `json:"appCount"`
	CPUPercent         float64 `json:"cpuPercent"`
	MemoryBytes        uint64  `json:"memoryBytes"`
	MemoryPercent      float64 `json:"memoryPercent"`
	DedicatedUsedBytes uint64  `json:"dedicatedUsedBytes"`
	VramPercent        float64 `json:"vramPercent"`
}

// Snapshot 一次完整查询结果。
type Snapshot struct {
	GeneratedAt string   `json:"generatedAt"`
	Host        Host     `json:"host"`
	Totals      Totals   `json:"totals"`
	Apps        []AppRow `json:"apps"`
	// Available 进程采集是否成功；false 时 Apps 为空，Message 说明原因。
	Available bool   `json:"available"`
	Message   string `json:"message"`
	// Warming 本轮正在建立 CPU 基线，CPU 列暂不可用（前端据此提示）。
	Warming   bool  `json:"warming"`
	ElapsedMS int64 `json:"elapsedMs"`
}

// Aggregate 把进程采样与 GPU 上下文聚合成软件行与全局汇总（纯函数，便于单测）。
//
// 分母取不到的占比一律返回 0，前端按 Host 里的总量是否为 0 显示「—」，
// 而不是拿 0% 冒充真实读数。
func Aggregate(samples []Sample, gpu GPUContext, host Host) ([]AppRow, Totals) {
	byKey := make(map[string]*AppRow, 64)
	for _, s := range samples {
		key := strings.ToLower(strings.TrimSpace(s.Name))
		if key == "" {
			continue // 拿不到映像名的记录不参与聚合
		}
		row := byKey[key]
		if row == nil {
			row = &AppRow{
				Key:        key,
				Name:       displayName(s.Name),
				Executable: s.Name,
				Processes:  make([]ProcessDetail, 0, 4),
			}
			byKey[key] = row
		}

		g := gpu.Processes[s.PID] // map 零值安全：没有 GPU 占用的进程自然全 0
		row.Processes = append(row.Processes, ProcessDetail{
			PID:                s.PID,
			Name:               s.Name,
			ExecutablePath:     s.ExecutablePath,
			ParentPID:          s.ParentPID,
			ThreadCount:        s.ThreadCount,
			StartedAt:          s.StartedAt,
			CPUPercent:         round1(s.CPUPercent),
			MemoryBytes:        s.MemoryBytes,
			PrivateBytes:       s.PrivateBytes,
			GPUPercent:         round1(g.GPUPercent),
			DedicatedUsedBytes: g.DedicatedUsedBytes,
			SharedUsedBytes:    g.SharedUsedBytes,
			Restricted:         s.Restricted,
		})

		row.CPUPercent += s.CPUPercent
		row.MemoryBytes += s.MemoryBytes
		row.PrivateBytes += s.PrivateBytes
		row.DedicatedUsedBytes += g.DedicatedUsedBytes
		row.SharedUsedBytes += g.SharedUsedBytes
		row.GPUPercent += g.GPUPercent
		row.ThreadCount += s.ThreadCount
	}

	apps := make([]AppRow, 0, len(byKey))
	var totals Totals
	for _, row := range byKey {
		row.ProcessCount = len(row.Processes)
		row.CPUPercent = round1(row.CPUPercent)
		row.GPUPercent = round1(clamp100(row.GPUPercent))
		if host.TotalMemoryBytes > 0 {
			row.MemoryPercent = round1(float64(row.MemoryBytes) / float64(host.TotalMemoryBytes) * 100)
		}
		if gpu.DedicatedTotalBytes > 0 {
			row.VramPercent = round1(clamp100(float64(row.DedicatedUsedBytes) / float64(gpu.DedicatedTotalBytes) * 100))
		}
		sort.SliceStable(row.Processes, func(i, j int) bool {
			a, b := row.Processes[i], row.Processes[j]
			if a.CPUPercent != b.CPUPercent {
				return a.CPUPercent > b.CPUPercent
			}
			if a.MemoryBytes != b.MemoryBytes {
				return a.MemoryBytes > b.MemoryBytes
			}
			return a.PID < b.PID
		})

		totals.ProcessCount += row.ProcessCount
		totals.CPUPercent += row.CPUPercent
		totals.MemoryBytes += row.MemoryBytes
		apps = append(apps, *row)
	}

	// 默认按 CPU 降序；CPU 相同比内存，再比名称，保证刷新时行序稳定。
	sort.SliceStable(apps, func(i, j int) bool {
		a, b := apps[i], apps[j]
		if a.CPUPercent != b.CPUPercent {
			return a.CPUPercent > b.CPUPercent
		}
		if a.MemoryBytes != b.MemoryBytes {
			return a.MemoryBytes > b.MemoryBytes
		}
		return a.Name < b.Name
	})

	totals.AppCount = len(apps)
	totals.CPUPercent = round1(clamp100(totals.CPUPercent))
	if host.TotalMemoryBytes > 0 {
		totals.MemoryPercent = round1(float64(totals.MemoryBytes) / float64(host.TotalMemoryBytes) * 100)
	}
	totals.DedicatedUsedBytes = gpu.DedicatedUsedBytes
	if gpu.DedicatedTotalBytes > 0 {
		totals.VramPercent = round1(clamp100(float64(gpu.DedicatedUsedBytes) / float64(gpu.DedicatedTotalBytes) * 100))
	}
	return apps, totals
}

// displayName 把映像名转成更适合列表展示的名称，保留原始名在 Executable 里。
func displayName(exe string) string {
	name := strings.TrimSpace(exe)
	if n := strings.LastIndex(name, "."); n > 0 {
		name = name[:n]
	}
	if name == "" {
		return exe
	}
	return name
}

func normalizeCPUs(n int) int {
	if n <= 0 {
		return 1
	}
	return n
}

func clamp100(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

func round1(v float64) float64 {
	if v <= 0 {
		return 0
	}
	return float64(int64(v*10+0.5)) / 10
}
