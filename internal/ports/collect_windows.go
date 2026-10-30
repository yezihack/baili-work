//go:build windows

package ports

import (
	"encoding/binary"
	"fmt"
	"net"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// iphlpapi 相关常量。
//
// 参考 GetExtendedTcpTable / GetExtendedUdpTable 的文档定义。
const (
	afINET  = 2
	afINET6 = 23

	// TCP_TABLE_OWNER_PID_LISTENER 只返回处于监听态的 TCP 端点，
	// 无需自行按状态过滤。
	tcpTableOwnerPidListener = 3
	// UDP_TABLE_OWNER_PID 返回已绑定端口的 UDP 端点（UDP 无监听态概念）。
	udpTableOwnerPid = 1

	errInsufficientBuffer = 122

	// 各表项在原始缓冲区中的字节长度。
	szTCP4 = 24
	szTCP6 = 56
	szUDP4 = 12
	szUDP6 = 28
)

var (
	iphlpapi                = windows.NewLazySystemDLL("iphlpapi.dll")
	procGetExtendedTCPTable = iphlpapi.NewProc("GetExtendedTcpTable")
	procGetExtendedUDPTable = iphlpapi.NewProc("GetExtendedUdpTable")
)

// collect 采集本机所有监听端口。
func collect() ([]Entry, Summary, error) {
	start := time.Now()
	summary := Summary{ScannedAt: start.Format(time.RFC3339)}

	names := processNames()
	pathCache := make(map[uint32]string)
	pathBuf := make([]uint16, 32768)

	var entries []Entry
	var problems []string

	appendRow := func(protocol, family, address string, port int, pid uint32) {
		e := Entry{
			Protocol: protocol,
			Family:   family,
			Address:  address,
			Port:     port,
			PID:      int(pid),
			Process:  names[pid],
		}
		path, cached := pathCache[pid]
		if !cached {
			path = queryProcessPath(pid, pathBuf)
			pathCache[pid] = path
		}
		e.Path = path
		entries = append(entries, e)
	}

	// TCP 监听端口：IPv4 与 IPv6 各取一次。
	for _, spec := range []struct {
		family string
		af     uint32
		size   int
	}{{FamilyV4, afINET, szTCP4}, {FamilyV6, afINET6, szTCP6}} {
		buf, err := fetchTable(procGetExtendedTCPTable, spec.af, tcpTableOwnerPidListener)
		if err != nil {
			problems = append(problems, "TCP/"+spec.family+": "+err.Error())
			continue
		}
		for _, row := range splitRows(buf, spec.size) {
			port, pid := tcpRowFields(row, spec.af)
			if port == 0 {
				continue
			}
			appendRow(ProtoTCP, spec.family, tcpRowAddr(row, spec.af), port, pid)
		}
	}

	// UDP 已绑定端口。
	for _, spec := range []struct {
		family string
		af     uint32
		size   int
	}{{FamilyV4, afINET, szUDP4}, {FamilyV6, afINET6, szUDP6}} {
		buf, err := fetchTable(procGetExtendedUDPTable, spec.af, udpTableOwnerPid)
		if err != nil {
			problems = append(problems, "UDP/"+spec.family+": "+err.Error())
			continue
		}
		for _, row := range splitRows(buf, spec.size) {
			port, pid := udpRowFields(row, spec.af)
			if port == 0 {
				continue
			}
			appendRow(ProtoUDP, spec.family, udpRowAddr(row, spec.af), port, pid)
		}
	}

	if len(problems) > 0 {
		summary.Message = strings.Join(problems, "; ")
	}
	summary.ElapsedMS = time.Since(start).Milliseconds()
	return dedup(entries), summary, nil
}

// fetchTable 调用 iphlpapi 取表。
//
// 先以空缓冲探测所需字节数，再按该长度正式取一次。
func fetchTable(proc *windows.LazyProc, af, class uint32) ([]byte, error) {
	var size uint32
	ret, _, _ := proc.Call(0, uintptr(unsafe.Pointer(&size)), 0, uintptr(af), uintptr(class), 0)
	if ret != errInsufficientBuffer && ret != 0 {
		return nil, fmt.Errorf("探测缓冲区大小失败，返回码 %d", ret)
	}
	if size == 0 {
		return nil, nil
	}

	buf := make([]byte, size)
	ret, _, _ = proc.Call(
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&size)),
		1, // bOrder：让系统按地址与端口排序
		uintptr(af),
		uintptr(class),
		0,
	)
	if ret != 0 {
		return nil, fmt.Errorf("读取端点表失败，返回码 %d", ret)
	}
	return buf, nil
}

// splitRows 把原始缓冲区切成若干定长表项。
//
// 缓冲区前 4 字节是条目数，其后为连续的表项数组。
func splitRows(buf []byte, rowSize int) [][]byte {
	if len(buf) < 4 {
		return nil
	}
	n := binary.LittleEndian.Uint32(buf[:4])
	rows := make([][]byte, 0, n)
	for i := uint32(0); i < n; i++ {
		off := 4 + int(i)*rowSize
		if off+rowSize > len(buf) {
			break
		}
		rows = append(rows, buf[off:off+rowSize])
	}
	return rows
}

// tcpRowAddr 取 TCP 表项的本地地址。
func tcpRowAddr(row []byte, af uint32) string {
	if af == afINET {
		return ipv4String(binary.LittleEndian.Uint32(row[4:8]))
	}
	return ipv6String(row[0:16], binary.LittleEndian.Uint32(row[16:20]))
}

// tcpRowFields 取 TCP 表项的本地端口与占用进程。
//
// 注意表项字段顺序在 IPv4 / IPv6 下不同：
// IPv4 为 State, LocalAddr, LocalPort, RemoteAddr, RemotePort, Pid；
// IPv6 为 LocalAddr[16], LocalScopeId, LocalPort, ..., Pid（末尾）。
func tcpRowFields(row []byte, af uint32) (port int, pid uint32) {
	if af == afINET {
		return int(ntohs(binary.LittleEndian.Uint32(row[8:12]))), binary.LittleEndian.Uint32(row[20:24])
	}
	return int(ntohs(binary.LittleEndian.Uint32(row[20:24]))), binary.LittleEndian.Uint32(row[52:56])
}

// udpRowAddr 取 UDP 表项的本地地址。
func udpRowAddr(row []byte, af uint32) string {
	if af == afINET {
		return ipv4String(binary.LittleEndian.Uint32(row[0:4]))
	}
	return ipv6String(row[0:16], binary.LittleEndian.Uint32(row[16:20]))
}

// udpRowFields 取 UDP 表项的本地端口与占用进程。
//
// IPv4 为 LocalAddr, LocalPort, Pid；IPv6 为 LocalAddr[16], LocalScopeId, LocalPort, Pid。
func udpRowFields(row []byte, af uint32) (port int, pid uint32) {
	if af == afINET {
		return int(ntohs(binary.LittleEndian.Uint32(row[4:8]))), binary.LittleEndian.Uint32(row[8:12])
	}
	return int(ntohs(binary.LittleEndian.Uint32(row[20:24]))), binary.LittleEndian.Uint32(row[24:28])
}

// ntohs 把网络字节序的端口号转为主机序。
//
// 系统返回的是 DWORD，端口只占低 16 位且为网络序。
func ntohs(v uint32) uint16 {
	p := uint16(v & 0xFFFF)
	return p<<8 | p>>8
}

// ipv4String 把网络字节序的 IPv4 地址转成点分十进制。
func ipv4String(v uint32) string {
	return net.IPv4(byte(v), byte(v>>8), byte(v>>16), byte(v>>24)).String()
}

// ipv6String 把 16 字节地址转成字符串。
//
// 链路本地地址带 zone id 时补上 %scopeId，否则地址不完整。
func ipv6String(raw []byte, scopeID uint32) string {
	ip := net.IP(append([]byte(nil), raw...))
	if scopeID != 0 && ip.IsLinkLocalUnicast() {
		return ip.String() + "%" + fmt.Sprint(scopeID)
	}
	return ip.String()
}

// dedup 去掉完全重复的表项。
//
// Windows 的 UDP 端点表会把同一个套接字按多个接口重复返回
// （实测 mDNS 的 5353 端口曾被重复返回 8 次），必须收敛。
func dedup(entries []Entry) []Entry {
	seen := make(map[string]struct{}, len(entries))
	out := entries[:0]
	for _, e := range entries {
		k := fmt.Sprintf("%s|%s|%s|%d|%d", e.Protocol, e.Family, e.Address, e.Port, e.PID)
		if _, ok := seen[k]; ok {
			continue
		}
		seen[k] = struct{}{}
		out = append(out, e)
	}
	return out
}

// processNames 一次性取回所有进程的映像名。
//
// 用快照而不是逐个 OpenProcess，系统内核进程（如 System）也能拿到名字。
func processNames() map[uint32]string {
	out := make(map[uint32]string, 256)

	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return out
	}
	defer windows.CloseHandle(snap)

	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	for err = windows.Process32First(snap, &pe); err == nil; err = windows.Process32Next(snap, &pe) {
		out[pe.ProcessID] = windows.UTF16ToString(pe.ExeFile[:])
	}
	return out
}

// queryProcessPath 取进程可执行文件完整路径。
//
// 取不到不算错误：System、Idle 等内核进程本就没有用户态映像路径，
// 部分受保护进程也会因权限不足而失败。
func queryProcessPath(pid uint32, buf []uint16) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)

	size := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &size); err != nil {
		return ""
	}
	return windows.UTF16ToString(buf[:size])
}
