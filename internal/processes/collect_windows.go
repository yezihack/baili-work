//go:build windows

package processes

import (
	"runtime"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// ---------------------------------------------------------------------------
// Windows 进程采集
//
// 为什么不用 WMI / PowerShell：
//   - Win32_Process 走 WMI 一次要几百毫秒且依赖服务，2 秒轮询扛不住；
//   - Toolhelp32 快照 + OpenProcess(PROCESS_QUERY_LIMITED_INFORMATION) 全在
//     用户态完成，几百个进程也就十几毫秒；
//   - 所有数值都是结构化 API 返回值，不存在中文控制台编码 / 文本解析问题。
//
// 权限：受保护进程（System、PPL 等）OpenProcess 会失败，此时不伪造 0%，
// 而是标记 Restricted，由前端显示「受限」。
// ---------------------------------------------------------------------------

var (
	psapiDLL                 = windows.NewLazySystemDLL("psapi.dll")
	procGetProcessMemoryInfo = psapiDLL.NewProc("GetProcessMemoryInfo")
	kernel32DLL              = windows.NewLazySystemDLL("kernel32.dll")
	procGlobalMemoryStatusEx = kernel32DLL.NewProc("GlobalMemoryStatusEx")
)

// memoryStatusEx 对应 MEMORYSTATUSEX。
type memoryStatusEx struct {
	Length               uint32
	MemoryLoad           uint32
	TotalPhys            uint64
	AvailPhys            uint64
	TotalPageFile        uint64
	AvailPageFile        uint64
	TotalVirtual         uint64
	AvailVirtual         uint64
	AvailExtendedVirtual uint64
}

// processMemoryCounters 对应 PROCESS_MEMORY_COUNTERS。
//
// 前两个 DWORD 之后是 9 个 SIZE_T，64 位下共 80 字节；用 uintptr 保证
// 对齐与平台字长一致，cb 必须按实际 sizeof 填写，否则调用返回失败。
type processMemoryCounters struct {
	CB                         uint32
	PageFaultCount             uint32
	PeakWorkingSetSize         uintptr
	WorkingSetSize             uintptr
	QuotaPeakPagedPoolUsage    uintptr
	QuotaPagedPoolUsage        uintptr
	QuotaPeakNonPagedPoolUsage uintptr
	QuotaNonPagedPoolUsage     uintptr
	PagefileUsage              uintptr
	PeakPagefileUsage          uintptr
}

// filetimeEpochDiff Windows FILETIME（1601-01-01 起，100ns 单位）与 Unix epoch
// 之间的差值，单位同为 100ns。
const filetimeEpochDiff = 116444736000000000

type windowsCollector struct{}

func newCollector() (collector, error) {
	return &windowsCollector{}, nil
}

// Samples 枚举全部进程并读取各自的 CPU 时间、工作集与映像路径。
func (c *windowsCollector) Samples() ([]Sample, error) {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, err
	}
	defer windows.CloseHandle(snap)

	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	out := make([]Sample, 0, 256)
	for err = windows.Process32First(snap, &pe); err == nil; err = windows.Process32Next(snap, &pe) {
		out = append(out, c.readOne(pe))
	}
	return out, nil
}

// readOne 读取单个进程。打不开句柄时返回带 Restricted 标记的骨架记录。
func (c *windowsCollector) readOne(pe windows.ProcessEntry32) Sample {
	s := Sample{
		PID:         int(pe.ProcessID),
		Name:        windows.UTF16ToString(pe.ExeFile[:]),
		ParentPID:   int(pe.ParentProcessID),
		ThreadCount: int(pe.Threads),
		CPUTimeMS:   -1, // 读不到时明确区分「不可用」和「真的是 0」
		Restricted:  true,
	}

	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pe.ProcessID)
	if err != nil {
		return s
	}
	defer windows.CloseHandle(h)

	var creation, exit, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(h, &creation, &exit, &kernel, &user); err == nil {
		// kernel + user 是累计 CPU 时间（100ns 单位），换算成毫秒供两轮取差。
		s.CPUTimeMS = float64(filetimeTicks(kernel)+filetimeTicks(user)) / 10000
		s.StartedAt = filetimeToLocal(creation)
	}

	var pmc processMemoryCounters
	pmc.CB = uint32(unsafe.Sizeof(pmc))
	ret, _, _ := procGetProcessMemoryInfo.Call(
		uintptr(h),
		uintptr(unsafe.Pointer(&pmc)),
		uintptr(pmc.CB),
	)
	if ret != 0 {
		s.MemoryBytes = uint64(pmc.WorkingSetSize)
		s.PrivateBytes = uint64(pmc.PagefileUsage)
	}

	buf := make([]uint16, windows.MAX_PATH)
	size := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &size); err == nil {
		s.ExecutablePath = windows.UTF16ToString(buf[:size])
	}

	// CPU 时间与内存都读到了才算完整；只缺其一时仍标注受限，
	// 让前端能解释为什么某一列是空的。
	if s.CPUTimeMS >= 0 && s.MemoryBytes > 0 {
		s.Restricted = false
	}
	return s
}

// Host 返回物理内存总量与逻辑处理器数量。
func (c *windowsCollector) Host() (Host, error) {
	var st memoryStatusEx
	st.Length = uint32(unsafe.Sizeof(st))
	ret, _, err := procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&st)))
	if ret == 0 {
		return Host{}, err
	}
	return Host{
		TotalMemoryBytes: st.TotalPhys,
		LogicalCPUs:      runtime.NumCPU(),
	}, nil
}

// Close Windows 实现不持有常驻句柄（每次 OpenProcess 用完即关）。
func (c *windowsCollector) Close() error { return nil }

// filetimeTicks 取 FILETIME 的 100ns 计数，不借道 Filetime.Nanoseconds()
// （那个方法名有误导性，返回的其实是 100ns 单位数）。
func filetimeTicks(ft windows.Filetime) int64 {
	return int64(uint64(ft.HighDateTime)<<32 | uint64(ft.LowDateTime))
}

// filetimeToLocal 把 FILETIME 转成本地时间字符串；零值或异常值返回空串。
func filetimeToLocal(ft windows.Filetime) string {
	ticks := filetimeTicks(ft)
	if ticks <= filetimeEpochDiff {
		return ""
	}
	unix100ns := ticks - filetimeEpochDiff
	t := time.Unix(0, unix100ns*100)
	if t.Year() < 1970 || t.Year() > 2200 {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}
