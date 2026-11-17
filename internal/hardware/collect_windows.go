//go:build windows

package hardware

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var (
	kernel32DLL                   = windows.NewLazySystemDLL("kernel32.dll")
	procGetSystemFirmwareTable    = kernel32DLL.NewProc("GetSystemFirmwareTable")
	procGetLogicalProcessorInfoEx = kernel32DLL.NewProc("GetLogicalProcessorInformationEx")
	procGlobalMemoryStatusEx      = kernel32DLL.NewProc("GlobalMemoryStatusEx")
)

// RSMB = 'RSMB' 四字符常量，Windows 用它标识原始 SMBIOS 固件表。
const firmwareSignatureRSMB = 0x52534D42

const (
	relationAll    = 0
	cpuRegistryKey = `HARDWARE\DESCRIPTION\System\CentralProcessor\0`
)

// memoryStatusEx 对应 MEMORYSTATUSEX；只需 TotalPhys，其余字段保留以对齐 sizeof。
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

// collect Windows 下的完整采集。每一项独立降级，失败只写进 Message。
func collect() Spec {
	spec := Spec{
		CPU: CPU{LogicalCores: runtime.NumCPU(), Architecture: runtime.GOARCH},
	}
	var problems []string

	if buf, err := readFirmwareTable(firmwareSignatureRSMB); err != nil {
		problems = append(problems, "SMBIOS 固件表不可读")
	} else if err := parseSMBIOS(buf, &spec); err != nil {
		problems = append(problems, "SMBIOS 解析失败")
	}

	if err := readCPURegistry(&spec.CPU); err != nil {
		problems = append(problems, "CPU 型号不可读")
	}
	if cores, threads, err := logicalProcessorTopology(); err == nil && cores > 0 {
		spec.CPU.PhysicalCores = cores
		if threads > 0 {
			spec.CPU.LogicalCores = threads
		}
	} else {
		problems = append(problems, "核心拓扑不可读")
	}

	if total, err := physicalMemory(); err == nil {
		spec.Memory.TotalBytes = total
	} else {
		problems = append(problems, "物理内存容量不可读")
	}

	spec.Available = spec.CPU.Model != "" ||
		len(spec.Memory.Modules) > 0 ||
		spec.System.BoardModel != ""
	if len(problems) > 0 {
		spec.Message = strings.Join(problems, "；")
	}
	return spec
}

// readFirmwareTable 调 GetSystemFirmwareTable：先问长度，再按长度取数据。
func readFirmwareTable(signature uint32) ([]byte, error) {
	size, _, _ := procGetSystemFirmwareTable.Call(uintptr(signature), 0, 0, 0)
	if size == 0 || size > 4<<20 { // 4 MB 上限，防御异常返回值
		return nil, errors.New("GetSystemFirmwareTable 未返回有效长度")
	}
	buf := make([]byte, int(size))
	got, _, err := procGetSystemFirmwareTable.Call(
		uintptr(signature), 0,
		uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)),
	)
	if got == 0 {
		if err != nil {
			return nil, err
		}
		return nil, errors.New("GetSystemFirmwareTable 读取失败")
	}
	if int(got) > len(buf) {
		got = uintptr(len(buf))
	}
	return buf[:int(got)], nil
}

// logicalProcessorTopology 数物理核心与逻辑线程。
func logicalProcessorTopology() (int, int, error) {
	var needed uint32
	ret, _, _ := procGetLogicalProcessorInfoEx.Call(
		relationAll, 0, uintptr(unsafe.Pointer(&needed)),
	)
	if ret != 0 { // 按约定第一次调用应失败（缓冲区为 0）
		return 0, 0, errors.New("GetLogicalProcessorInformationEx 未返回所需长度")
	}
	if needed == 0 || needed > 1<<20 {
		return 0, 0, fmt.Errorf("处理器拓扑数据长度异常：%d", needed)
	}
	buf := make([]byte, needed)
	ret, _, callErr := procGetLogicalProcessorInfoEx.Call(
		relationAll, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&needed)),
	)
	if ret == 0 {
		if callErr != nil {
			return 0, 0, callErr
		}
		return 0, 0, errors.New("GetLogicalProcessorInformationEx 读取失败")
	}
	if int(needed) > len(buf) {
		needed = uint32(len(buf))
	}
	cores, threads := parseLogicalProcessorInfoEx(buf[:needed], int(unsafe.Sizeof(uintptr(0))))
	if cores == 0 {
		return 0, 0, errors.New("处理器拓扑里没有核心记录")
	}
	return cores, threads, nil
}

// physicalMemory 返回系统可见物理内存总量。
func physicalMemory() (uint64, error) {
	var st memoryStatusEx
	st.Length = uint32(unsafe.Sizeof(st))
	ret, _, err := procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&st)))
	if ret == 0 {
		if err != nil {
			return 0, err
		}
		return 0, errors.New("GlobalMemoryStatusEx 调用失败")
	}
	return st.TotalPhys, nil
}

// readCPURegistry 读 CentralProcessor\0 的型号、厂商与参考主频。
//
// 注册表由 HAL 在启动时填写，比 __cpuid 的品牌字符串更完整，且不需要内联汇编。
func readCPURegistry(cpu *CPU) error {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, cpuRegistryKey, registry.QUERY_VALUE)
	if err != nil {
		return err
	}
	defer func() { _ = k.Close() }()

	if model, _, e := k.GetStringValue("ProcessorNameString"); e == nil {
		cpu.Model = strings.Join(strings.Fields(model), " ")
	}
	if vendor, _, e := k.GetStringValue("VendorIdentifier"); e == nil {
		cpu.Vendor = normalizeVendor(vendor)
	}
	if mhz, _, e := k.GetIntegerValue("~MHz"); e == nil && mhz > 0 {
		cpu.NominalMHz = int(mhz)
	}
	if cpu.Vendor == "" {
		cpu.Vendor = normalizeVendor(cpu.Model)
	}
	if cpu.Model == "" && cpu.Vendor == "" && cpu.NominalMHz == 0 {
		return errors.New("CPU 注册表键为空")
	}
	return nil
}

// normalizeVendor 把 CPUID 厂商串或型号串归一化成面向用户的短名称。
func normalizeVendor(raw string) string {
	s := strings.ToLower(raw)
	switch {
	case strings.Contains(s, "genuineintel"), strings.Contains(s, "intel"):
		return "Intel"
	case strings.Contains(s, "authenticamd"), strings.Contains(s, "amd"):
		return "AMD"
	case strings.Contains(s, "centaur"), strings.Contains(s, "via"):
		return "VIA"
	case strings.Contains(s, "arm"), strings.Contains(s, "qualcomm"):
		return "ARM"
	default:
		return ""
	}
}
