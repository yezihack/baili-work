package hardware

import (
	"encoding/binary"
	"testing"
)

// smbiosStruct 造一个 SMBIOS 结构：4 字节头 + 格式化区 + 字符串集 + 双 NUL。
func smbiosStruct(typ byte, formatted []byte, strs ...string) []byte {
	b := []byte{typ, byte(4 + len(formatted)), 0x34, 0x12}
	b = append(b, formatted...)
	if len(strs) == 0 {
		return append(b, 0, 0)
	}
	for _, s := range strs {
		b = append(b, s...)
		b = append(b, 0)
	}
	return append(b, 0)
}

// rsmbBuffer 包一层 Windows RawSMBIOSData 头。
func rsmbBuffer(table []byte) []byte {
	buf := []byte{0, 3, 6, 0, 0, 0, 0, 0}
	binary.LittleEndian.PutUint32(buf[4:8], uint32(len(table)))
	return append(buf, table...)
}

// type17 造 Type 17 Memory Device；formatted 长度 32 字节覆盖到 Configured Speed。
func type17(size uint16, memType byte, speed uint16, extSizeMB uint32, configured uint16, strs ...string) []byte {
	f := make([]byte, 0x20)
	binary.LittleEndian.PutUint16(f[0x08:], size)       // code[0x0C] Size
	f[0x0A] = 0x09                                      // code[0x0E] Form Factor = DIMM
	f[0x0C] = 1                                         // code[0x10] Device Locator
	f[0x0D] = 2                                         // code[0x11] Bank Locator
	f[0x0E] = memType                                   // code[0x12] Memory Type
	binary.LittleEndian.PutUint16(f[0x11:], speed)      // code[0x15] Speed
	f[0x13] = 3                                         // code[0x17] Manufacturer
	f[0x14] = 4                                         // code[0x18] Serial Number
	f[0x15] = 5                                         // code[0x19] Asset Tag
	f[0x16] = 6                                         // code[0x1A] Part Number
	binary.LittleEndian.PutUint32(f[0x18:], extSizeMB)  // code[0x1C] Extended Size (MB)
	binary.LittleEndian.PutUint16(f[0x1C:], configured) // code[0x20] Configured Speed
	return smbiosStruct(17, f, strs...)
}

func TestParseSMBIOSMemoryAndSystem(t *testing.T) {
	bios := make([]byte, 22)
	bios[0], bios[1], bios[4] = 1, 2, 3
	board := make([]byte, 11)
	board[0], board[1] = 1, 2
	array := make([]byte, 11)
	binary.LittleEndian.PutUint16(array[9:], 4) // code[0x0D] 插槽总数

	table := [][]byte{
		smbiosStruct(0, bios, "American Megatrends International, LLC.", "M.00", "09/06/2023"),
		smbiosStruct(2, board, "Micro-Star International Co., Ltd.", "PRO Z790-A MAX WIFI (MS-7E07)", "4.0"),
		smbiosStruct(16, array),
		// 空插槽：Size=0，不应计为已安装内存条
		type17(0, 0x02, 0, 0, 0, "Controller0-DIMMA1", "BANK 0", "9876543210"),
		type17(0x7FFF, 0x22, 6400, 32768, 6400,
			"Controller0-DIMMA2", "BANK 0", "0x0B92", "0529E378", "9876543210", " "),
		type17(0, 0x02, 0, 0, 0, "Controller1-DIMMB1", "BANK 0", "9876543210"),
		type17(0x7FFF, 0x22, 6400, 32768, 6400,
			"Controller1-DIMMB2", "BANK 0", "0x0B92", "0529E37D", "9876543210", " "),
		smbiosStruct(127, nil),
	}
	var raw []byte
	for _, s := range table {
		raw = append(raw, s...)
	}

	var spec Spec
	if err := parseSMBIOS(rsmbBuffer(raw), &spec); err != nil {
		t.Fatalf("parseSMBIOS: %v", err)
	}

	if spec.System.BIOSVendor != "American Megatrends International, LLC." ||
		spec.System.BIOSVersion != "M.00" {
		t.Fatalf("BIOS 解析错误: %+v", spec.System)
	}
	if spec.System.BoardVendor != "Micro-Star International Co., Ltd." ||
		spec.System.BoardModel != "PRO Z790-A MAX WIFI (MS-7E07)" {
		t.Fatalf("主板解析错误: %+v", spec.System)
	}

	if got := len(spec.Memory.Modules); got != 2 {
		t.Fatalf("已安装内存条数量 = %d，期望 2", got)
	}
	if spec.Memory.SlotsTotal != 4 || spec.Memory.SlotsUsed != 2 {
		t.Fatalf("插槽统计错误: %+v", spec.Memory)
	}
	if spec.Memory.Type != "DDR5" || spec.Memory.SpeedMTs != 6400 {
		t.Fatalf("内存代数/频率错误: %+v", spec.Memory)
	}
	wantBytes := uint64(64) * 1024 * 1024 * 1024
	if spec.Memory.InstalledBytes != wantBytes {
		t.Fatalf("已安装容量 = %d，期望 %d", spec.Memory.InstalledBytes, wantBytes)
	}
	m := spec.Memory.Modules[0]
	if m.CapacityBytes != 32*1024*1024*1024 || m.Type != "DDR5" || m.TypeInferred ||
		m.ConfiguredMTs != 6400 || m.Slot != "Controller0-DIMMA2" || m.Manufacturer != "0x0B92" {
		t.Fatalf("内存条字段错误: %+v", m)
	}
}

func TestParseSMBIOSInferredTypeAndBadBuffer(t *testing.T) {
	// BIOS 把 Memory Type 写成 Unknown 时，按 6400 MT/s 推测为 DDR5
	table := type17(0x4000, 0x02, 0, 0, 6400, "DIMM A1", "BANK 0", "Kingston", "SN", "Asset", "Part")
	var spec Spec
	if err := parseSMBIOS(rsmbBuffer(table), &spec); err != nil {
		t.Fatalf("parseSMBIOS: %v", err)
	}
	if len(spec.Memory.Modules) != 1 || spec.Memory.Modules[0].Type != "DDR5" ||
		!spec.Memory.Modules[0].TypeInferred {
		t.Fatalf("按速率推测代数失败: %+v", spec.Memory.Modules)
	}
	if spec.Memory.InstalledBytes != 16*1024*1024*1024 {
		t.Fatalf("0x4000 应解析为 16 GB，实得 %d", spec.Memory.InstalledBytes)
	}

	if err := parseSMBIOS([]byte{0, 1, 2}, &spec); err == nil {
		t.Fatal("过短的固件表应当返回错误")
	}
}

func TestMemoryDeviceSize(t *testing.T) {
	cases := []struct {
		name string
		code []byte
		want uint64
	}{
		{"空插槽", []byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}, 0},
		{"16GB_MB", []byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0x00, 0x40, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}, 16 * 1024 * 1024 * 1024},
	}
	for _, c := range cases {
		if got := memoryDeviceSize(c.code); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}

	// Extended Size：0x7FFF + 32768 MB
	ext := make([]byte, 0x22)
	binary.LittleEndian.PutUint16(ext[0x0C:], 0x7FFF)
	binary.LittleEndian.PutUint32(ext[0x1C:], 32768)
	if got := memoryDeviceSize(ext); got != 32*1024*1024*1024 {
		t.Fatalf("Extended Size = %d，期望 32 GB", got)
	}
	// KB 单位：0x8001 = 1 KB
	k := make([]byte, 0x0E)
	binary.LittleEndian.PutUint16(k[0x0C:], 0x8001)
	if got := memoryDeviceSize(k); got != 1024 {
		t.Fatalf("KB 单位解析 = %d，期望 1024", got)
	}
}

func TestMemoryTypeLabelAndInference(t *testing.T) {
	labels := map[byte]string{
		0x18: "DDR3", 0x1A: "DDR4", 0x22: "DDR5", 0x23: "LPDDR5", 0x02: "",
	}
	for code, want := range labels {
		if got := memoryTypeLabel(code); got != want {
			t.Errorf("memoryTypeLabel(0x%02x) = %q, want %q", code, got, want)
		}
	}
	for speed, want := range map[int]string{6400: "DDR5", 3200: "DDR4", 1600: "DDR3", 800: "DDR2", 0: ""} {
		if got := inferMemoryType(speed); got != want {
			t.Errorf("inferMemoryType(%d) = %q, want %q", speed, got, want)
		}
	}
}

func TestParseLogicalProcessorInfoEx(t *testing.T) {
	entry := func(rel uint32, mask uint64) []byte {
		b := make([]byte, 48)
		binary.LittleEndian.PutUint32(b[0:], rel)
		binary.LittleEndian.PutUint32(b[4:], 48)
		b[30] = 1 // GroupCount
		binary.LittleEndian.PutUint64(b[32:], mask)
		return b
	}
	var data []byte
	data = append(data, entry(0, 0x3)...)  // 一个 P 核，2 线程
	data = append(data, entry(0, 0x1)...)  // 一个 E 核，1 线程
	data = append(data, entry(2, 0xff)...) // Cache 记录应被忽略

	cores, threads := parseLogicalProcessorInfoEx(data, 8)
	if cores != 2 || threads != 3 {
		t.Fatalf("cores=%d threads=%d，期望 2 / 3", cores, threads)
	}

	// 损坏的 Size 不应造成死循环或越界
	bad := make([]byte, 16)
	binary.LittleEndian.PutUint32(bad[4:], 0)
	if c, th := parseLogicalProcessorInfoEx(bad, 8); c != 0 || th != 0 {
		t.Fatalf("损坏数据得到 cores=%d threads=%d", c, th)
	}
}
