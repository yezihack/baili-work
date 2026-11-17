package hardware

// 本文件只放「纯函数」解析器：输入是 Win32 API 返回的字节缓冲，输出是规格字段。
// 与平台采集代码分离，便于用构造好的二进制样本在非 Windows 环境下跑单测。

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math/bits"
	"strings"
)

const (
	kb = uint64(1024)
	mb = uint64(1024) * 1024

	// Windows 的 RSMB 固件表前 8 字节是 RawSMBIOSData 头：
	// Used20CallingMethod / Major / Minor / DmiRevision + DWORD 表长度。
	rawSMBIOSHeaderSize = 8

	// SYSTEM_LOGICAL_PROCESSOR_INFORMATION_EX 中 PROCESSOR_RELATIONSHIP 的布局：
	// DWORD Relationship(0) + DWORD Size(4) + Flags(8) + EfficiencyClass(9)
	// + Reserved[20](10..29) + WORD GroupCount(30) + GROUP_AFFINITY[](32...)。
	lpiGroupCountOffset = 30
	lpiGroupMaskOffset  = 32
	lpiProcessorCore    = 0 // RelationProcessorCore
)

func le16(b []byte) uint16 { return binary.LittleEndian.Uint16(b) }
func le32(b []byte) uint32 { return binary.LittleEndian.Uint32(b) }
func le64(b []byte) uint64 { return binary.LittleEndian.Uint64(b) }

// smbiosString 取 SMBIOS 字符串表里的第 n 个字符串（1 起算，0 表示无）。
func smbiosString(strs []string, n byte) string {
	if n == 0 || int(n) > len(strs) {
		return ""
	}
	return strs[int(n)-1]
}

// structureEnd 找格式化区之后字符串集的结束位置（连续两个 NUL 之后）。
func structureEnd(table []byte, from int) int {
	for i := from; i+1 < len(table); i++ {
		if table[i] == 0 && table[i+1] == 0 {
			return i + 2
		}
	}
	return len(table)
}

// smbiosStrings 拆出 1 起算的字符串表；空字符串集返回空切片。
func smbiosStrings(table []byte, from, end int) []string {
	if end <= from {
		return nil
	}
	limit := end - 2 // 末尾两个 NUL 不属于字符串区
	if limit < from {
		limit = from
	}
	out := make([]string, 0, 6)
	for cur := from; cur < limit; {
		j := cur
		for j < limit && table[j] != 0 {
			j++
		}
		out = append(out, strings.TrimSpace(string(table[cur:j])))
		cur = j + 1
	}
	return out
}

// memoryDeviceSize 解出 Type 17 的 Size 字段，返回字节数；0 表示空插槽。
//
// SMBIOS 2.7+ 规定：Size 的 bit15 表示 KB 单位，0x7FFF 表示容量在
// Extended Size（DWORD，低 31 位为 MB）里 —— 32 GB 及以上的条子都走这条路。
func memoryDeviceSize(code []byte) uint64 {
	if len(code) < 0x0E {
		return 0
	}
	raw := le16(code[0x0C:])
	switch {
	case raw == 0:
		return 0
	case raw == 0x7FFF:
		if len(code) < 0x20 {
			return 0
		}
		return uint64(le32(code[0x1C:])&0x7FFFFFFF) * mb
	case raw&0x8000 != 0:
		if raw&0x7FFF == 0 {
			// 少数 BIOS 直接把 32768 MB 写成 0x8000 而不填 Extended Size，
			// 按 KB 解读会得到 0 KB，这里退回 MB 口径。
			return uint64(raw) * mb
		}
		return uint64(raw&0x7FFF) * kb
	default:
		return uint64(raw) * mb
	}
}

// memoryTypeLabel 把 SMBIOS Memory Device -> Memory Type 枚举翻成可读代数。
func memoryTypeLabel(code byte) string {
	switch code {
	case 0x12:
		return "DDR"
	case 0x13:
		return "DDR2"
	case 0x14:
		return "DDR2 FB-DIMM"
	case 0x18:
		return "DDR3"
	case 0x1A:
		return "DDR4"
	case 0x1B:
		return "LPDDR"
	case 0x1C:
		return "LPDDR2"
	case 0x1D:
		return "LPDDR3"
	case 0x1E:
		return "LPDDR4"
	case 0x20:
		return "HBM"
	case 0x21:
		return "HBM2"
	case 0x22:
		return "DDR5"
	case 0x23:
		return "LPDDR5"
	case 0x24:
		return "HBM3"
	default:
		return ""
	}
}

// inferMemoryType 在 BIOS 把 Memory Type 写成 Unknown 时按速率兜底推测。
// 返回值只作为提示，调用方会置 TypeInferred=true 供界面标注「推测」。
func inferMemoryType(speed int) string {
	switch {
	case speed >= 4800:
		return "DDR5"
	case speed >= 2133:
		return "DDR4"
	case speed >= 1066:
		return "DDR3"
	case speed >= 400:
		return "DDR2"
	default:
		return ""
	}
}

// moduleSpeed 取这根条子用于展示的速率：优先实际配置速率，再回落标称速率。
func moduleSpeed(m MemoryModule) int {
	if m.ConfiguredMTs > 0 {
		return m.ConfiguredMTs
	}
	return m.SpeedMTs
}

// parseMemoryDevice 解析 SMBIOS Type 17（Memory Device）。
// 第二个返回值为 false 表示该插槽没有安装内存条。
func parseMemoryDevice(code []byte, strs []string) (MemoryModule, bool) {
	cap := memoryDeviceSize(code)
	if cap == 0 {
		return MemoryModule{}, false
	}
	m := MemoryModule{CapacityBytes: cap}
	if len(code) > 0x10 {
		m.Slot = smbiosString(strs, code[0x10])
	}
	if len(code) > 0x11 {
		m.Bank = smbiosString(strs, code[0x11])
	}
	if len(code) > 0x12 {
		m.Type = memoryTypeLabel(code[0x12])
	}
	if len(code) >= 0x17 {
		m.SpeedMTs = int(le16(code[0x15:]))
	}
	if len(code) > 0x17 {
		m.Manufacturer = smbiosString(strs, code[0x17])
	}
	if len(code) >= 0x1B {
		m.PartNumber = smbiosString(strs, code[0x1A])
	}
	if len(code) >= 0x22 {
		m.ConfiguredMTs = int(le16(code[0x20:]))
	}
	if m.Type == "" {
		m.Type = inferMemoryType(moduleSpeed(m))
		m.TypeInferred = m.Type != ""
	}
	return m, true
}

// parseSMBIOS 解析 GetSystemFirmwareTable('RSMB') 的完整缓冲区，
// 只取本页需要的 Type 0 / 2 / 16 / 17，遇到 Type 127（End-of-Table）停止。
func parseSMBIOS(buf []byte, spec *Spec) error {
	if len(buf) < rawSMBIOSHeaderSize {
		return errors.New("SMBIOS 固件表为空")
	}
	tableLen := int(le32(buf[4:8]))
	if tableLen <= 0 || tableLen > len(buf)-rawSMBIOSHeaderSize {
		return fmt.Errorf("SMBIOS 表长度异常：%d / %d 字节", tableLen, len(buf))
	}
	table := buf[rawSMBIOSHeaderSize : rawSMBIOSHeaderSize+tableLen]

	slots := 0
	off := 0
Structures:
	for off+4 <= len(table) {
		typ := table[off]
		length := int(table[off+1])
		if length < 4 || off+length > len(table) {
			break
		}
		formattedEnd := off + length
		end := structureEnd(table, formattedEnd)
		strs := smbiosStrings(table, formattedEnd, end)
		code := table[off:formattedEnd]

		if typ == 127 { // End-of-Table
			break Structures
		}
		switch typ {
		case 0: // BIOS Information
			if len(code) > 0x04 {
				spec.System.BIOSVendor = smbiosString(strs, code[0x04])
			}
			if len(code) > 0x05 {
				spec.System.BIOSVersion = smbiosString(strs, code[0x05])
			}
		case 2: // Base Board Information
			if len(code) > 0x04 {
				spec.System.BoardVendor = smbiosString(strs, code[0x04])
			}
			if len(code) > 0x05 {
				spec.System.BoardModel = smbiosString(strs, code[0x05])
			}
		case 16: // Physical Memory Array：Number of Memory Devices
			if len(code) >= 0x0F {
				if n := int(le16(code[0x0D:])); n > spec.Memory.SlotsTotal {
					spec.Memory.SlotsTotal = n
				}
			}
		case 17: // Memory Device
			slots++
			if mod, ok := parseMemoryDevice(code, strs); ok {
				spec.Memory.Modules = append(spec.Memory.Modules, mod)
			}
		}

		if end <= off { // 防呆：数据异常时不原地打转
			break
		}
		off = end
	}

	if spec.Memory.SlotsTotal < slots {
		spec.Memory.SlotsTotal = slots
	}
	summarizeMemory(spec)
	return nil
}

// summarizeMemory 由逐条内存条汇总整机口径：容量、代数、频率、插槽占用。
func summarizeMemory(spec *Spec) {
	m := &spec.Memory
	for _, mod := range m.Modules {
		m.InstalledBytes += mod.CapacityBytes
		if mod.Type != "" && m.Type == "" {
			m.Type = mod.Type
		}
		if s := moduleSpeed(mod); s > m.SpeedMTs {
			m.SpeedMTs = s
		}
	}
	m.SlotsUsed = len(m.Modules)
}

// readPtr 按指针字长读 GROUP_AFFINITY.Mask。
func readPtr(b []byte, ptrSize int) uint64 {
	if ptrSize == 4 {
		return uint64(le32(b))
	}
	return le64(b)
}

// parseLogicalProcessorInfoEx 统计 GetLogicalProcessorInformationEx(RelationAll)
// 返回的物理核心与逻辑处理器数量。
//
// 每条记录带自己的 Size 字段，所以不需要猜结构体对齐；RelationProcessorCore
// 记录的 GroupCount 个 GROUP_AFFINITY.Mask 按位计数即为一个核心提供的线程数。
// 混合架构（P 核 2 线程 / E 核 1 线程）由此自动得出正确的 14 核 20 线程。
func parseLogicalProcessorInfoEx(data []byte, ptrSize int) (cores, threads int) {
	if ptrSize != 4 && ptrSize != 8 {
		return 0, 0
	}
	groupStride := ptrSize + 8 // Mask(指针) + Group(2) + Reserved[3](6)
	for off := 0; off+8 <= len(data); {
		rel := le32(data[off:])
		size := int(le32(data[off+4:]))
		if size < 8 || off+size > len(data) {
			break
		}
		if rel == lpiProcessorCore {
			cores++
			if off+lpiGroupCountOffset+2 <= len(data) {
				groups := int(le16(data[off+lpiGroupCountOffset:]))
				for i := 0; i < groups; i++ {
					mOff := off + lpiGroupMaskOffset + i*groupStride
					if mOff+ptrSize <= off+size && mOff+ptrSize <= len(data) {
						threads += bits.OnesCount64(readPtr(data[mOff:], ptrSize))
					}
				}
			}
		}
		off += size
	}
	return cores, threads
}
